package drill

import (
	"encoding/json"
	"errors"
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
//	TakeIn    puts that in place, if nothing was played meanwhile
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
	// ErrPlayed is TakeIn's when something was played since Gather. The
	// two are then done again.
	ErrPlayed = errors.New("drill: played since it was sent")

	errOtherAccount = errors.New("drill: the files are another account's")
	errAccountName  = errors.New("drill: not the name of an account")
)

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
	// Moving is set while another account's files are put in place
	Moving bool `json:"moving,omitempty"`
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
	data, err := readIfAny(s.path("account.json"))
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
	return files.WriteSaved(s.path("account.json"), data)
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

// Synced is when the account last answered, the zero time if never.
func (s Sync) Synced() time.Time {
	state, _ := s.state()
	return state.Synced
}

// SignedIn makes the files the account's. The first who signs in on a
// device brings what was played there. When they are another's, they are
// laid aside and the account's own put in place: changed then tells that
// the progress must be read anew. No game may write them meanwhile.
func (s Sync) SignedIn(account string) (changed bool, err error) {
	if !soundID(account) {
		return false, errAccountName
	}
	state, err := s.state()
	if err != nil {
		return false, err
	}
	if state.Moving { // cut off: the files are partly the other's
		if err = s.Finish(); err == nil {
			_, err = s.SignedIn(account)
		}
		return true, err
	}
	switch state.Account {
	case account:
		return false, nil
	case "":
		return false, s.setState(syncState{Account: account})
	}
	for _, name := range syncedFiles {
		data, err := readIfAny(s.path(name))
		if err == nil {
			err = putFile(s.aside(state.Account, name), data)
		}
		if err != nil {
			return false, err
		}
	}
	err = s.setState(syncState{Account: account, Moving: true})
	if err != nil {
		return false, err
	}
	return true, s.Finish()
}

// Finish puts the account's files in place, if that was begun and cut
// off. Call it as the game starts, before anything saved is read.
func (s Sync) Finish() error {
	state, err := s.state()
	if err != nil || !state.Moving {
		return err
	}
	for _, name := range syncedFiles {
		data, err := readIfAny(s.aside(state.Account, name))
		if err == nil && name == progressFile {
			data, err = s.withOwnSettings(data)
		}
		if err == nil {
			err = putFile(s.path(name), data)
		}
		if err != nil {
			return err
		}
	}
	if err := putFile(s.path(repairOrder), nil); err != nil {
		return err
	}
	state.Moving = false
	return s.setState(state)
}

// withOwnSettings is an account's framgang.json with the settings of this
// device, as they are in the one here now.
func (s Sync) withOwnSettings(account []byte) ([]byte, error) {
	own, err := readIfAny(s.path(progressFile))
	if err != nil {
		return nil, err
	}
	return TakeShared(account, own)
}

// soundID tells whether an account's name can be a folder's.
func soundID(id string) bool {
	return id != "" && len(id) <= 200 && strings.Trim(id,
		"abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"+
			"0123456789_-") == ""
}

// TakeIn puts what the account answered in place, and tells whether the
// progress must be read anew. No game may write the files meanwhile.
//
// The account's has all that was sent, and more. Should it not, for
// whatever reason, it is not taken.
func (s Sync) TakeIn(sent Sent, r Reply, device string) (bool, error) {
	state, err := s.state()
	if err != nil {
		return false, err
	}
	if state.Account != sent.account || state.Moving {
		return false, errOtherAccount
	}
	var order []byte
	if r.Repair != "" {
		order = []byte(r.Repair)
	}
	if err := putFile(s.path(repairOrder), order); err != nil {
		return false, err
	}
	state.Synced = time.Now().UTC().Truncate(time.Second)
	if r.Newer == nil {
		return false, s.setState(state)
	}

	if err := s.unchanged(sent); err != nil {
		return false, err
	}
	account, err := sent.open(r.Newer, device)
	if err != nil {
		return false, err
	}
	account[progressFile], err = s.withOwnSettings(account[progressFile])
	if err != nil {
		return false, err
	}
	if !state.Copied {
		if err := CopiesIn(s.dir).Take("account"); err != nil {
			return false, err
		}
		state.Copied = true
	}
	for _, name := range syncedFiles {
		if data, ok := account[name]; ok {
			if err := putFile(s.path(name), data); err != nil {
				return true, err
			}
		}
	}
	return true, s.setState(state)
}
