//go:build !tinyweb

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gehoer/internal/game"
	"gehoer/internal/rhythm"
)

// The last bars are kept, oldest first, and a broken file is no hindrance.
func TestResultsAreKept(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rhythm.json")
	if err := os.WriteFile(path, []byte("[{half"), 0o644); err != nil {
		t.Fatal(err)
	}
	for i := range keptMost + 5 {
		k := kept{Output: outputKind(8), Underruns: i,
			Result: rhythm.Result{Off: []int{i, -i}, Delay: 171.5}}
		if err := keep(path, k); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var all []kept
	if err := json.Unmarshal(data, &all); err != nil {
		t.Fatal(err)
	}
	if len(all) != keptMost || all[0].Underruns != 5 ||
		all[keptMost-1].Off[1] != -keptMost-4 ||
		all[0].Output != "bluetooth" || all[0].Delay != 171.5 {
		t.Errorf("kept %d bars: %s", len(all), data)
	}
	if len(data) > 16<<10 {
		t.Errorf("the file has grown to %d bytes", len(data))
	}
}

// Where nothing can be written, keep says so and no more.
func TestResultsNowhere(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if keep(filepath.Join(file, "rhythm.json"), kept{}) == nil {
		t.Error("no error from a folder that is a file")
	}
}

// asTrial has the test run as a build from branch, "" being main.
func asTrial(t *testing.T, branch string) {
	was := game.Branch
	game.Branch = branch
	t.Cleanup(func() { game.Branch = was })
}

// Only a trial keeps bars. A build from main, which is what everyone else
// has, is given nothing to hand a bar to.
func TestOnlyATrialKeepsBars(t *testing.T) {
	path := filepath.Join(t.TempDir(), "measured", "rhythm.json")
	asTrial(t, "")
	if keepBars(path, func(*kept) {}) != nil {
		t.Error("a build from main keeps bars")
	}
	asTrial(t, "somebody/trial")
	if keepBars(path, func(*kept) {}) == nil {
		t.Error("a trial keeps no bars")
	}
}

// However many bars are struck at once, handing one over never waits, not
// even while the platform is slow to answer.
func TestKeepingNeverWaits(t *testing.T) {
	asTrial(t, "trial")
	hold, done := make(chan bool), make(chan bool)
	give := keepBars(filepath.Join(t.TempDir(), "rhythm.json"),
		func(*kept) { <-hold })
	go func() {
		for range 100 {
			give(rhythm.Result{})
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Error("the drawing thread was made to wait")
	}
}

// A Mac's outputs are named as the phone's are.
func TestMacOutput(t *testing.T) {
	for _, c := range [][3]string{
		{"bltn", "ispk", "speaker"}, {"bltn", "hdpn", "wired"},
		{"bltn", "\x00\x00\x00\x00", "speaker"},
		{"blue", "", "bluetooth"}, {"usb ", "", "usb"},
		{"virt", "", "unknown"},
	} {
		if got := macOutput(c[0], c[1]); got != c[2] {
			t.Errorf("%q, %q: %s, want %s", c[0], c[1], got, c[2])
		}
	}
}
