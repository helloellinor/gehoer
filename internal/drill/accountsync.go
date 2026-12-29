package drill

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	"gehoer/internal/files"
)

// The progress of a player who has signed in, in an app. The device sends
// all it has, the server merges it with what the account has from other
// devices (cmd/server/merge.go), and the device takes the merged in place
// of its own:
//
//	Gather    reads the files, with none of the device's settings
//	Exchange  sends them, and gets what the account has (Account)
//	Prepare   makes that ready, written beside the files and counted
//	Place     puts it in place, if nothing was played meanwhile
//
// All but the last take a while with years of answers, and are done while
// the game goes on.
//
// Nothing is merged here, so there is one set of rules. What goes wrong
// leaves the files as they were, and the next time does all of it again.
//
// The files are one account's at a time. Which one is in account.json
// beside them; when another signs in, they are laid in accounts/<id>/ till
// that account is back. Signing out moves nothing: the player plays on.

// Account is the account a player is signed in to on this device. How they
// signed in is the platform's own matter, and the key to it stays there:
// it is never given to the game, and never lies with the progress.
type Account interface {
	// ID names the account, and is no secret.
	ID() string
	// Device names this device, for the points won here (Earned). It
	// must not follow the progress to a new phone in a backup.
	Device() string
	// Exchange sends a document and gives what the account then has.
	// It may take long, and is never called while the game waits.
	Exchange(document []byte) (Reply, error)
}

// Reply is what the account answers.
type Reply struct {
	// Newer is the account's document, or nil when it has nothing that
	// was not sent.
	Newer []byte
	// Repair is a teacher's order to repair a streak (RepairOrdered),
	// or "".
	Repair string
}

var (
	// ErrSignedOut is Exchange's error when the account no longer knows
	// this device. All others may pass.
	ErrSignedOut = errors.New("signed out")
	// ErrPlayed is Prepare's and Place's when something was played since
	// Gather. All is then done again.
	ErrPlayed = errors.New("drill: played since it was sent")

	// ErrBeside is Exchange's error when the account has kept what was
	// sent, but beside its own progress: it can't show it.
	ErrBeside = errors.New("drill: kept beside the account's progress")

	errCutOff       = errors.New("drill: a change of account was cut off")
	errOtherAccount = errors.New("drill: the files are another account's")
	errAccountName  = errors.New("drill: not the name of an account")
)

// BusyError is Exchange's error when the server asks for some time.
type BusyError struct{ For time.Duration }

func (b *BusyError) Error() string {
	return fmt.Errorf("drill: the server is busy for %v", b.For).Error()
}

const progressFile = "framgang.json"

// syncedFiles are the files an account has, in the order they are put in
// place. The points come last, after the parts they are made of: cut off
// between the two, none of them looks like it was won here.
var syncedFiles = []string{"svar.jsonl", "bonus.jsonl", "kort.json",
	EarnedFile, progressFile}

// Sync is the saved files in one folder, as an account's.
type Sync struct{ dir string }

// SyncIn is the files in the folder dir.
func SyncIn(dir string) Sync { return Sync{dir} }

// SavedSync is what this game has saved.
func SavedSync() (Sync, error) {
	dir, err := files.SavedDir()
	return SyncIn(filepath.Join(dir, "gehoer")), err
}

// syncState is account.json.
type syncState struct {
	// Account is whose the files are, "" when no one has signed in
	Account string `json:"account"`
	// Moving is set while files are put in place, and Gone are those
	// that are to go meanwhile
	Moving bool     `json:"moving,omitempty"`
	Gone   []string `json:"gone,omitempty"`
	// Copied is set when the files were copied, before the first time
	// anything of the account's was taken in
	Copied bool `json:"copied,omitempty"`
	// Synced is when the account last answered
	Synced time.Time `json:"synced"`
}

func (s Sync) path(name string) string { return filepath.Join(s.dir, name) }

func (s Sync) aside(account, name string) string {
	return filepath.Join(s.dir, "accounts", account, name)
}

func (s Sync) state() (state syncState, err error) {
	data, err := readIfAny(s.path(stateFile))
	if err == nil && data != nil {
		err = json.Unmarshal(data, &state)
	}
	return state, err
}

func (s Sync) setState(state syncState) error {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return files.WriteSaved(s.path(stateFile), data)
}

// readIfAny is a saved file, nil when there is none.
func readIfAny(path string) ([]byte, error) {
	data, err := files.ReadSaved(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return data, err
}

// putFile makes a saved file hold data; with nil there is to be none.
func putFile(path string, data []byte) error {
	old, err := readIfAny(path)
	if err == nil && string(old) == string(data) &&
		(old == nil) == (data == nil) {
		return nil
	}
	if data != nil {
		return files.WriteSaved(path, data)
	}
	return files.RemoveSaved(path)
}

// Synced is when the account last answered, the zero time if never, or if
// the files are another's.
func (s Sync) Synced(account string) time.Time {
	state, _ := s.state()
	if state.Account != account {
		return time.Time{}
	}
	return state.Synced
}

// SignIn makes the files the account's. The first who signs in on a
// device brings what was played there. When they are another's, they are
// laid aside, and the account's own given, to be put in place; it is nil
// when there is nothing to do.
func (s Sync) SignIn(account string) (*Fresh, error) {
	if !soundID(account) {
		return nil, errAccountName
	}
	state, err := s.state()
	switch {
	case err != nil:
		return nil, err
	case state.Moving:
		return nil, errCutOff // the next start does the rest
	case state.Account == account:
		return nil, nil
	case state.Account == "":
		return nil, s.setState(syncState{Account: account})
	}
	own, stamps, err := s.readAll()
	if err != nil {
		return nil, err
	}
	all := map[string][]byte{}
	for _, name := range syncedFiles {
		err := putFile(s.aside(state.Account, name), own[name])
		if err != nil {
			return nil, err
		}
		all[name], err = readIfAny(s.aside(account, name))
		if err != nil {
			return nil, err
		}
	}
	all[progressFile], err = TakeShared(all[progressFile],
		own[progressFile])
	if err != nil {
		return nil, err
	}
	f := &Fresh{sync: s, stamps: stamps, switched: true}
	return f, f.stage(own, all, syncState{Account: account})
}

// Begin tells the parts that it is on device that points are won from now
// on. Files from another's backup name the other still. What was won
// before, which is what the game had as it started, is the other's: it
// counts it as its own too. device alone wins what comes after.
func (s Sync) Begin(device string, before EarnedPart) error {
	data, err := readIfAny(s.path(EarnedFile))
	var e Earned
	if err != nil || json.Unmarshal(data, &e) != nil ||
		e.Here == "" || e.Here == device {
		return err // none yet, or none that can be read
	}
	e = e.Settle(&Progress{XP: before.XP, Stars: before.Stars}, device)
	if data, err = json.Marshal(e); err != nil {
		return err
	}
	return putFile(s.path(EarnedFile), data)
}

// Finish puts in place what was being put in place when the game was cut
// off (Fresh.Place). Call it as the game starts, before anything saved is
// read. Played on from half of it, the points would not be right: some of
// them would look like the other devices'.
func (s Sync) Finish() error {
	state, err := s.state()
	if err != nil {
		return err
	}
	if !state.Moving {
		s.dropStaged() // made ready, and never begun on
		return nil
	}
	return s.move(state)
}

// move puts the files in place that are not yet. state is what
// account.json is meanwhile.
func (s Sync) move(state syncState) error {
	for _, name := range state.Gone {
		err := files.RemoveSaved(s.path(name))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	for _, name := range syncedFiles {
		err := files.MoveSaved(s.path(name)+stagedEnd, s.path(name))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	// this one last: with it, it is done
	err := files.MoveSaved(s.path(stateFile)+stagedEnd,
		s.path(stateFile))
	if errors.Is(err, fs.ErrNotExist) {
		state.Moving, state.Gone = false, nil
		return s.setState(state)
	}
	return err
}

// soundID tells whether an account's name can be a folder's.
func soundID(id string) bool {
	return id != "" && len(id) <= 200 && strings.Trim(id,
		"abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"+
			"0123456789_-") == ""
}

// Prepare makes ready what the account answered, for Place. It is nil when
// there is nothing to put in place. It takes a while, and may run while
// the game plays.
//
// The account's has all that was sent, and more. Should it not, for
// whatever reason, it is not taken.
func (s Sync) Prepare(sent Sent, r Reply, device string) (*Fresh, error) {
	state, err := s.state()
	if err != nil {
		return nil, err
	}
	if state.Account != sent.account || state.Moving {
		return nil, errOtherAccount
	}
	var order []byte
	if r.Repair != "" {
		order = []byte(r.Repair)
	}
	if err := putFile(s.path(repairOrder), order); err != nil {
		return nil, err
	}
	state.Synced = time.Now().UTC().Truncate(time.Second)
	if r.Newer == nil {
		return nil, s.setState(state)
	}

	account, err := sent.open(r.Newer, device)
	if err != nil {
		return nil, err
	}
	own, stamps, err := s.readAll()
	if err != nil {
		return nil, err
	}
	for name, stamp := range stamps {
		if !stamp.Same(sent.stamps[name]) {
			return nil, ErrPlayed
		}
	}
	for name, data := range own {
		if _, ok := account[name]; !ok {
			account[name] = data
		}
	}
	account[progressFile], err = TakeShared(account[progressFile],
		own[progressFile])
	if err != nil {
		return nil, err
	}
	if !state.Copied {
		if err := CopiesIn(s.dir).Take("account"); err != nil {
			return nil, err
		}
		state.Copied = true
	}
	f := &Fresh{sync: s, stamps: stamps}
	return f, f.stage(own, account, state)
}
