package commons

import (
	"gehoer/internal/look"
	"gehoer/internal/run"
)

// The tones that sound a little later wait in one Timeline, whichever
// screen put them there: only one screen is open at a time.
//
// The player plays a tone at once, in every build. So one that is to wait is
// put here, and each frame plays those whose moment has come. The exercise
// screen does it by itself, as it lights the keys too (soundSchedule in
// game); the exercises with a page of their own (internal/ladder and
// signature) call PumpLater.

// PlayLater queues a tone delay seconds from now.
func (s *State) PlayLater(midi int, delay float64) {
	s.Player.Load(midi)
	s.Timeline.Add(run.Event{At: look.Seconds() + delay, Midi: midi})
}

// PlaySoftLater queues a tone that lies under the others, played softer.
func (s *State) PlaySoftLater(midi int, delay float64) {
	s.Player.Load(midi)
	s.Timeline.Add(run.Event{At: look.Seconds() + delay, Midi: midi,
		Soft: true})
}

// PumpLater plays the queued tones whose moment has come. A page that
// queues tones calls it every frame.
func (s *State) PumpLater() {
	now := look.Seconds()
	for e, ok := s.Timeline.Next(now); ok; e, ok = s.Timeline.Next(now) {
		if e.Soft {
			s.Player.PlaySoft(e.Midi)
		} else {
			s.Player.Play(e.Midi)
		}
	}
}

// StopTones stops what sounds, and lets go of the tones still waiting.
// Every screen that is left calls it, and every question that begins.
func (s *State) StopTones() {
	s.Player.Stop()
	s.Timeline.Clear()
}
