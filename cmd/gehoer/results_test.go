package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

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
}

// Where nothing can be written, keep says so and no more.
func TestResultsNowhere(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gone", "rhythm.json")
	if keep(path, kept{}) == nil {
		t.Error("no error from a folder that is not there")
	}
}
