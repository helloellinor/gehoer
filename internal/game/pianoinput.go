package game

import (
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// playKey sounds the piano key p semitones above middle c.
func (g *Game) playKey(p int) { g.Player.Play(g.pianoLow() + p) }

// pianoTap plays a key of the piano. In the bonus round the key is the
// answer and counts at once, like a played note: any key of the hidden
// tone's name is right, in whatever octave (pianoRight).
func (g *Game) pianoTap(p int, now float64) {
	if !g.piano.sounded[p] {
		g.playKey(p)
	}
	g.strike(p)
	if g.kind == drill.KindDegree && len(g.q.tones) > 0 && !g.answered && g.mode != modeListen {
		// a degree is answered on the piano too: the key of its name
		if c := g.degreeKey(p); c >= 0 {
			g.answer(c)
		}
		return
	}
	if len(g.q.tones) == 0 || !g.answered || g.bonus.state != bonusPending {
		return
	}
	b := &g.bonus
	b.key = p + 1
	b.typed = g.Tongue.PitchName(p % 12)
	if g.pianoRight(p) {
		b.typed = b.names[0]
	}
	g.sendBonus(now)
}

// pianoRight reports whether key p is the hidden tone. The bonus asks for
// its name, so any key of that name is right, in whatever octave: the
// one it sounded in may not be on the keys, and the name is the same.
func (g *Game) pianoRight(p int) bool {
	return (g.pianoLow()+p)%12 == g.hiddenTone().midi%12
}

// TapNow, set by the game, sounds the piano key under a finger the moment
// it comes down, in window pixels. The browser hands the finger over
// between frames (cmd/gehoer/main_web_touch.go); the next frame may be a sixtieth of
// a second away. That frame then takes the tap without sounding it again.
var TapNow func(rl.Vector2)

// VoiceArrived is called when recordings of the voice have come after
// the game began (the browser fetches them then, web/wasm/platform.js):
// those of the language now chosen are unpacked ahead.
var VoiceArrived func()

// Finger, set by the browser on a phone (cmd/gehoer/main_web_touch.go), is where the
// finger is, in window pixels, and whether it is down: as the page saw it
// last, not as raylib passes it on, which lagged a sliding finger.
var Finger func() (rl.Vector2, bool)

// SlideNow, set by the game, sounds the key a sliding finger has just
// come onto, the moment the browser says so, as TapNow does for a tap.
var SlideNow func(rl.Vector2)

// slideNow sounds the key under w if the finger was not on it already.
func (g *Game) slideNow(w rl.Vector2) {
	if control.OnPianoAt == nil {
		return
	}
	scale, offset := look.ViewScale()
	p := rl.NewVector2((w.X-offset.X)/scale, (w.Y-offset.Y)/scale)
	if !control.OnPianoAt(p) {
		return
	}
	k := g.keyAt(p)
	if k < 0 || k == g.piano.slid {
		return
	}
	g.piano.slid = k
	if k != g.piano.held && !g.piano.sounded[k] {
		g.playKey(k)
		g.piano.sounded[k] = true // the next frame strikes it, silently
	}
}

func (g *Game) soundNow(w rl.Vector2) {
	if control.OnPianoAt == nil {
		return // the last frame showed no piano
	}
	scale, offset := look.ViewScale()
	p := rl.NewVector2((w.X-offset.X)/scale, (w.Y-offset.Y)/scale)
	if !control.OnPianoAt(p) {
		return
	}
	k := g.keyAt(p)
	g.playKey(k)
	g.piano.sounded[k] = true
}

// pianoTakes reports whether a tap at p goes to a key of the piano: it
// lies on a key and not on a control button.
func (g *Game) pianoTakes(p rl.Vector2) bool {
	r, n, m := g.controlButtons()
	onControl := rl.CheckCollisionPointRec(p, r.Rect) || rl.CheckCollisionPointRec(p, n.Rect) ||
		(m.Label != "" && rl.CheckCollisionPointRec(p, m.Rect))
	return !onControl && g.keyAt(p) >= 0
}
