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
//     before-merge/<account>/, and is never touched again.
//
// An old page needs to know nothing of this. It is told {newer: true},
// as when it is only behind, and puts the merged progress in place.
//
// The way back is to start the server without -merge. The documents are
// the same as ever, but for one file more in some of them (earned.json),
// and an account's own progress from before is 0.json in its folder in
// before-merge.
//
// The server from before this can run on the same folder too. It keeps
// earned.json and does not read it, so it does not note whose the points
// are that are won meanwhile. If two devices have then gone apart when
// merging begins again, some of those may be counted twice; no answer is
// lost.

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
)

// partName is what the server calls the browser that sent r, in the
// parts of the points (drill.Earned). A session is one browser's, so it
// is named after that; the session can't be found from the name.
func (s *server) partName(r *http.Request) string {
	sum := sha256.Sum256([]byte("part " +
		filepath.Base(s.sessionFile(r))))
	return "page-" + hex.EncodeToString(sum[:8])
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

// hasParts tells whether each part in b is as large in a.
func hasParts(a, b string) bool {
	ours, theirs := readEarned(a), readEarned(b)
	if theirs == nil {
		return true // damaged, and the logs count instead
	}
	if ours == nil {
		return false
	}
	for name, part := range theirs.Parts {
		old, ok := ours.Parts[name]
		if !ok || old.XP < part.XP || old.Stars < part.Stars {
			return false
		}
	}
	return true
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

// keepBeforeMerge lays aside what goes into an account's first merge:
// 0.json is what the server kept, 1.json the upload, and the rest the
// copies from beside.
// The folder comes whole or not at all.
func (s *server) keepBeforeMerge(accountID string, all [][]byte) error {
	folder := s.beforeMerge(accountID)
	if _, err := os.Stat(folder); err == nil {
		return nil // not the first
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(folder), "new-")
	if err != nil {
		return err
	}
	for i, data := range all {
		if err == nil {
			err = saveWhole(filepath.Join(tmp,
				fmt.Sprintf("%d.json", i)), data)
		}
	}
	if err == nil {
		err = os.Rename(tmp, folder)
	}
	if err != nil {
		_ = os.RemoveAll(tmp) // the error above is the one to tell
	}
	return err
}
