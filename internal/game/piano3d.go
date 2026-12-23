package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/look"
	"gehoer/internal/piano"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// pianoRange is the tones on the piano as it is shown now: one octave
// upright, two lying down.
func (g *Game) pianoRange() piano.Range {
	r := g.pianoRect()
	n := 1
	if r.Height > 0 {
		n = piano.Octaves(r.Width / r.Height)
	}
	// tonetrinn lying down: the octave of the key to the right, the
	// cadence's bass in the octave below it, to the left
	return piano.RangeOf(n, g.bass(), g.traits.LowBass)
}

// piano3D is the piano on the exercise screen.
type piano3D struct {
	// surface is the piano as it is shown: its picture, and how far
	// down each key is
	surface piano.Surface
	// lights are the keys that go down in gold as the tones sound
	lights piano.Lights
	// names are the pictures of the names on the keys
	names piano.Names
	held  int // the key the finger holds down, -1 for none
	slid  int // the key SlideNow last sounded, else held
	// keys sounded as the finger came down (TapNow), till a frame
	// takes the tap
	sounded [24]bool
}

// keyColor is the colour of a key's top: white or black, or gold (the
// hidden tone) and red (a wrong key) when the bonus round is over. keys
// are the tones on the piano (pianoRange): asked for once a frame.
func (g *Game) keyColor(k piano.Key, keys piano.Range) rl.Color {
	if g.bonusShown() {
		switch {
		case g.pianoRight(k.Pitch, keys):
			return look.Star // the bonus is gold: its key too
		case k.Pitch == g.bonus.key-1:
			return look.Wrong
		}
	}
	now := look.Seconds()
	if g.piano.lights.Lit(k.Pitch, g.ghostPlays(), now) {
		// tonetrinn: right is green and wrong is red on the keys too,
		// as on the buttons and the staff; the rest of the way home is
		// gold
		if g.traits.PianoAnswers && g.answered &&
			len(g.q.Tones) > 1 {
			if k.Pitch == keys.Key(g.q.Tones[1].Midi) {
				return look.Right
			}
			if g.chosen >= 0 && g.chosen != g.q.Choice {
				chosen := g.shapeTones(g.chosen)[1]
				if k.Pitch == keys.Key(chosen.Midi) {
					return look.Wrong
				}
			}
		}
		// played in the comparison: gold, as the bonus
		return g.piano.lights.Shade(k.Pitch, now).Gold()
	}
	if k.Black {
		return piano.KeyBlack
	}
	return look.KeyWhite
}

// renderPiano draws the model onto its surface, sized to the piano's
// place on the screen in real pixels. It runs before the frame is
// drawn. The game says what the piano shows (pianoFrame); the piano
// draws it.
func (g *Game) renderPiano() {
	// before the frame: the case's wood follows the theme
	look.FollowTheme()
	var f piano.Frame
	g.pianoFrame(&f, g.pianoRect())
	g.piano.surface.Render(&f)
}

// strike starts the press animation of a key.
func (g *Game) strike(pitch int) { g.piano.surface.Strike(pitch) }

// pianoFrame fills in f: what the piano in the view r is to show this
// frame.
func (g *Game) pianoFrame(f *piano.Frame, r rl.Rectangle) {
	p := &g.piano
	now := look.Seconds()
	f.Rect = r
	f.Held = p.held
	all := g.ghostPlays()
	for i := range f.Lit {
		f.Lit[i] = p.lights.Lit(i, all, now)
		f.Lift[i] = f.Lit[i] && p.lights.Lifted(i, now)
	}
	// only the keys shown: the piano reads no other colour, and each
	// is worked out every frame
	shown, keys := piano.KeysShown(r), g.pianoRange()
	for _, k := range shown {
		f.Colors[k.Pitch] = g.keyColor(k, keys)
	}
	f.Name = g.keyName()
	if f.Name != "" {
		for _, k := range shown {
			f.Right[k.Pitch] = g.pianoRight(k.Pitch, keys)
		}
	}
	f.Typed = g.bonus.Typed
	f.KeyNames = g.keyNamesShown()
	f.NamesOff = g.Progress.KeyNamesOff
	typed := ""
	if g.bonus.Open() {
		typed = g.bonus.Typed
	}
	p.names.Set(g.ButtonFont, g.Tongue, typed)
	f.Letters = &p.names
}

// drawPiano puts the rendered model over the dock. It is an object of
// its own, drawn above the buttons and running over their edges.
func (g *Game) drawPiano() { g.piano.surface.Draw(g.pianoRect()) }

// pianoRect is where the 3D piano is drawn. On the Mac it stands under
// the staff, like the keys under the music on a piano's desk, and wide;
// it is there to be seen more than played.
func (g *Game) pianoRect() rl.Rectangle {
	if look.Touch {
		return g.phoneLayoutNow().PianoView
	}
	return nudged("piano", g.macLayoutNow().PianoView)
}

// RenderPiano draws the 3D piano for the next frame (for the layout
// preview).
func (g *Game) RenderPiano() {
	if g.Screen == commons.ScreenExercise {
		g.renderPiano()
	}
}
