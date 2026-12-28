//go:build darwin && !tinyweb

package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gehoer/internal/drill"
	"gehoer/internal/files"
	"gehoer/internal/game"
	"gehoer/internal/rhythm"
)

// On the Mac a trial keeps a bar in a folder of its own, beside the save:
// nothing else is written, and the save's copies do not take it along.
func TestMacKeepsBarsApart(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	asTrial(t, "trial")
	dir, err := files.SavedDir()
	if err != nil {
		t.Fatal(err)
	}
	dir = filepath.Join(dir, "gehoer")
	save := filepath.Join(dir, "framgang.json")
	if err := files.WriteSaved(save, []byte("{}")); err != nil {
		t.Fatal(err)
	}

	var p game.Platform
	keepResults(&p)
	p.KeepResult(rhythm.Result{Off: []int{12, -7}, Mean: 2.5,
		Delay: 27.8, Told: true, Bpm: 80, Good: true})
	path := filepath.Join(dir, "measured", "rhythm.json")
	var data []byte
	for range 100 {
		if data, err = os.ReadFile(path); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	var all []kept
	if err != nil || json.Unmarshal(data, &all) != nil || len(all) != 1 ||
		all[0].Delay != 27.8 || !all[0].Told || all[0].Off[1] != -7 {
		t.Fatalf("%v: %s", err, data)
	}
	t.Logf("this Mac plays on: %s", all[0].Output)

	copies, err := drill.SavedCopies()
	if err != nil {
		t.Fatal(err)
	}
	if err := copies.Keep("a newer build"); err != nil {
		t.Fatal(err)
	}
	err = filepath.WalkDir(filepath.Join(dir, "copies"),
		func(path string, _ fs.DirEntry, err error) error {
			if filepath.Base(path) == "rhythm.json" {
				t.Errorf("copied with the save: %s", path)
			}
			return err
		})
	if err != nil {
		t.Errorf("no copy was taken: %v", err)
	}
	if got, _ := os.ReadFile(save); string(got) != "{}" {
		t.Errorf("the save became %s", got)
	}
}
