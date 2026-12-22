package main

import (
	"slices"
	"strings"
	"testing"

	"gehoer/internal/files"
)

// The made-up player's log is one the game could have kept: every answer
// there once, in parts no larger than the game's, packed or not. How much
// room an answer takes is told with go test -v.
func TestMadeUpEntries(t *testing.T) {
	const n = 5000
	want := madeUp{answers: n}.lines()
	for _, packed := range []bool{false, true} {
		entries := madeUp{answers: n, packed: packed}.entries()
		var log strings.Builder
		for i := range len(entries) {
			part, ok := entries[partKey(i+1)]
			if !ok || len(part) > answersPart {
				t.Fatalf("part %d: %t, %d characters",
					i+1, ok, len(part))
			}
			log.WriteString(part)
		}
		var got []string
		for line, err := range files.LogLines(log.String()) {
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, line)
		}
		if !slices.Equal(got, want) {
			t.Errorf("packed %t: %d answers, want %d",
				packed, len(got), n)
		}
		t.Logf("packed %t: %.1f characters an answer", packed,
			float64(log.Len())/n)
	}
}
