package main

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// Files that no game would write, but anyone with an account could send:
// the merge takes neither much time nor much memory for them, and either
// merges them or says why not.
func TestHostileFilesMerged(t *testing.T) {
	const size = 4 << 20
	fill := func(text string) string {
		return strings.Repeat(text, size/len(text))
	}
	huge := `{"stars":9223372036854775807,` +
		`"xp":-9223372036854775808,"streakDays":9223372036854775807,` +
		`"streakLast":"9999-12-31","brokenDays":9223372036854775807,` +
		`"brokenLast":"0001-01-01","goalDone":-9223372036854775808}`
	answer := `{"time":"2026-12-18T09:00:00Z","shape":-9,"chosen":-9}`
	whole := wholeFiles()
	for name, c := range map[string]struct {
		log, progress string
		want          error
	}{
		"huge numbers":  {answer, huge, nil},
		"short lines":   {fill("1\n"), "{}", errTooLong},
		"pieces":        {fill("gehoer-packed/"), "{}", nil},
		"nested pieces": {fill(`{"gehoer-packed/":`), "{}", errTooLong},
	} {
		t.Run(name, func(t *testing.T) {
			a := doc(t, "", map[string]string{answersKey: c.log,
				progressKey: c.progress})
			b := doc(t, "", whole)
			start := time.Now()
			_, err := mergeDocuments(a, b, nil)
			t.Logf("%v: %v", time.Since(start), err)
			if c.want != nil && !errors.Is(err, c.want) {
				t.Errorf("%v, want %v", err, c.want)
			}
			if took := time.Since(start); took > 20*time.Second {
				t.Errorf("took %v", took)
			}
		})
	}
}
