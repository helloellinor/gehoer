// Package run is what a run of questions goes by: the tones waiting for
// their moment (Timeline), the rules of Spel (Blitz) and of Vekeprøve
// (WeeklyTest), the bonus round after a right answer (Bonus), and how an
// answer grades its card (Grade).
//
// It draws nothing, plays nothing and says nothing: it is told of an
// answer, or of the time, and tells what follows. So its rules can be
// tried without a window.
package run

import (
	"math"
	"slices"
)

// Event is a tone to sound, and how its key is shown.
type Event struct {
	At   float64 // when it sounds, on the clock of look.Seconds
	Midi int
	// Show: the ghost plays it on the keys also before the answer, as it
	// gives nothing away (a cadence)
	Show bool
	Low  bool // of a cadence, below the key's own octave: lit dark
	Soft bool // lies under another tone, and is played softer
}

// Timeline is the tones still to sound, in the order they were added. The
// zero Timeline is empty and ready to use.
//
// It holds the times and nothing more. Who plays the tones looks through
// it once a frame: the exercise screen by itself, for it lights the keys
// too, and the pages outside it with Next.
type Timeline struct {
	Events []Event
}

// Add puts a tone last.
func (t *Timeline) Add(e Event) { t.Events = append(t.Events, e) }

// Clear lets go of every tone still to come. What sounds already goes on
// (commons.State.StopTones stops both).
func (t *Timeline) Clear() { t.Events = t.Events[:0] }

// Empty reports whether no tone is to come.
func (t *Timeline) Empty() bool { return len(t.Events) == 0 }

// End is when the last tone sounds, or from if that is later, as it is
// when none is to come.
func (t *Timeline) End(from float64) float64 {
	for _, e := range t.Events {
		from = max(from, e.At)
	}
	return from
}

// After is when the first tone later than at sounds, or infinity when none
// is to come.
func (t *Timeline) After(at float64) float64 {
	first := math.Inf(1)
	for _, e := range t.Events {
		if e.At > at {
			first = min(first, e.At)
		}
	}
	return first
}

// Drop lets go of the tones whose moment has come by now.
func (t *Timeline) Drop(now float64) {
	t.Events = slices.DeleteFunc(t.Events,
		func(e Event) bool { return now >= e.At })
}

// Overdue reports whether a tone should have sounded by now and has not.
// Played each frame none is, but when the player has been away.
func (t *Timeline) Overdue(now float64) bool {
	for _, e := range t.Events {
		if e.At < now {
			return true
		}
	}
	return false
}

// Next takes out the first tone whose moment has come; ok is false when
// there is none. Called till then, it gives them all, in order.
func (t *Timeline) Next(now float64) (e Event, ok bool) {
	for i, e := range t.Events {
		if now >= e.At {
			t.Events = slices.Delete(t.Events, i, i+1)
			return e, true
		}
	}
	return Event{}, false
}
