package commons

import "gehoer/internal/look"

// Tones that sound a little later: a queue for the exercises with a page
// of their own (internal/ladder, faste forteikn). The exercise screen has
// a schedule of its own in game.
//
// The player's own PlayIn does not wait: it plays at once, in every build
// (sound.Ahead is 0). So a page puts its tones here, and each frame plays
// those whose moment has come.

// TimedTone is a tone waiting for its moment.
type TimedTone struct {
	At   float64 // on the clock of look.Seconds
	Midi int
}

// PlayLater queues a tone delay seconds from now.
func (s *State) PlayLater(midi int, delay float64) {
	s.Player.Load(midi)
	s.Later = append(s.Later, TimedTone{look.Seconds() + delay, midi})
}

// PumpLater plays the queued tones whose moment has come. A page that
// queues tones calls it every frame.
func (s *State) PumpLater() {
	now, keep := look.Seconds(), s.Later[:0]
	for _, t := range s.Later {
		if now >= t.At {
			s.Player.Play(t.Midi)
		} else {
			keep = append(keep, t)
		}
	}
	s.Later = keep
}

// StopTones stops what sounds, and lets go of the tones still waiting.
func (s *State) StopTones() {
	s.Player.Stop()
	s.Later = s.Later[:0]
}
