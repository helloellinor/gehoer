package game

import (
	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/look"
	"gehoer/internal/quiz"
	"gehoer/internal/run"
)

// quizHost is the game as the kinds of question see it: what they may ask
// of it (quiz.Host). It is the Game itself under another name, so its
// methods stand apart from the Game's own, and making one of the other
// costs nothing.
type quizHost Game

// host is the game, for the kinds to ask of.
func (g *Game) host() *quizHost { return (*quizHost)(g) }

// Name is a tone's name in the language shown.
func (h *quizHost) Name(t gamut.Tone) string {
	return (*Game)(h).noteNames(t)[0]
}

// Roots are the span white keys from the C the clef has nearest the
// middle. Upright on the phone they are the white keys of the octave
// shown, and in Spel's later levels the whole staff, with two ledger lines
// under and over it (Sak 176).
func (h *quizHost) Roots(sh drill.Shape, span int) (first, n int) {
	g := (*Game)(h)
	if g.mode == modeBlitz && g.blitz.Level >= run.BlitzWideFrom {
		return run.BlitzRoots(sh, g.shift())
	}
	if look.Touch && look.Portrait() {
		return (g.pianoRange().Lo/12 - 1) * 7, 7
	}
	return gamut.MiddleC - g.shift(), span
}

// HighKey is the highest tone on the piano as it is shown now.
func (h *quizHost) HighKey() int { return (*Game)(h).pianoRange().Hi }

// Now is the clock of the frames.
func (h *quizHost) Now() float64 { return look.Seconds() }

// Load has the player make a tone ready.
func (h *quizHost) Load(midi int) { h.Player.Load(midi) }

// Sound puts a tone on the timeline.
func (h *quizHost) Sound(s quiz.Strike) {
	h.Timeline.Add(run.Event{At: s.At, Midi: s.Midi, Show: s.Show,
		Low: s.Low})
}
