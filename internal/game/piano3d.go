package game

import (
	"fmt"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/piano"
	"math"
	"strings"
	"unicode"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// pianoLow is the lowest key of the piano: middle c, or in the bass clef
// the c two octaves down (one octave upright), so the keys lie where the
// notes on the staff are and only one key is the right one.
func (g *Game) pianoLow() int {
	if !g.bass() {
		if g.kind == drill.KindDegree {
			// tonetrinn lying down: the octave of the key to the right,
			// the cadence's bass in the octave below it, to the left
			if r := g.pianoRect(); r.Height > 0 && piano.Octaves(r.Width/r.Height) == 2 {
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

// pianoRange is the lowest and highest tone on the piano as it is shown now:
// one octave from middle c upright, two lying down.
func (g *Game) pianoRange() (lo, hi int) {
	r := g.pianoRect()
	n := 1
	if r.Height > 0 {
		n = piano.Octaves(r.Width / r.Height)
	}
	lo = g.pianoLow()
	return lo, lo + piano.Whites(n)/7*12 + piano.TopC(n) - 1
}

// piano3D holds the drawing surface and how far down each key is.
type piano3D struct {
	target rl.RenderTexture2D
	// caseTex is the case alone, as large as target: its wood is
	// worked out once and fetched from here (pianoFragNew, uMode);
	// caseFor tells what it was drawn for
	caseTex     rl.RenderTexture2D
	caseFor     look.Fingerprint
	w, h        int32       // the whole view, in pixels
	top, rows   int32       // the rows of it the surface holds (pianoRows)
	depth       [24]float32 // 0 up, 1 all the way down
	struckAt    [24]float64 // when the key was last struck
	litUntil    [24]float64 // a key played in the comparison: gold and down till then
	litAt       [24]float64 // when it was struck
	againAt     [24]float64 // struck again while down: up for a moment from then; 0 for not
	shadeAt     [24]float64 // from then its gold tells the octave heard: lighter above, darker below
	shadeBefore [24]int
	shade       [24]int            // +1 heard an octave (or more) above the keys, -1 below, 0 on them
	openly      [24]bool           // lit by a tone that gives nothing away (a cadence): shown also while the answer is asked
	openNext    bool               // the tone being lit now is such a one
	lowNext     bool               // and lies below the key's own octave: it is lit dark, as a tone below
	held        int                // the key the finger holds down, -1 for none
	sounded     [24]bool           // keys sounded as the finger came down (soundNow), till a frame takes the tap
	nameTex     rl.RenderTexture2D // the name pressed into a key, drawn once
	nameFor     string
	upright     map[string]rl.RenderTexture2D // the black keys' names, letter under letter
	drawn       look.Fingerprint              // what the surface shows: not drawn again unchanged
	slid        int                           // the key slideNow last sounded, else held
}

// keyColor is the colour of a key's top: white or black, or gold (the hidden
// tone) and red (a wrong key) when the bonus round is over.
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
		// tonetrinn: right is green and wrong is red on the keys too, as
		// on the buttons and the staff; the rest of the way home is gold
		if g.kind == drill.KindDegree && g.answered && len(g.q.tones) > 1 {
			if k.Pitch == g.keyOf(g.q.tones[1].midi) {
				return look.Right
			}
			if g.chosen >= 0 && g.chosen != g.q.choice && k.Pitch == g.keyOf(g.degreeTones(g.chosen, g.q.root)[1].midi) {
				return look.Wrong
			}
		}
		pk := &g.piano
		sh := pk.shade[k.Pitch]
		if look.Seconds() < pk.shadeAt[k.Pitch] {
			sh = pk.shadeBefore[k.Pitch] // the stroke before, till the key is struck again
		}
		switch sh {
		case 1:
			return look.StarLight // a tone above the keys: light, as high tones are
		case -1:
			return look.StarDeep // below: dark
		}
		return look.Star // played in the comparison: gold, as the bonus
	}
	if k.Black {
		return rl.NewColor(34, 33, 36, 255) // a key's black: not quite the ink, so its facets can catch the light
	}
	return look.KeyWhite
}

// keyColoured reports whether key k is drawn in a colour of its own, not
// its plain white or black: such a key bears its name.
func (g *Game) keyColoured(k piano.Key) bool {
	c := g.keyColor(k)
	return c != look.KeyWhite && c != rl.NewColor(34, 33, 36, 255)
}

// renderPiano draws the model onto its surface, sized to the piano's place
// on the screen in real pixels. It runs before the frame is drawn.
func (g *Game) renderPiano() {
	look.FollowTheme() // before the frame: the case's wood follows the theme
	r := g.pianoRect()
	scale, _ := look.ViewScale()
	scale *= look.DrawScale() // sharp on a Retina screen: as many pixels as are shown
	w, h := int32(r.Width*scale), int32(r.Height*scale)
	if w <= 0 || h <= 0 {
		return
	}
	p := &g.piano
	// each key moves towards down while held or just struck, else up
	now := look.Seconds()
	step := min(1, look.FrameSeconds()*28)
	for i := range p.depth {
		want := float32(0)
		if i == p.held || now-p.struckAt[i] < 0.12 || g.lit(i, now) {
			want = 1
		}
		if a := p.againAt[i]; a > 0 && now >= a && now < a+againLift && g.lit(i, now) {
			want = 0 // up between the two strokes
		}
		p.depth[i] += (want - p.depth[i]) * step
		if want == 0 && p.depth[i] < 0.001 {
			p.depth[i] = 0 // at rest: no endless tiny changes to draw
		}
	}
	// drawn again only when something on it has changed: the 3D piano is the
	// dearest thing on the screen, and mostly it stands still
	name, in := g.keyName()
	keyNames := g.keyNamesShown()
	// a hash, not a string: built every frame, a string was garbage for
	// the collector, whose pauses drop frames in the browser
	sig := look.Fingerprint(14695981039346656037)
	sig.Nums(int64(w), int64(h), int64(p.held), int64(math.Float32bits(in)))
	sig.Text(name)
	sig.Text(g.bonus.typed)
	sig.Col(look.Wood)
	if keyNames {
		sig.Nums(1)
	}
	for i, d := range p.depth {
		if d > 0 { // to a ten-thousandth, as the string had it
			sig.Nums(int64(i), int64(math.Round(float64(d)*1e4)))
		}
	}
	for _, k := range piano.OctaveKeys[piano.Octaves(float32(w)/float32(h))] {
		if c := g.keyColor(k); c != (rl.Color{}) {
			sig.Nums(int64(k.Pitch))
			sig.Col(c)
		}
	}
	top, rows := piano.Rows(r, scale, h)
	same := p.w == w && p.h == h && p.top == top && p.rows == rows
	if sig == p.drawn && same {
		return
	}
	p.drawn = sig
	if !same {
		if p.w > 0 {
			rl.UnloadRenderTexture(p.target)
		}
		p.top, p.rows = top, rows
		p.target = rl.LoadRenderTexture(w, rows)
		rl.SetTextureFilter(p.target.Texture, rl.FilterBilinear)
		// clamp, so the smoothing at the top edge does not wrap round and
		// pick up the dark wood from the bottom as a thin line
		rl.SetTextureWrap(p.target.Texture, rl.WrapClamp)
		p.w, p.h = w, h
	}
	look.Part("piano-names")
	var nameTex rl.RenderTexture2D
	if name != "" {
		nameTex = g.nameTexture(name) // drawn before the piano's own surface is open
	}
	// on a black key the answer's name stands as every black key's does:
	// capitals, one under the other
	var nameStack []rl.RenderTexture2D
	if name != "" {
		for _, r := range strings.ToUpper(name) {
			nameStack = append(nameStack, g.labelTexture(string(r), -1))
		}
	}
	// every key's name, as the answer's is written, and the letters typed
	// so far of the names that begin with them, filled
	var label, typed [12]rl.RenderTexture2D
	var stack [12][]rl.RenderTexture2D // a black key's letters, one by one
	// a key in colour bears its name, on every device: gold as the ghost
	// plays it, green, red. (A white or black key bears one only where it
	// is to be typed, keyNames.)
	litNames := false
	if !g.progress.KeyNamesOff {
		for _, k := range piano.OctaveKeys[piano.Octaves(float32(w)/float32(h))] {
			if g.keyColoured(k) {
				litNames = true
				break
			}
		}
	}
	if keyNames || litNames {
		for pc := range label {
			if isBlack(pc) {
				name := g.Tr(g.Tongue.PitchName(pc))
				name = strings.ToUpper(name)
				for _, r := range name {
					stack[pc] = append(stack[pc], g.labelTexture(string(r), -1))
				}
				continue
			}
			name := g.Tongue.PitchName(pc)
			label[pc] = g.labelTexture(name, -1)
			if n := g.typedOf(name); n > 0 {
				typed[pc] = g.labelTexture(name, n)
			}
		}
	}
	look.Part("piano-case")
	cam := piano.Camera(float32(w) / float32(h))
	// The phone's depth buffer has 16 bits. Spread over raylib's default
	// clip range (0.01 to 1000) that is far too coarse to tell neighbouring
	// keys apart; with the clip planes close around the piano it is enough.
	d := float64(rl.Vector3Distance(cam.Position, cam.Target))
	// open starts drawing the piano onto the surface t, as the eye
	// sees it; shut ends it
	open := func(t rl.RenderTexture2D) {
		rl.BeginTextureMode(t)
		// see-through: the piano stands on its own
		rl.ClearBackground(rl.Blank)
		// close around the piano, for the coarse depth buffer
		rl.SetClipPlanes(math.Max(1, d-10), d+10)
		rl.BeginMode3D(cam)
		// raylib's lens is for the shape of the surface, which holds
		// only some rows of the view: the view's own lens, cut to
		// those rows
		near := math.Max(1, d-10)
		up := near * math.Tan(float64(cam.Fovy)*math.Pi/360)
		side := up * float64(w) / float64(h)
		hi := up * (1 - 2*float64(p.top)/float64(h))
		lo := up * (1 - 2*float64(p.top+p.rows)/float64(h))
		rl.MatrixMode(rl.Projection)
		rl.LoadIdentity()
		rl.Frustum(-side, side, lo, hi, near, d+10)
		rl.MatrixMode(rl.Modelview)
		rl.DisableBackfaceCulling()
		rl.DrawRenderBatchActive()
		rl.EnableDepthTest()
	}
	shut := func() {
		rl.DrawRenderBatchActive()
		rl.EnableBackfaceCulling()
		rl.EndMode3D()
		rl.SetClipPlanes(0.01, 1000) // raylib's defaults again
		rl.EndTextureMode()
	}
	// the case, in the piano's own material: dark wood, light in the dark
	// theme; and the keys. The graphics card tips and lights them
	// (pianoshader.go); without it they are built here.
	n := piano.Octaves(float32(w) / float32(h))
	var cols [24]rl.Color
	for _, k := range piano.OctaveKeys[n] {
		cols[k.Pitch] = g.keyColor(k)
	}
	piano.Eye = cam.Position
	piano.Mode = 0
	if piano.Look == 1 {
		// the case alone, kept as a picture: its wood is worked out
		// when the surface, the eye or the wood changes, never for a
		// key that moves
		want := look.Fingerprint(14695981039346656037)
		want.Nums(int64(w), int64(h), int64(p.top), int64(p.rows),
			int64(n))
		eye := [...]float32{cam.Position.X, cam.Position.Y,
			cam.Position.Z, cam.Target.X, cam.Target.Y,
			cam.Target.Z, cam.Fovy}
		for _, v := range eye {
			want.Nums(int64(math.Float32bits(v)))
		}
		want.Col(look.Wood)
		if p.caseFor != want {
			if p.caseTex.ID != 0 {
				rl.UnloadRenderTexture(p.caseTex)
			}
			p.caseTex = rl.LoadRenderTexture(w, p.rows)
			rl.SetTextureFilter(p.caseTex.Texture, rl.FilterPoint)
			p.caseFor = want
			piano.Mode = 1
			open(p.caseTex)
			piano.DrawMesh(n, &p.depth, &cols, look.Wood)
			shut()
		}
		piano.Mode, piano.Bake = 2, p.caseTex.Texture
		piano.Size = [2]float32{float32(w), float32(p.rows)}
	}
	look.Part("piano-keys")
	open(p.target)
	if !piano.DrawMesh(n, &p.depth, &cols, look.Wood) {
		piano.CaseBoxes(n, func(x0, x1, y0, y1, z0, z1 float32) { piano.Block(x0, x1, y0, y1, z0, z1, look.Wood) })
		for _, k := range piano.OctaveKeys[n] {
			piano.DrawKey(k, p.depth[k.Pitch], cols[k.Pitch])
		}
	}
	look.Part("piano-labels")
	if nameTex.ID != 0 || keyNames || litNames {
		// the name of the hidden tone, pressed into its key once he says it;
		// with a keyboard, in the bonus, every key's name, which is typed
		rl.DrawRenderBatchActive()
		rl.DisableDepthTest()
		for _, k := range piano.OctaveKeys[n] {
			named := nameTex.ID != 0 && g.pianoRight(k.Pitch)
			// with a keyboard every key bears its name, to be typed; on the
			// phone only a key in colour, as the ghost plays it: a key the
			// finger taps, white as it is, bears none
			if !named && !(litNames && g.keyColoured(k)) && !(keyNames && !look.Touch) {
				continue
			}
			switch {
			case named:
				// the answer's own name, on every device: it stays when
				// the letters to type have gone
				if k.Black {
					piano.PressStack(k, nameStack, 0, g.keyColor(k), g.piano.depth[k.Pitch])
				} else {
					piano.PressName(k, nameTex, g.keyColor(k), in, g.piano.depth[k.Pitch])
				}
			case len(stack[k.Pitch%12]) > 0:
				piano.PressStack(k, stack[k.Pitch%12], g.typedOf(g.Tongue.PitchName(k.Pitch%12)), g.keyColor(k), g.piano.depth[k.Pitch])
			case label[k.Pitch%12].ID != 0:
				piano.PressLabel(k, label[k.Pitch%12], typed[k.Pitch%12], g.keyColor(k), g.piano.depth[k.Pitch])
			}
		}
		rl.DrawRenderBatchActive()
		rl.EnableDepthTest()
	}
	look.Part("piano-close")
	shut()
}

// strike starts the press animation of a key.
func (g *Game) strike(pitch int) { g.piano.struckAt[pitch] = look.Seconds() }

// keyAt is the key under a point of the canvas, found by casting a ray from
// the camera through it into the model; -1 when there is none.
func (g *Game) keyAt(pt rl.Vector2) int {
	r := g.pianoRect()
	p := &g.piano
	if p.w == 0 || !rl.CheckCollisionPointRec(pt, r) {
		return -1
	}
	u := (pt.X - r.X) / r.Width * float32(p.w)
	v := (pt.Y - r.Y) / r.Height * float32(p.h)
	ray := rl.GetScreenToWorldRayEx(rl.NewVector2(u, v), piano.Camera(float32(p.w)/float32(p.h)), p.w, p.h)
	best, bestDist := -1, float32(math.MaxFloat32)
	for _, k := range piano.OctaveKeys[piano.Octaves(float32(p.w)/float32(p.h))] {
		hit := rl.GetRayCollisionBox(ray, rl.NewBoundingBox(rl.NewVector3(k.X0, k.Y0, k.Z0), rl.NewVector3(k.X1, k.Y1, k.Z1)))
		if hit.Hit && hit.Distance < bestDist {
			best, bestDist = k.Pitch, hit.Distance
		}
	}
	return best
}

// drawPiano puts the rendered model over the dock. It is an object of its
// own, drawn above the buttons and running over their edges.
func (g *Game) drawPiano() {
	r := g.pianoRect()
	p := &g.piano
	if p.w == 0 {
		return
	}
	// render textures are upside down
	src := rl.NewRectangle(0, 0, float32(p.w), -float32(p.rows))
	// the surface holds only the rows the piano stands in
	k := r.Height / float32(p.h)
	dst := rl.NewRectangle(r.X, r.Y+float32(p.top)*k,
		r.Width, float32(p.rows)*k)
	rl.DrawTexturePro(p.target.Texture, src, dst, rl.Vector2{}, 0, rl.White)
}

// keyName is the name of the hidden tone to press into its key, and how far
// it has come in (0 to 1); "" when there is none. It comes on the key the
// very frame the key turns green: the same test as keyColor.
func (g *Game) keyName() (string, float32) {
	b := &g.bonus
	if !g.bonusShown() || len(b.names) == 0 || sayToneName && b.namedAt == 0 {
		return "", 0
	}
	name := []rune(g.Tr(b.names[0]))
	name[0] = unicode.ToUpper(name[0]) // a capital, as on a key
	return string(name), 1
}

// bonusShown reports whether the bonus round is over and its keys show the
// answer, green and red.
func (g *Game) bonusShown() bool {
	return g.answered && g.bonus.state != bonusPending && g.bonus.state != bonusNone && len(g.q.tones) > 0
}

// nameTexture is the name drawn once, white on clear, to lay on a key.
func (g *Game) nameTexture(name string) rl.RenderTexture2D {
	p := &g.piano
	if p.nameFor == name && p.nameTex.ID != 0 {
		return p.nameTex
	}
	if p.nameTex.ID != 0 {
		rl.UnloadRenderTexture(p.nameTex)
	}
	const size = 128 // the font's own size: sharp
	m := rl.MeasureTextEx(g.ButtonFont, name, size, 0)
	t := rl.LoadRenderTexture(int32(m.X)+16, int32(m.Y)+8)
	rl.SetTextureFilter(t.Texture, rl.FilterBilinear)
	rl.BeginTextureMode(t)
	rl.ClearBackground(rl.NewColor(255, 255, 255, 0)) // white, so the soft edges stay white
	rl.DrawTextEx(g.ButtonFont, name, rl.NewVector2(8, 4), size, 0, rl.White)
	rl.EndTextureMode()
	p.nameTex, p.nameFor = t, name
	return t
}

// labelTexture is a key's name as the answer's is written (nameTexture):
// across, its first letter a capital, white on clear, drawn once: all its
// letters, or (upTo ≥ 0) only the first upTo, in the same places, to fill
// the ones typed.
func (g *Game) labelTexture(name string, upTo int) rl.RenderTexture2D {
	p := &g.piano
	letters := []rune(g.Tr(name))
	letters[0] = unicode.ToUpper(letters[0])
	key := fmt.Sprint(string(letters), "/", upTo)
	if t, ok := p.upright[key]; ok {
		return t
	}
	if p.upright == nil {
		p.upright = map[string]rl.RenderTexture2D{}
	}
	const size = 128 // the font's own size: sharp
	m := rl.MeasureTextEx(g.ButtonFont, string(letters), size, 0)
	t := rl.LoadRenderTexture(int32(m.X)+16, int32(m.Y)+8)
	rl.SetTextureFilter(t.Texture, rl.FilterBilinear)
	rl.BeginTextureMode(t)
	rl.ClearBackground(rl.NewColor(255, 255, 255, 0)) // white, so the soft edges stay white
	shown := letters
	if upTo >= 0 && upTo < len(letters) {
		shown = letters[:upTo]
	}
	rl.DrawTextEx(g.ButtonFont, string(shown), rl.NewVector2(8, 4), size, 0, rl.White)
	rl.EndTextureMode()
	p.upright[key] = t
	return t
}

// keyNamesShown tells whether the keys show their names, where a key is an
// answer: unless they are turned off in the settings, while the hidden
// tone can still be named for a star, and in tonetrinn while the degree is
// asked for. On the phone too, where they are tapped. Once the round is
// over they all go at once, and only the answer's key keeps its name
// (keyName).
func (g *Game) keyNamesShown() bool {
	if g.progress.KeyNamesOff || len(g.q.tones) == 0 {
		return false
	}
	if g.kind == drill.KindDegree {
		// a degree is not typed: a key bears its name only in colour
		return false
	}
	return g.answered && g.bonus.state == bonusPending
}

// typedOf is how many letters of the name have been typed, if what is
// typed so far is how the name begins; else 0.
func (g *Game) typedOf(name string) int {
	t := []rune(strings.ToLower(g.bonus.typed))
	n := []rune(strings.ToLower(g.Tr(name)))
	if g.bonus.state != bonusPending || len(t) == 0 || len(t) > len(n) || string(n[:len(t)]) != string(t) {
		return 0
	}
	return len(t)
}

// isBlack reports whether the pitch class pc is a black key.
func isBlack(pc int) bool { return pc == 1 || pc == 3 || pc == 6 || pc == 8 || pc == 10 }

// pianoRect is where the 3D piano is drawn. On the Mac it stands under the
// staff, like the keys under the music on a piano's desk, and wide; it is
// there to be seen more than played.
func (g *Game) pianoRect() rl.Rectangle {
	if look.Touch {
		return g.phone().pianoView
	}
	// wide, centred on the window, and between the staff above and the
	// answers below with the same room on both sides: more than the answers
	// stand apart, so the wood does not read as one more row of them
	w := min(1000, (look.ScreenWidth-2*look.Margin)*look.ReadDial("mac.piano.breidd", 0.85, 0.3, 1))
	st := g.macStaff()
	above := st.Y + st.Height
	if g.bandCanvas.Height > 0 {
		above = max(above, g.bandCanvas.Y+g.bandCanvas.Height) // the band over the hidden notes reaches lower
	}
	room := look.ReadDial("mac.piano.luft", 24, 6, 60)
	r := piano.Between((look.ScreenWidth-w)/2, w, above+room, g.macAnswersTop()-room)
	return nudged("piano", r)
}

// RenderPiano draws the 3D piano for the next frame (for the layout preview).
func (g *Game) RenderPiano() {
	if g.screen == screenExercise {
		g.renderPiano()
	}
}

// lit reports whether key p is held down in gold now, with its name: a
// tone of the comparison after a wrong answer, or of the shape played in
// «Lytt», for as long as its shape rings.
func (g *Game) lit(p int, now float64) bool {
	return (g.ghostPlays() || g.piano.openly[p]) && now < g.piano.litUntil[p]
}

// ghostPlays reports whether the keys go down as the tones sound, as if
// someone played them: in the comparison, in «Lytt», and once the answer
// is known; never while it is asked, nor while the bonus waits.
func (g *Game) ghostPlays() bool {
	return g.compare != nil || g.mode == modeListen || g.revealed()
}

const (
	againGap  = 0.22 // between two strokes on one key, when both tones came at once
	againLift = 0.08 // how long the key is up between them
)

// keyOf is the key a tone is played on: by octaves onto the keys shown,
// as light lays it.
func (g *Game) keyOf(midi int) int {
	lo, hi := g.pianoRange()
	for midi < lo {
		midi += 12
	}
	for midi > hi {
		midi -= 12
	}
	return midi - g.pianoLow()
}

// light strikes the key of midi and holds it down in gold until down: on
// the piano as shown, an octave up or down to bring it onto the keys, in a
// lighter gold for a tone above them and a darker for one below.
func (g *Game) light(midi int, down float64) {
	tone := midi
	lo, hi := g.pianoRange()
	for midi < lo {
		midi += 12
	}
	for midi > hi {
		midi -= 12
	}
	p := midi - g.pianoLow()
	if p >= 0 && p < len(g.piano.openly) {
		g.piano.openly[p] = g.piano.openNext
	}
	if p < 0 || p >= len(g.piano.litUntil) {
		return
	}
	pk := &g.piano
	now := look.Seconds()
	at := now
	if pk.openNext && now < pk.litUntil[p] && pk.againAt[p] == 0 {
		// a cadence's tone held over into the next chord, or doubled in
		// it: the key stays down, it does not bounce
		pk.litUntil[p] = max(pk.litUntil[p], down)
		return
	}
	pk.againAt[p] = 0
	pk.shadeBefore[p] = pk.shade[p]
	if now < pk.litUntil[p] {
		// still down from a tone before: the ghost player lets it up and
		// strikes it again, a moment later when both came at once
		at = max(now, pk.litAt[p]+againGap)
		pk.againAt[p] = at
	} else {
		pk.litAt[p] = now
	}
	pk.shadeAt[p] = at
	switch {
	case pk.lowNext:
		pk.shade[p] = -1 // the cadence's bass, below the key's octave
	case tone > midi:
		pk.shade[p] = 1
	case tone < midi:
		pk.shade[p] = -1
	default:
		pk.shade[p] = 0
	}
	pk.litUntil[p] = max(down, at+againLift+0.1)
}
