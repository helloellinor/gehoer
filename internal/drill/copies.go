package drill

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"gehoer/internal/files"
)

// Copies of what is saved, taken before a new build of the game touches
// it. The game leaves out what it does not know when it saves: an older
// build that follows a newer one would lose what the newer one added, and
// a build being tried may have faults of its own. So the first time a
// build starts, before anything is read, the saved files are copied to a
// folder beside them:
//
//	gehoer/framgang.json
//	gehoer/copies/list.json                        the copies, in order
//	gehoer/copies/20261227-071530-framgang.json
//
// In a browser they are entries of their own (files.WriteAside).
//
// Taking one never stops the game: what goes wrong is told in the log.
// A copy never takes another's place. It is written under a name of its
// own and read back before it is counted, and files that do not parse are
// not copied at all. Only then may an old one go (kept).

// The files written whole, where a build can lose something, and the logs,
// which only ever grow.
var (
	wholeFiles = []string{"framgang.json", "kort.json"}
	logFiles   = []string{"svar.jsonl", "bonus.jsonl"}
)

const copyList = "list.json"

// Copies are the copies of one player's saved files.
type Copies struct {
	dir string // the folder the saved files lie in
}

// SaveCopy is one copy.
type SaveCopy struct {
	// ID is when it was taken, in UTC: 20261227-071530
	ID string `json:"id"`
	// Day is the player's day then, YYYY-MM-DD
	Day string `json:"day"`
	// Before is the build that was about to start
	Before string `json:"before"`
	// XP is every point won so far, which only grows
	XP int `json:"xp"`
	// Files are the names of those copied
	Files []string `json:"files"`
	// Sum is the checksum of them all
	Sum uint32 `json:"sum"`
}

// copyIndex is list.json.
type copyIndex struct {
	// Build is the build that started last
	Build string `json:"build"`
	// Done is the last wish to have a copy back that was followed
	Done string `json:"done,omitempty"`
	// Copies has the oldest first
	Copies []SaveCopy `json:"copies"`
}

// CopiesIn are the copies of the saved files in the folder dir.
func CopiesIn(dir string) Copies { return Copies{dir} }

// SavedCopies are the copies of what this game has saved.
func SavedCopies() (Copies, error) {
	dir, err := files.SavedDir()
	return CopiesIn(filepath.Join(dir, "gehoer")), err
}

func (c Copies) aside(name string) string {
	return filepath.Join(c.dir, "copies", name)
}

func (c Copies) index() (copyIndex, error) {
	var x copyIndex
	data, err := files.ReadAside(c.aside(copyList))
	if errors.Is(err, fs.ErrNotExist) {
		return x, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &x)
	}
	return x, err
}

func (c Copies) writeIndex(x copyIndex) error {
	data, err := json.MarshalIndent(x, "", "  ")
	if err != nil {
		return err
	}
	return files.WriteAside(c.aside(copyList), data)
}

// List is every copy there is, the oldest first.
func (c Copies) List() ([]SaveCopy, error) {
	x, err := c.index()
	return x.Copies, err
}

// Keep copies what is saved, if build has not started here before. Call it
// before anything saved is read.
func (c Copies) Keep(build string) error {
	x, err := c.index()
	if err != nil {
		// the list cannot be read. The copies are there still, each
		// under its own name, and a new list writes over none
		x = copyIndex{}
	}
	if x.Build == build {
		return err
	}
	if kept := c.take(&x, build); kept != nil {
		return kept // asked again at the next start
	}
	x.Build = build
	return errors.Join(err, c.store(x))
}

// take adds a copy of what is saved now to x. None is added when nothing
// is saved, or the newest copy is the same.
func (c Copies) take(x *copyIndex, before string) error {
	saved, xp, err := c.read(func(name string) ([]byte, error) {
		return files.ReadSaved(filepath.Join(c.dir, name))
	})
	if err != nil || len(saved) == 0 {
		return err
	}
	s := SaveCopy{ID: x.newID(time.Now()), Day: Today(),
		Before: before, XP: xp, Sum: sumOf(saved)}
	if n := len(x.Copies); n > 0 && x.Copies[n-1].Sum == s.Sum {
		return nil
	}
	for _, f := range saved {
		s.Files = append(s.Files, f.name)
		err = files.WriteAside(c.aside(s.ID+"-"+f.name), f.data)
		if err != nil {
			break
		}
	}
	if err == nil {
		_, err = c.load(s)
	}
	if err != nil {
		c.remove(s)
		return err
	}
	x.Copies = append(x.Copies, s)
	return nil
}

// newID is the ID of a copy taken now: the time, or the first second after
// it that no copy has.
func (x copyIndex) newID(now time.Time) string {
	for ; ; now = now.Add(time.Second) {
		id := now.UTC().Format("20060102-150405")
		if x.find(id) < 0 {
			return id
		}
	}
}

// find is the place of a copy in the list, or -1.
func (x copyIndex) find(id string) int {
	return slices.IndexFunc(x.Copies, func(s SaveCopy) bool {
		return s.ID == id
	})
}

// store writes the list with the copies to be kept, and then takes away
// the rest.
func (c Copies) store(x copyIndex) error {
	all := x.Copies
	x.Copies = kept(all)
	if err := c.writeIndex(x); err != nil {
		return err
	}
	for _, s := range all {
		if x.find(s.ID) < 0 {
			c.remove(s)
		}
	}
	return nil
}

func (c Copies) remove(s SaveCopy) {
	for _, name := range s.Files {
		// one left behind takes a little room, and does no harm
		_ = files.RemoveAside(c.aside(s.ID + "-" + name))
	}
}

// kept are the copies to keep: the newest, the first of each of the last
// days, for many builds may be tried in one day and a loss be seen only
// the next, and the one with the most points, should all of a player's
// progress be lost and nobody notice.
func kept(all []SaveCopy) []SaveCopy {
	newest, days := 3, 4
	if files.LittleRoom {
		newest, days = 2, 1
	}
	keep := make([]bool, len(all))
	most, day := -1, ""
	for i := len(all) - 1; i >= 0; i-- {
		keep[i] = i >= len(all)-newest
		if most < 0 || all[i].XP > all[most].XP {
			most = i
		}
	}
	for i := len(all) - 1; i >= 0 && days > 0; i-- {
		day = all[i].Day
		if i == 0 || all[i-1].Day != day { // the first that day
			keep[i] = true
			days--
		}
	}
	var out []SaveCopy
	for i, s := range all {
		if keep[i] || i == most {
			out = append(out, s)
		}
	}
	return out
}

// savedFile is a file as it is saved.
type savedFile struct {
	name string
	data []byte
}

// LeavesOut tells what this build does not know in the files saved in the
// folder dir, the first of it in each: it would be gone when the game next
// saved. Nothing is given when the build knows all of it.
func LeavesOut(dir string) (all []string) {
	for i, into := range []any{new(Progress), new(CardStore)} {
		f, err := os.Open(filepath.Join(dir, wholeFiles[i]))
		if err != nil {
			continue
		}
		d := json.NewDecoder(f)
		d.DisallowUnknownFields()
		if err := d.Decode(into); err != nil {
			all = append(all, wholeFiles[i]+": "+err.Error())
		}
		f.Close()
	}
	return all
}

// errNotSound is what is saved, or some of it, not parsing.
var errNotSound = errors.New("drill: not copied, for it does not parse")

// read reads the saved files there are, by get, and the points in them. It
// fails when one is there and cannot be read, or does not parse.
func (c Copies) read(get func(name string) ([]byte, error)) (
	all []savedFile, xp int, err error) {
	names := wholeFiles
	if !files.LittleRoom {
		names = slices.Concat(wholeFiles, logFiles)
	}
	for _, name := range names {
		data, err := get(name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, 0, err
		}
		if slices.Contains(wholeFiles, name) {
			var p *struct {
				XP int `json:"xp"`
			}
			err := json.Unmarshal(data, &p)
			if err == nil && p == nil {
				err = errors.New("it is null")
			}
			if err != nil {
				return nil, 0, fmt.Errorf("%w: %s: %v",
					errNotSound, name, err)
			}
			xp = max(xp, p.XP)
		}
		all = append(all, savedFile{name, data})
	}
	return all, xp, nil
}

// load reads a copy, and fails unless it is whole.
func (c Copies) load(s SaveCopy) ([]savedFile, error) {
	var all []savedFile
	for _, name := range s.Files {
		data, err := files.ReadAside(c.aside(s.ID + "-" + name))
		if err != nil {
			return nil, err
		}
		all = append(all, savedFile{name, data})
	}
	if sumOf(all) != s.Sum {
		return nil, fmt.Errorf("drill: copy %s is damaged", s.ID)
	}
	return all, nil
}

func sumOf(all []savedFile) uint32 {
	sum := uint32(0)
	for _, f := range all {
		sum = crc32.Update(sum, crc32.IEEETable, []byte(f.name))
		sum = crc32.Update(sum, crc32.IEEETable, f.data)
	}
	return sum
}

// Restore puts a copy back in place of what is saved. What is saved now is
// copied first, so this too can be undone. No game may be open meanwhile:
// it has its progress in memory, and would save it over this.
//
// A log only grows, so the one there now has all the copy's has and more.
// It is left alone, unless it is shorter: then it has lost something.
func (c Copies) Restore(id string) error {
	x, err := c.index()
	if err != nil {
		return err
	}
	at := x.find(id)
	if at < 0 {
		return fmt.Errorf("drill: there is no copy %q", id)
	}
	// read before anything is changed: it may be one of those to go
	back, err := c.load(x.Copies[at])
	if err != nil {
		return err
	}
	err = c.take(&x, "restore:"+id)
	if err != nil && !errors.Is(err, errNotSound) {
		return err
	}
	if err != nil {
		// files that do not parse are no reason to stop: they may be
		// why a copy is wanted. They are kept as .bak
		for _, name := range wholeFiles {
			path := filepath.Join(c.dir, name)
			data, err := files.ReadSaved(path)
			if err == nil && !json.Valid(data) {
				backUpDamaged(path, data)
			}
		}
	}
	if err := c.store(x); err != nil {
		return err
	}
	for _, f := range back {
		path := filepath.Join(c.dir, f.name)
		if slices.Contains(logFiles, f.name) {
			now, err := files.ReadSaved(path)
			if err == nil && len(now) >= len(f.data) {
				continue
			}
		}
		if err := files.WriteSaved(path, f.data); err != nil {
			return err
		}
	}
	return nil
}

// RestoreOnce follows a wish to have a copy back: its ID, and after a
// space anything that tells this wish from the last. A wish may stay where
// it was made (a phone's setting does until the phone is started anew), so
// each is followed once only. It reports whether this one was.
func (c Copies) RestoreOnce(wish string) (bool, error) {
	x, err := c.index()
	if err != nil || wish == "" || x.Done == wish {
		return false, err
	}
	// noted first: a wish that brings the game down is not tried again
	x.Done = wish
	if err := c.writeIndex(x); err != nil {
		return false, err
	}
	id := wish
	for i, r := range wish {
		if r == ' ' {
			id = wish[:i]
			break
		}
	}
	err = c.Restore(id)
	return err == nil, err
}
