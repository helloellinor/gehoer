package drill

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"log"
	"strings"
	"time"

	"gehoer/internal/files"
)

// What is sent to an account and what comes back (accountsync.go): one
// document with all the files in it, the same as a browser's
// (web/account.js).

// documentFolder begins the names in a document: the browser's own.
const documentFolder = "/gehoer-lagra/gehoer/"

type document struct {
	Version int               `json:"versjon"`
	Saved   string            `json:"lagra,omitempty"`
	Files   map[string]string `json:"filer"`
}

var (
	errNewFormat = errors.New("drill: a document of a newer format")
	errLess      = errors.New("drill: the account has less than was sent")
)

// Sent is what Gather read.
type Sent struct {
	// Document is what to send
	Document []byte
	account  string
	sums     map[string]uint32 // of each file, to know if it is changed
	points   EarnedPart
	lines    map[string]int // in each log
}

// contents are an account's files, read.
type contents struct {
	progress Progress
	earned   Earned
}

// parse reads the files, and fails when the progress or the cards don't
// parse. Damaged parts are as none.
func parse(all map[string][]byte) (c contents, partsSound bool, err error) {
	for name, into := range map[string]any{progressFile: &c.progress,
		"kort.json": new(CardStore)} {
		if all[name] == nil {
			continue
		}
		if err := json.Unmarshal(all[name], into); err != nil {
			return c, false, fmt.Errorf("%w: %s", errNotSound, name)
		}
	}
	if json.Unmarshal(all[EarnedFile], &c.earned) != nil {
		c.earned = Earned{}
		return c, false, nil
	}
	return c, true, nil
}

// Gather reads what is to be sent to the account from device. It fails
// when a file can't be read or does not parse: then nothing is sent. It
// may run while the game plays, but not while SignedIn or TakeIn does.
func (s Sync) Gather(account, device string) (Sent, error) {
	sent := Sent{account: account, sums: map[string]uint32{},
		lines: map[string]int{}}
	state, err := s.state()
	if err != nil {
		return sent, err
	}
	if state.Account != account || state.Moving {
		return sent, errOtherAccount
	}
	now := map[string][]byte{}
	for _, name := range syncedFiles {
		if now[name], err = readIfAny(s.path(name)); err != nil {
			return sent, err
		}
	}
	c, sound, err := parse(now)
	if err != nil {
		return sent, err
	}
	sent.points = EarnedPart{c.progress.XP, c.progress.Stars}

	// The parts are begun before the first exchange. Lost after that,
	// they are not made anew here: whose the points are is then for the
	// server to find out
	if sound || state.Synced.IsZero() {
		data, err := json.Marshal(c.earned.Settle(&c.progress, device))
		if err == nil {
			err = putFile(s.path(EarnedFile), data)
		}
		if err != nil {
			return sent, err
		}
		now[EarnedFile] = data
	}

	d := document{Version: 1, Files: map[string]string{},
		Saved: time.Now().UTC().Format(time.RFC3339)}
	for name, data := range now {
		sent.sums[name] = crc32.ChecksumIEEE(data)
		if strings.HasSuffix(name, ".jsonl") {
			sent.lines[name] = countLines(string(data))
		}
		if name == progressFile {
			if data, err = Shared(data); err != nil {
				return sent, err
			}
		}
		if len(data) > 0 {
			d.Files[documentFolder+name] = string(data)
		}
	}
	sent.Document, err = json.Marshal(d)
	return sent, err
}

func countLines(content string) int {
	n := 0
	for range files.LogLines(content) { //nolint:errcheck // counted too
		n++
	}
	return n
}

// unchanged fails when any file is not as it was sent.
func (s Sync) unchanged(sent Sent) error {
	for _, name := range syncedFiles {
		data, err := readIfAny(s.path(name))
		if err != nil {
			return err
		}
		if crc32.ChecksumIEEE(data) != sent.sums[name] {
			return ErrPlayed
		}
	}
	return nil
}

// open is the files in the account's document, and fails when it does not
// have what was sent.
func (sent Sent) open(raw []byte, device string) (map[string][]byte, error) {
	var d document
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, err
	}
	if d.Version > 1 {
		return nil, errNewFormat
	}
	all := map[string][]byte{}
	for _, name := range syncedFiles {
		if text := d.Files[documentFolder+name]; text != "" {
			all[name] = []byte(text)
		}
	}
	c, sound, err := parse(all)
	if err != nil {
		return nil, err
	}
	less := all[progressFile] == nil ||
		c.progress.XP < sent.points.XP ||
		c.progress.Stars < sent.points.Stars
	for name, n := range sent.lines {
		less = less || countLines(string(all[name])) < n
	}
	if less {
		return nil, errLess
	}
	if sound {
		c.earned.Here = device
		all[EarnedFile], err = json.Marshal(c.earned)
	}
	return all, err
}

// Take copies what is saved now, whichever build runs, before something
// else than a new build changes it.
func (c Copies) Take(before string) error {
	x, err := c.index()
	if err == nil {
		err = c.take(&x, before)
	}
	if err == nil {
		err = c.store(x)
	}
	return err
}

// Reload reads the progress anew, when the file has been replaced. All
// who hold p have the new.
func (p *Progress) Reload() {
	if p.batch > 0 || p.dirty {
		log.Print("drill: not read anew in the middle of a change")
		return
	}
	n := LoadProgress()
	n.version = p.version + 1
	*p = *n
}

// Reload reads the cards anew, as Progress.Reload.
func (c *CardStore) Reload() {
	n := LoadCards()
	n.version = c.version + 1
	*c = *n
}
