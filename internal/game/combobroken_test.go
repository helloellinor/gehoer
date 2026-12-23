package game

import (
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/look"
	"gehoer/internal/run"
	"gehoer/internal/sound"
)

// He says the combo is broken only when there was one: it starts at
// three right in a row (praise.ComboSteps). So for a wrong answer, and
// for one that never came.
func TestComboBrokenNeedsACombo(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	const now = 100.0
	seconds := look.Seconds
	defer func() { look.Seconds = seconds }()
	look.Seconds = func() float64 { return now }
	drill.BuildShapes()
	ends := map[string]func(g *Game){
		"a wrong answer": func(g *Game) {
			g.q.Tones = []gamut.Tone{
				{Diatonic: gamut.MiddleC, Midi: 60}}
			g.answer(1)
		},
		// no tones, so none is loaded: there is no sound device here
		"out of time": func(g *Game) { g.timeOut(now) },
	}
	for name, end := range ends {
		for streak, want := range []bool{false, false, false, true,
			true} {
			g := rightGame()
			g.Click = new(sound.Clip) // silent
			g.Player = new(sound.Player)
			g.Cards = drill.LoadCards()
			g.Progress.CompareOff = true
			g.q.mode, g.q.blitz.Lives = modeBlitz, run.MaxLives
			g.q.enabled = []bool{true, true, true}
			g.streak = streak
			end(g)
			if g.streak != 0 ||
				g.q.blitz.Lives != run.MaxLives-1 {
				t.Fatalf("%s took no life", name)
			}
			said := false
			for _, l := range spokenLines(g, now) {
				said = said ||
					shownOf(g, "Kombo broten")[l.key]
			}
			if said != want {
				t.Errorf("%d in a row, then %s: said %v, "+
					"want %v", streak, name, said, want)
			}
		}
	}
}
