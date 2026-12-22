package game

import (
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/voice"
)

// The tenth right answer to a shape wins it a bronze, and that is said
// in the metal's colour. In the bass clef only the last interval's is
// said, and then as the clef's.
func TestNewMedalIsSaid(t *testing.T) {
	seconds := look.Seconds
	defer func() { look.Seconds = seconds }()
	look.Seconds = func() float64 { return 10 }
	drill.BuildShapes()
	colourMedals()
	bronze := material.ChipColour("bronze")
	won := func(what string) []saidLine {
		return []saidLine{
			{"Ny medalje!", voice.Style{Color: bronze, Size: 48,
				Level: 3}},
			{"Bronse: " + what, voice.Style{Color: bronze,
				Size: 36, Mute: true}},
		}
	}
	ten := func(g *Game, shape int, bass bool) []saidLine {
		for range 10 {
			g.countMastery(drill.KindInterval, shape, bass, true)
		}
		return spokenLines(g, 10)
	}

	g := rightGame()
	checkSaid(t, g, ten(g, drill.Maj3, false), won("stor ters"))
	if n := len(g.stage.Sparks); n != 32 {
		t.Errorf("%d sparks, want 32", n)
	}

	g = rightGame()
	for s := range drill.Octave {
		checkSaid(t, g, ten(g, s, true), nil)
	}
	checkSaid(t, g, ten(g, drill.Octave, true), won("F-nøkkel"))
}
