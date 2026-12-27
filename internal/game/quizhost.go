package game

import (
	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/look"
	"gehoer/internal/quiz"
	"gehoer/internal/run"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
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

// MinorName is a minor key's name on the circle, in the language shown.
func (h *quizHost) MinorName(tonic string) string {
	return h.Tongue.MinorName(tonic)
}

// Roots are the span white keys from the C the clef has nearest the
// middle. Upright on the phone they are the white keys of the octave
// shown, and in Spel's later levels the whole staff, with two ledger lines
// under and over it (Sak 176).
func (h *quizHost) Roots(sh drill.Shape, span int) (first, n int) {
	g := (*Game)(h)
	if g.q.mode == modeBlitz && g.q.blitz.Level >= run.BlitzWideFrom {
		if look.Touch && look.Portrait() {
			// a wrong answer is written beside the right one, and
			// upright the praise stands right over the ledger
			// lines: no answer may reach higher than they do. The
			// root then gives nothing away: before, one so high
			// that no octave fitted told that it was none
			sh = g.q.widest()
		}
		return run.BlitzRoots(sh, g.q.shift())
	}
	if look.Touch && look.Portrait() {
		return (g.pianoRange().Lo/12 - 1) * 7, 7
	}
	return gamut.MiddleC - g.q.shift(), span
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

// SayName says a name as its tones sound (nameAsPlayed).
func (h *quizHost) SayName(n quiz.Naming) {
	(*Game)(h).nameAsPlayed(n.Name, n.Tones, n.At, verdict(n.Right),
		n.Falling)
}

// SayNext says a name after the praise.
func (h *quizHost) SayNext(name string) {
	h.speak(name, voice.Style{Color: look.Right, Size: 40, Down: 60})
}

// SayLength is how long a name takes to say whole (sayLength).
func (h *quizHost) SayLength(name string) float64 {
	return (*Game)(h).sayLength(name)
}

// SayTone names a tone on the staff as it sounds.
func (h *quizHost) SayTone(t gamut.Tone, at float64, right bool) {
	h.speak(h.Name(t), voice.Style{Color: verdict(right), Size: 40,
		Down: 60, At: at})
}

// Agree: you heard it, didn't you.
func (h *quizHost) Agree(at float64) {
	h.speak("Ikkje sant?", voice.Style{Color: look.Ink, Size: 36,
		Down: 60, At: at})
}

// verdict is the colour of what is right, or of what is wrong.
func verdict(right bool) rl.Color {
	if right {
		return look.Right
	}
	return look.Wrong
}
