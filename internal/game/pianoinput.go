package game

import (
	"gehoer/internal/control"
	"gehoer/internal/look"
	"gehoer/internal/piano"
	"gehoer/internal/quiz"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// playKey sounds the piano key p semitones above the lowest.
func (g *Game) playKey(p int) { g.Player.Play(g.pianoRange().Lo + p) }

// pianoTap plays a key of the piano. In the bonus round the key is the
// answer and counts at once, like a played note: any key of the hidden
// tone's name is right, in whatever octave (pianoRight).
func (g *Game) pianoTap(p int, now float64) {
	if !g.piano.sounded[p] {
		g.playKey(p)
	}
	g.strike(p)
	if g.traits.PianoAnswers && len(g.q.Tones) > 0 && !g.answered &&
		g.mode != modeListen {
		c, _ := g.asks.Answer(g.round(), &g.q,
			quiz.Input{Midi: g.pianoRange().Lo + p})
		g.answer(c)
		return
	}
	if len(g.q.Tones) == 0 || !g.answered || !g.bonus.Open() {
		return
	}
	name, keys := g.Tongue.PitchName(p%12), g.pianoRange()
	if g.pianoRight(p, keys) {
		name = g.bonus.Names[0]
	}
	g.bonus.play(p, keys.Lo+p, name)
	g.sendBonus(now)
}

// pianoRight reports whether key p of a piano with these keys is the
// hidden tone. The bonus asks for its name, so any key of that name is
// right, in whatever octave: the one it sounded in may not be on the
// keys, and the name is the same.
func (g *Game) pianoRight(p int, keys piano.Range) bool {
	return (keys.Lo+p)%12 == g.hiddenTone().Midi%12
}

// VoiceArrived is called when recordings of the voice have come after
// the game began (the browser fetches them then, web/wasm/platform.js):
// those of the language now chosen are unpacked ahead.
func (g *Game) VoiceArrived() { voice.Unpack(g.Tongue) }

// SlideNow sounds the key a sliding finger has just come onto, at w in
// window pixels, the moment the browser says so, as TapNow does for a
// tap. It is silent if the finger was on that key already.
func (g *Game) SlideNow(w rl.Vector2) {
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

// TapNow sounds the piano key under a finger the moment it comes down, at
// w in window pixels. The browser hands the finger over between frames
// (gehoer_tap_now, cmd/gehoer/main_tinyweb.go), when the next frame may
// be a sixtieth of a second away. That frame then takes the tap without
// sounding it again.
func (g *Game) TapNow(w rl.Vector2) {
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
	onControl := rl.CheckCollisionPointRec(p, r.Rect) ||
		rl.CheckCollisionPointRec(p, n.Rect) ||
		(m.Label != "" && rl.CheckCollisionPointRec(p, m.Rect))
	return !onControl && g.keyAt(p) >= 0
}
