package main

import (
	"testing"
	"time"
)

// The page sends its events in batches, and one of them can be lost. A
// session that answered, or drew its frames, was loaded all the same,
// also when it was the word of the load that was lost: it did not give
// up, and it did not stop at the load.
func TestLostEvents(t *testing.T) {
	const neverDone = "Lasta ikkje ferdig"
	for _, c := range []struct {
		name     string
		events   []event
		loaded   int
		loadTime string
		stop     string
	}{
		{"the load given up", []event{{Name: "load_start"}},
			0, neverLoaded, neverDone},
		{"the load done, and no more", []event{{Name: "load_start"},
			{Name: "load_done", Value: 2100}},
			1, "2.1 s", "Før fyrste skjerm"},
		{"only the answers came", []event{{Name: "answer"}},
			1, "–", "Ukjend skjerm"},
		{"only the frames came", []event{{Name: "fps", Value: 60}},
			1, "–", "Ukjend skjerm"},
		{"only a screen came", []event{{Name: "screen:home"}},
			1, "–", "Heim"},
	} {
		at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
		for i := range c.events {
			c.events[i].Time, c.events[i].Session = at, "one"
		}
		one := gather(c.events)["one"]
		day := countDay(one.date, []*session{one})
		if day.Loaded != c.loaded || day.LoadTime != c.loadTime {
			t.Errorf("%s: %d loaded, in %s; want %d, %s", c.name,
				day.Loaded, day.LoadTime, c.loaded, c.loadTime)
		}
		if got := one.stoppedAt(); got != c.stop {
			t.Errorf("%s: stopped at «%s», want «%s»", c.name,
				got, c.stop)
		}
	}
}
