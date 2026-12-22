package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/piano"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// pianoLow is the lowest key of the piano: middle c, or in the bass
// clef the c two octaves down (one octave upright), so the keys lie
// where the notes on the staff are and only one key is the right one.
func (g *Game) pianoLow() int {
	if !g.bass() {
		if g.kind == drill.KindDegree {
			// tonetrinn lying down: the octave of the key to the
			// right, the cadence's bass in the octave below it, to
			// the left
			r := g.pianoRect()
			lying := r.Height > 0 &&
				piano.Octaves(r.Width/r.Height) == 2
			if lying {
				return 48
			}
		}
		return 60
	}
	r := g.pianoRect()
	if r.Height > 0 && piano.Octaves(r.Width/r.Height) == 2 {
		return 36
	}
	return 48
}

// pianoRange is the lowest and highest tone on the piano as it is shown
// now: one octave from middle c upright, two lying down.
func (g *Game) pianoRange() (lo, hi int) {
	r := g.pianoRect()
	n := 1
	if r.Height > 0 {
		n = piano.Octaves(r.Width / r.Height)
	}
	lo = g.pianoLow()
	return lo, lo + piano.Whites(n)/7*12 + piano.TopC(n) - 1
}

// piano3D holds the drawing surface and which keys are lit.
type piano3D struct {
	// surface is the piano as it is shown: its picture, and how far
	// down each key is
	surface piano.Surface
	// a key played in the comparison: gold and down till then
	litUntil [24]float64
	litAt    [24]float64 // when it was struck
	// struck again while down: up for a moment from then; 0 for not
	againAt [24]float64
	// from then its gold tells the octave heard: lighter above,
	// darker below
	shadeAt     [24]float64
	shadeBefore [24]int
	// +1 heard an octave (or more) above the keys, -1 below, 0 on them
	shade [24]int
	// lit by a tone that gives nothing away (a cadence): shown also
	// while the answer is asked
	openly   [24]bool
	openNext bool // the tone being lit now is such a one
	// and lies below the key's own octave: it is lit dark, as a tone
	// below
	lowNext bool
	held    int // the key the finger holds down, -1 for none
	// keys sounded as the finger came down (soundNow), till a frame
	// takes the tap
	sounded [24]bool
	nameTex rl.RenderTexture2D // the name pressed into a key, drawn once
	nameFor string
	// the black keys' names, letter under letter
	upright map[string]rl.RenderTexture2D
	slid    int // the key slideNow last sounded, else held
}

// keyColor is the colour of a key's top: white or black, or gold (the
// hidden tone) and red (a wrong key) when the bonus round is over.
func (g *Game) keyColor(k piano.Key) rl.Color {
	if g.bonusShown() {
		switch {
		case g.pianoRight(k.Pitch):
			return look.Star // the bonus is gold: its key too
		case k.Pitch == g.bonus.key-1:
			return look.Wrong
		}
	}
	if g.lit(k.Pitch, look.Seconds()) {
		// tonetrinn: right is green and wrong is red on the keys too,
		// as on the buttons and the staff; the rest of the way home is
		// gold
		if g.kind == drill.KindDegree && g.answered &&
			len(g.q.tones) > 1 {
			if k.Pitch == g.keyOf(g.q.tones[1].midi) {
				return look.Right
			}
			if g.chosen >= 0 && g.chosen != g.q.choice {
				chosen := g.degreeTones(g.chosen, g.q.root)[1]
				if k.Pitch == g.keyOf(chosen.midi) {
					return look.Wrong
				}
			}
		}
		pk := &g.piano
		sh := pk.shade[k.Pitch]
		if look.Seconds() < pk.shadeAt[k.Pitch] {
			// the stroke before, till the key is struck again
			sh = pk.shadeBefore[k.Pitch]
		}
		switch sh {
		case 1:
			// a tone above the keys: light, as high tones are
			return look.StarLight
		case -1:
			return look.StarDeep // below: dark
		}
		return look.Star // played in the comparison: gold, as the bonus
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
	for i := range f.Lit {
		f.Lit[i] = g.lit(i, now)
		a := p.againAt[i]
		f.Lift[i] = f.Lit[i] && a > 0 && now >= a && now < a+againLift
	}
	// only the keys shown: the piano reads no other colour, and each
	// is worked out every frame
	shown := piano.KeysShown(r)
	for _, k := range shown {
		f.Colors[k.Pitch] = g.keyColor(k)
	}
	f.Name, f.In = g.keyName()
	if f.Name != "" {
		for _, k := range shown {
			f.Right[k.Pitch] = g.pianoRight(k.Pitch)
		}
	}
	f.Typed = g.bonus.typed
	f.KeyNames = g.keyNamesShown()
	f.NamesOff = g.Progress.KeyNamesOff
	f.Letters = (*keyLetters)(g)
}

// drawPiano puts the rendered model over the dock. It is an object of
// its own, drawn above the buttons and running over their edges.
func (g *Game) drawPiano() { g.piano.surface.Draw(g.pianoRect()) }

// pianoRect is where the 3D piano is drawn. On the Mac it stands under
// the staff, like the keys under the music on a piano's desk, and wide;
// it is there to be seen more than played.
func (g *Game) pianoRect() rl.Rectangle {
	if look.Touch {
		return g.phoneLayoutNow().pianoView
	}
	// wide, centred on the window, and between the staff above and the
	// answers below with the same room on both sides: more than the
	// answers stand apart, so the wood does not read as one more row
	// of them
	breadth := look.ReadDial("mac.piano.breidd", 0.85, 0.3, 1)
	w := min(1000, (look.ScreenWidth-2*look.Margin)*breadth)
	st := g.macStaff()
	above := st.Y + st.Height
	if g.bandCanvas.Height > 0 {
		// the band over the hidden notes reaches lower
		above = max(above, g.bandCanvas.Y+g.bandCanvas.Height)
	}
	room := look.ReadDial("mac.piano.luft", 24, 6, 60)
	r := piano.Between((look.ScreenWidth-w)/2, w, above+room,
		g.macAnswersTop()-room)
	return nudged("piano", r)
}

// RenderPiano draws the 3D piano for the next frame (for the layout
// preview).
func (g *Game) RenderPiano() {
	if g.Screen == commons.ScreenExercise {
		g.renderPiano()
	}
}
