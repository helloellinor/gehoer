package main

import (
	"errors"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

// processorTime is how long this program has been worked on so far. While
// it waits for its turn on a busy machine, the time stands still.
func processorTime(t *testing.T) time.Duration {
	t.Helper()
	var u syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &u); err != nil {
		t.Fatal(err)
	}
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}

// mergeCost is the work of one merge: the processor's time, and all the
// memory that was asked for, given back or not.
func mergeCost(t *testing.T, a, b []byte) (took time.Duration, mb uint64,
	err error) {
	t.Helper()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := processorTime(t)
	_, err = mergeDocuments(a, b, nil, "")
	took = processorTime(t) - start
	runtime.ReadMemStats(&after)
	return took, (after.TotalAlloc - before.TotalAlloc) >> 20, err
}

// Files that no game would write, but anyone with an account could send:
// the merge takes neither much time nor much memory for them, and either
// merges them or says why not.
//
// Much time is not told by the clock, which goes on while a busy machine
// does other things, but by how the work grows from a quarter of the log
// to all of it: see TestOneGuestCantStopThePage in cmd/analyse.
func TestHostileFilesMerged(t *testing.T) {
	const (
		size       = 4 << 20
		mostMB     = 2000
		mostGrowth = 9 // four times the log; sixteen is a fault
		// less is no trouble, and too short to compare
		noTrouble = 500 * time.Millisecond
	)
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
			hostile := func(log string) []byte {
				return doc(t, "", map[string]string{
					answersKey:  log,
					progressKey: c.progress,
				})
			}
			b := doc(t, "", whole)
			part := hostile(c.log[:len(c.log)/4])
			quarter, _, _ := mergeCost(t, part, b)
			took, mb, err := mergeCost(t, hostile(c.log), b)
			growth := float64(took) / float64(quarter)
			t.Logf("%v, %.1f times a quarter's %v; %d MB: %v",
				took, growth, quarter, mb, err)
			if c.want != nil && !errors.Is(err, c.want) {
				t.Errorf("%v, want %v", err, c.want)
			}
			if mb > mostMB {
				t.Errorf("%d MB in all, want at most %d",
					mb, mostMB)
			}
			if took > noTrouble && growth > mostGrowth {
				t.Errorf("four times the log took %.1f times "+
					"the work", growth)
			}
		})
	}
}
