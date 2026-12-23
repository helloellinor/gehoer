package game

import (
	"gehoer/internal/look"
	"gehoer/internal/piano"
	"gehoer/internal/run"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The piano's keys: which of them bear names, and when a tone may light
// one. Which are lit, which one a point is on, and the names' letters:
// internal/piano.

// keyAt is the key under a point of the canvas; -1 when there is none.
func (g *Game) keyAt(pt rl.Vector2) int {
	w, h := g.piano.surface.Size()
	return piano.KeyAt(pt, g.pianoRect(), w, h)
}

// keyName is the name of the hidden tone to press into its key; "" when
// there is none. It comes on the key the very frame the key turns green:
// the same test as keyColor.
func (g *Game) keyName() string {
	if !g.bonusShown() || len(g.bonus.Names) == 0 {
		return ""
	}
	return g.piano.names.Written(g.bonus.Names[0], g.Tongue)
}

// bonusShown reports whether the bonus round is over and its keys show
// the answer, green and red.
func (g *Game) bonusShown() bool {
	return g.answered && g.bonus.Ended() && len(g.q.Tones) > 0
}

// keyNamesShown tells whether every key shows its name, to be typed:
// unless they are turned off in the settings, while the hidden tone can
// still be named for a star. Once the round is over they all go at once,
// and only the answer's key keeps its name (keyName). A degree is not
// typed, and its keys bear no names. Nor do the phone's, where the key
// itself is tapped: there a key bears its name only in colour, as the
// ghost plays it.
func (g *Game) keyNamesShown() bool {
	if look.Touch || g.Progress.KeyNamesOff || len(g.q.Tones) == 0 {
		return false
	}
	return g.traits.KeyNames && g.answered && g.bonus.Open()
}

// ghostPlays reports whether the keys go down as the tones sound, as if
// someone played them: in the comparison, in «Lytt», and once the answer
// is known; never while it is asked, nor while the bonus waits.
func (g *Game) ghostPlays() bool {
	return g.compare != nil || g.mode == modeListen || g.revealed()
}

// light strikes the key of the tone ev and holds it down in gold until
// down: on the piano as shown, an octave up or down to bring it onto the
// keys, in a lighter gold for a tone above them and a darker for one below.
func (g *Game) light(ev run.Event, down float64) {
	keys := g.pianoRange()
	shade := keys.Shade(ev.Midi)
	if ev.Low {
		// the cadence's bass, below the key's octave
		shade = piano.Below
	}
	g.piano.lights.Strike(piano.Stroke{Key: keys.Key(ev.Midi),
		Shade: shade, Until: down, Open: ev.Show}, look.Seconds())
}
