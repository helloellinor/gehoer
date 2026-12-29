package main

// Merging an upload with what is kept, when each has play of its own
// (keepProgress in guard.go). Only with -merge. merge.go has the rules.
// Here is what is around them, so that a fault in them can cost nobody
// any play:
//
//   - The merged progress is held against both sides with the guard's own
//     measure (hasAll). If it lacks anything that either has, or they
//     can't be merged, the guard does as before: one stands, the other
//     lies beside.
//   - Before an account's first merge, all that goes into it is laid in
//     before-merge/<account>/, and is never touched again once that
//     merge is saved.
//
// An old page needs to know nothing of this. It is told {newer: true},
// as when it is only behind, and puts the merged progress in place.
//
// The way back is to start the server without -merge. The documents are
// the same as ever, but for one file more in some of them (earned.json),
// and an account's own progress from before is 0.json in its folder in
// before-merge.
//
// The server from before this can run on the same folder too, but go back
// with this one, without -merge. The old one keeps earned.json and does
// not read it, so it does not note whose the points are that an old page
// wins meanwhile. They get a name of their own when this one is back
// (OldProgram), and what a page won in that time and sends again may then
// be counted once too few. None is counted twice (drill.Earned.Join), and
// no answer is lost. One case is left: an account that had points and no
// answer at all when its first page gave names. Those few may count twice.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"gehoer/internal/drill"
)

// partName is what the server calls the browser that sent r, in the
// parts of the points (drill.Earned). A session is one browser's, so it
// is named after that; the session can't be found from the name.
func (s *server) partName(r *http.Request) string {
	sum := sha256.Sum256([]byte("part " +
		filepath.Base(s.sessionFile(r))))
	return drill.PagePart + hex.EncodeToString(sum[:8])
}

// credited is a with all its points in parts. A page that has played on
// from a merged document has the points, but not whose they are: they are
// sentBy's. It counts from the parts it was given, so the same points
// sent twice are the same part, and not two.
func (a sentCopy) credited(sentBy string) sentCopy {
	if a.progress == nil {
		return a
	}
	earned := readEarned(a.document.files[earnedKey])
	if earned == nil {
		return a
	}
	now := earnedOf(device{file: a.progress, earned: earned,
		sentBy: sentBy})
	now.Here = "" // the account is no device
	if earned.Here == "" && maps.Equal(now.Parts, earned.Parts) {
		return a
	}
	text, err := json.Marshal(now)
	if err != nil {
		log.Printf("could not write the parts: %v", err)
		return a
	}
	d := a.document
	d.files = maps.Clone(d.files)
	d.files[earnedKey] = string(text)
	raw, err := d.write()
	if err != nil {
		log.Printf("could not write the parts: %v", err)
		return a
	}
	return readCopy(raw)
}

// restNamed is what is kept with a name on all its points, and whether
// any are the old program's. Whose those are nobody can tell: a page that
// sends no answer that is not here has then nothing new.
func (a sentCopy) restNamed() (sentCopy, bool) {
	e := readEarned(a.document.files[earnedKey])
	if e == nil || a.progress == nil {
		return a, false
	}
	sum, p := e.Sum(), &a.progress.progress
	if sum.XP < p.XP || sum.Stars < p.Stars {
		a = a.credited(drill.OldProgram)
		e = readEarned(a.document.files[earnedKey])
	}
	_, has := e.Parts[drill.OldProgram]
	return a, has
}

// mergedWith is a and b in one, a's settings before b's, and false when
// that can't be done with nothing lost. When it is too large, its logs
// are packed, if they may be.
func (a sentCopy) mergedWith(b sentCopy, sentBy string,
	mayPack func() bool) (sentCopy, bool) {
	if a.progress == nil || b.progress == nil ||
		a.damaged > 0 || b.damaged > 0 {
		return a, false // the guard keeps the damaged as it is
	}
	raw, err := mergeDocuments(a.raw, b.raw, nil, sentBy)
	if errors.Is(err, errTooLarge) && mayPack() {
		// with one packed, both are (mergeFiles)
		var packed []byte
		if packed, err = packLogs(a.raw); err == nil {
			raw, err = mergeDocuments(packed, b.raw, nil, sentBy)
		}
	}
	if err != nil {
		log.Printf("could not merge: %v", err)
		return a, false
	}
	both := readCopy(raw)
	if !both.hasAll(a) || !both.hasAll(b) {
		log.Print("could not merge: something would be lost")
		return a, false
	}
	return both, true
}

// joinApart is main with the copies beside it merged in, and the copies
// that were. They are from before uploads were merged, or could not be
// merged then.
func (s *server) joinApart(accountID string, main sentCopy) (sentCopy,
	[][]byte) {
	var joined [][]byte
	folder := s.apartFolder(accountID)
	entries, _ := os.ReadDir(folder) // keepApart tells of a fault
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), halfWritten) {
			continue // no copy (tidy)
		}
		data, err := os.ReadFile(filepath.Join(folder, e.Name()))
		if err != nil {
			continue // the same
		}
		c := readCopy(data)
		if main.hasAll(c) {
			continue
		}
		if both, ok := main.mergedWith(c, "", s.mayPack); ok {
			main, joined = both, append(joined, data)
		}
	}
	return main, joined
}

func (s *server) beforeMerge(accountID string) string {
	return filepath.Join(s.dir, "before-merge", accountID)
}

// notSaved ends the name of the folder until the merge is saved.
const notSaved = ".new"

// keepBeforeMerge lays aside what goes into an account's first merge:
// 0.json is what the server kept, 1.json the upload, and the rest the
// copies from beside. Call mergeSaved when the merge is saved.
func (s *server) keepBeforeMerge(accountID string, all [][]byte) error {
	folder := s.beforeMerge(accountID)
	if _, err := os.Stat(folder); err == nil {
		return nil // not the first
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	folder += notSaved
	err := os.RemoveAll(folder)
	if err == nil {
		err = os.Mkdir(folder, 0o700)
	}
	// 0.json comes last: with it there, all of it is
	for i := len(all) - 1; i >= 0 && err == nil; i-- {
		err = saveWhole(filepath.Join(folder,
			fmt.Sprintf("%d.json", i)), all[i])
	}
	return err
}

// mergeSaved lets the copies from before the first merge stand for good.
func (s *server) mergeSaved(accountID string) error {
	folder := s.beforeMerge(accountID)
	err := os.Rename(folder+notSaved, folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil // it was not the first
	}
	return err
}

// endFirstMerge is for a server that stopped, or could not save, in the
// midst of an account's first merge. If what is kept now is still what
// was laid aside, the merge was never saved, and the copies are no use:
// more may be played before there is one.
func (s *server) endFirstMerge(accountID string, now []byte) error {
	folder := s.beforeMerge(accountID) + notSaved
	was, err := os.ReadFile(filepath.Join(folder, "0.json"))
	switch {
	case isFault(err):
		return err
	case err == nil && string(was) != string(now):
		return s.mergeSaved(accountID)
	}
	return os.RemoveAll(folder)
}
