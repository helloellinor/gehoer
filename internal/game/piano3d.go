package game

import (
	"fmt"
	"math"
	"os"
	"strings"
	"unicode"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The piano on a phone is a small 3D model: one octave of keys as low-poly
// boxes on a key bed, seen from above and in front, as when sitting at a
// piano. A key pressed tips down about its far end, as a real key does on
// its balance rail, and comes up again when let go.
//
// World units: a white key is 1 wide and keyLen long; x runs along the
// keyboard, y up, and z from the far end (negative) towards the player (0).

const (
	keyLen    = 5.0             // white key, front to back
	keyH      = 0.7             // white key, height of its top
	blackLen  = keyLen / golden // black key, from the back: φ, 3.09
	blackTop  = 1.05            // black key, height of its top
	keyGap    = 0.012           // half the gap between white keys: they almost touch
	pressTilt = 0.32            // how far the front of a pressed key goes down
)

// pianoLow is the lowest key of the piano: middle c, or in the bass clef
// the c two octaves down (one octave upright), so the keys lie where the
// notes on the staff are and only one key is the right one.
func (g *Game) pianoLow() int {
	if !g.bass() {
		if g.kind == kindDegree {
			// tonetrinn lying down: the octave of the key to the right,
			// the cadence's bass in the octave below it, to the left
			if r := g.pianoRect(); r.Height > 0 && octaves(r.Width/r.Height) == 2 {
				return 48
			}
		}
		return 60
	}
	r := g.pianoRect()
	if r.Height > 0 && octaves(r.Width/r.Height) == 2 {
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
		n = octaves(r.Width / r.Height)
	}
	lo = g.pianoLow()
	return lo, lo + whites(n)/7*12 + topC(n) - 1
}

// pianoKey3D is a key of the model: its box when up, and its pitch.
type pianoKey3D struct {
	pitch          int // semitones above middle c: 0 = c ... 23 = the h above
	black          bool
	x0, x1, y0, y1 float32
	z0, z1         float32 // far end, near end
	// a white key is narrower at the back, where the black keys lie
	// beside it: bx0 and bx1 are its sides there
	bx0, bx1 float32
}

// blackKeys are the centres of the black keys, in white-key widths from
// the left of the octave, and their pitches.
var blackKeys = []struct {
	at    float32
	pitch int
}{{0.92, 1}, {2.08, 3}, {3.88, 6}, {5, 8}, {6.12, 10}}

const blackHalf = 0.29 // half the width of a black key

// whites is how many white keys the piano has with n octaves: upright
// one, lying down two, which hold every question as it is.
func whites(n int) int { return 7*n + topC(n) }

// caseWide is how wide the case is: as the white keys.
func caseWide(n int) float32 { return float32(whites(n)) }

// topC is 1 when the piano has the c above its octaves. None has now:
// upright, the extra c was confusing (2026-12-12).
func topC(n int) int { return 0 }

// keysFor builds the keys of one or two octaves, white keys first.
func keysFor(octaves int) []pianoKey3D {
	var keys []pianoKey3D
	for o := 0; o < octaves+topC(octaves); o++ {
		x := float32(7 * o)
		for i, p := range []int{0, 2, 4, 5, 7, 9, 11} {
			if o == octaves && p > 0 {
				break // the c above the octave alone
			}
			k := pianoKey3D{pitch: 12*o + p, x0: x + float32(i) + keyGap, x1: x + float32(i+1) - keyGap, y0: 0, y1: keyH, z0: -keyLen, z1: 0}
			k.bx0, k.bx1 = k.x0, k.x1
			if o == octaves {
				// the c on top, as a keyboard ends: whole, no black key
				// beside it and no notch for one
				keys = append(keys, k)
				continue
			}
			for _, b := range blackKeys {
				c := x + b.at
				if c > k.x0 && c < k.x1+keyGap*2 && c < (k.x0+k.x1)/2+0.6 && c > (k.x0+k.x1)/2 {
					k.bx1 = c - blackHalf - keyGap // a black key on the right
				}
				if c < k.x1 && c > k.x0-keyGap*2 && c < (k.x0+k.x1)/2 {
					k.bx0 = c + blackHalf + keyGap // a black key on the left
				}
			}
			keys = append(keys, k)
		}
	}
	for o := 0; o < octaves; o++ {
		x := float32(7 * o)
		for _, b := range blackKeys {
			keys = append(keys, pianoKey3D{pitch: 12*o + b.pitch, black: true, x0: x + b.at - blackHalf, x1: x + b.at + blackHalf, y0: 0.35, y1: blackTop, z0: -keyLen, z1: -keyLen + blackLen})
		}
	}
	return keys
}

var octaveKeys = [3][]pianoKey3D{nil, keysFor(1), keysFor(2)}

// octaves is how many octaves the piano shows: two on a long flat surface
// (the phone lying down), one when upright.
func octaves(aspect float32) int {
	if aspect > 2.5 {
		return 2
	}
	return 1
}

// piano3D holds the drawing surface and how far down each key is.
type piano3D struct {
	target rl.RenderTexture2D
	// caseTex is the case alone, as large as target: its wood is
	// worked out once and fetched from here (pianoFragNew, uMode);
	// caseFor tells what it was drawn for
	caseTex     rl.RenderTexture2D
	caseFor     fingerprint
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
	drawn       fingerprint                   // what the surface shows: not drawn again unchanged
	slid        int                           // the key slideNow last sounded, else held
}

// fingerprint is a fingerprint (FNV-1a) of what the piano shows, built
// without making garbage
type fingerprint uint64

func (a *fingerprint) byte(b byte) { *a = (*a ^ fingerprint(b)) * 1099511628211 }

func (a *fingerprint) nums(ns ...int64) {
	for _, n := range ns {
		for i := 0; i < 64; i += 8 {
			a.byte(byte(n >> i))
		}
	}
}

func (a *fingerprint) text(s string) {
	a.nums(int64(len(s))) // so "ab"+"c" and "a"+"bc" differ
	for i := 0; i < len(s); i++ {
		a.byte(s[i])
	}
}

func (a *fingerprint) col(c rl.Color) {
	a.byte(c.R)
	a.byte(c.G)
	a.byte(c.B)
	a.byte(c.A)
}

// camera looks at the keys from in front and a little above, as when
// sitting at a piano: the keys run back into the screen, narrowing towards
// the back. It stands as near as it can with the whole piano, case and all,
// inside a surface of the given shape, so nothing of it is cut off.
func pianoCamera(aspect float32) rl.Camera3D {
	// asked several times a frame, for a shape or two of piano: kept
	key := [3]float32{aspect, dial("klaver.vinkel", 20, 4, 60), dial("klaver.linse", 10, 2, 60)}
	if cam, ok := cameras[key]; ok {
		return cam
	}
	if len(cameras) > 16 { // a window being resized
		cameras = map[[3]float32]rl.Camera3D{}
	}
	cameras[key] = findPianoCamera(aspect, float64(key[1]), key[2])
	return cameras[key]
}

var cameras = map[[3]float32]rl.Camera3D{}

// caseCorners are the corners of the piano's case, the key bed and the
// rail behind the keys, and the tops of the black keys above the rail.
func caseCorners(n int) []rl.Vector3 {
	wide := caseWide(n)
	var pts []rl.Vector3
	for _, x := range []float32{-0.2, wide + 0.2} {
		for _, y := range []float32{-pressTilt - 0.3, 0.75} {
			for _, z := range []float32{-keyLen - 0.5, 0.2} {
				pts = append(pts, rl.NewVector3(x, y, z))
			}
		}
	}
	for _, x := range []float32{0.6, wide - 0.6} {
		for _, z := range []float32{-keyLen, -keyLen + blackLen} {
			pts = append(pts, rl.NewVector3(x, blackTop, z))
		}
	}
	return pts
}

// findPianoCamera sets the camera elevation degrees above the keys, with a
// lens of fovy degrees, and moves it in until the piano just fits.
func findPianoCamera(aspect float32, elevation float64, fovy float32) rl.Camera3D {
	n := octaves(aspect)
	const H = 1000
	W := int32(H * aspect)
	el := elevation * math.Pi / 180
	back := rl.NewVector3(0, float32(math.Sin(el)), float32(math.Cos(el))) // from the target to the eye
	up := rl.NewVector3(0, float32(math.Cos(el)), -float32(math.Sin(el)))  // up on the screen, in the world
	target := rl.NewVector3(caseWide(n)/2, keyH/2, -keyLen/2-0.2)
	at := func(t rl.Vector3, d float32) rl.Camera3D {
		return rl.Camera3D{Position: rl.Vector3Add(t, rl.Vector3Scale(back, d)), Target: t, Up: rl.NewVector3(0, 1, 0), Fovy: fovy, Projection: rl.CameraPerspective}
	}
	// where the piano lands: its box on the surface
	box := func(cam rl.Camera3D) (x0, y0, x1, y1 float32) {
		x0, y0, x1, y1 = math.MaxFloat32, math.MaxFloat32, -math.MaxFloat32, -math.MaxFloat32
		for _, v := range caseCorners(n) {
			p := rl.GetWorldToScreenEx(v, cam, W, H)
			x0, y0, x1, y1 = min(x0, p.X), min(y0, p.Y), max(x1, p.X), max(y1, p.Y)
		}
		return
	}
	fits := func(cam rl.Camera3D) bool {
		x0, y0, x1, y1 := box(cam)
		return x0 >= 1 && y0 >= 1 && x1 <= float32(W)-1 && y1 <= H-1
	}
	d := float32(1)
	for range 4 {
		// as near as it fits
		lo, hi := float32(1), float32(2000)
		for range 40 {
			mid := (lo + hi) / 2
			if fits(at(target, mid)) {
				hi = mid
			} else {
				lo = mid
			}
		}
		d = hi
		// then the piano is centred on the surface, up and down
		_, y0, _, y1 := box(at(target, d))
		perPixel := 2 * d * float32(math.Tan(float64(fovy)/2*math.Pi/180)) / H
		target = rl.Vector3Add(target, rl.Vector3Scale(up, (H/2-(y0+y1)/2)*perPixel))
	}
	return at(target, d*1.01)
}

// bevelBox draws a block whose top edges are bevelled: its sides rise from
// the footprint x0..x1, z0..z1 (z1 near) to just under the top, narrowing
// by taper; then a bevel on each side (left, right, near, far; zero for a
// sharp edge) leads in to the top face. A key that is down by depth tips
// about its far end (hinge: z0..z1 of the whole key); the near end sinks most.
func bevelBox(x0, x1, y0, y1, z0, z1 float32, bevel [4]float32, taper float32, hinge [2]float32, depth float32, top rl.Color) {
	tris := make([]rl.Vector3, 0, 60)
	cols := make([]rl.Color, 0, 20)
	bevelQuads(x0, x1, y0, y1, z0, z1, bevel, taper, hinge, depth, func(a, b, c, d rl.Vector3, n rl.Vector3) {
		col := lit(top, n) // each face is lit by how it turns to the light
		tris = append(tris, a, b, c, a, c, d)
		cols = append(cols, col, col)
	})
	drawTriangles3D(tris, cols)
}

// bevelQuads gives the faces of a bevelBox, each four corners and its
// outward normal.
func bevelQuads(x0, x1, y0, y1, z0, z1 float32, bevel [4]float32, taper float32, hinge [2]float32, depth float32, quad func(a, b, c, d, n rl.Vector3)) {
	drop := func(z float32) float32 { return -depth * pressTilt * (z - hinge[0]) / (hinge[1] - hinge[0]) }
	v := func(x, y, z float32) rl.Vector3 { return rl.NewVector3(x, y+drop(z), z) }
	h := max(bevel[0], bevel[1], bevel[2], bevel[3])
	// three rings of corners, far left, far right, near right, near left
	ring := func(y, l, r, n, f float32) [4]rl.Vector3 {
		return [4]rl.Vector3{v(x0+l, y, z0+f), v(x1-r, y, z0+f), v(x1-r, y, z1-n), v(x0+l, y, z1-n)}
	}
	b := ring(y0, 0, 0, 0, 0)
	m := ring(y1-h, taper, taper, 0, 0)
	t := ring(y1, taper+bevel[0], taper+bevel[1], bevel[2], bevel[3])
	centre := rl.NewVector3((b[0].X+t[2].X)/2, (b[0].Y+t[2].Y)/2, (b[0].Z+t[2].Z)/2)
	q := func(a, b, c, d rl.Vector3) { quad(a, b, c, d, faceNormal(a, b, d, centre)) }
	q(b[0], b[1], b[2], b[3]) // bottom
	q(b[1], b[0], m[0], m[1]) // far side
	q(b[3], b[2], m[2], m[3]) // near side, the key's front
	q(b[0], b[3], m[3], m[0]) // left
	q(b[2], b[1], m[1], m[2]) // right
	q(m[1], m[0], t[0], t[1]) // bevels: far,
	q(m[3], m[2], t[2], t[3]) // near,
	q(m[0], m[3], t[3], t[0])
	q(m[2], m[1], t[1], t[2])
	q(t[3], t[2], t[1], t[0]) // top
}

// keyBoxes gives the blocks a key is made of, as bevelBox takes them, and
// whether each is the shaded front under a white key's cap. A white key
// has a cap, a little thicker than the rest and bevelled at the front, that
// sticks out over its front face as on a real piano; behind the black keys
// it is narrower. A black key narrows to a bevelled top.
func keyBoxes(k pianoKey3D, box func(x0, x1, y0, y1, z0, z1 float32, bevel [4]float32, taper float32, under bool)) {
	if k.black {
		box(k.x0, k.x1, k.y0, k.y1, k.z0, k.z1, [4]float32{0.05, 0.05, 0.08, 0}, 0.05, false)
		return
	}
	const capH, lip, edge = 0.14, 0.05, 0.035
	split := k.z0 + blackLen // where the black keys end
	box(k.bx0, k.bx1, k.y0, k.y1, k.z0, split, [4]float32{edge, edge, 0, 0}, 0, false)
	box(k.x0, k.x1, k.y1-capH, k.y1, split, k.z1, [4]float32{edge, edge, edge, 0}, 0, false)
	box(k.x0+0.01, k.x1-0.01, k.y0, k.y1-capH, split, k.z1-lip, [4]float32{}, 0, true)
}

// underShade is how much darker the front under a white key's cap is.
const underShade = 0.97

// drawKey draws a key, down by depth, its top in the colour top.
func drawKey(k pianoKey3D, depth float32, top rl.Color) {
	keyBoxes(k, func(x0, x1, y0, y1, z0, z1 float32, bevel [4]float32, taper float32, under bool) {
		c := top
		if under {
			c = shade(top, underShade)
		}
		bevelBox(x0, x1, y0, y1, z0, z1, bevel, taper, [2]float32{k.z0, k.z1}, depth, c)
	})
}

// caseBoxes gives the blocks of the piano's case for n octaves: the key
// bed, deep and reaching out in front of the keys as a key slip, so a key
// that goes down sinks into the housing and is never seen below it; and
// the rail behind the keys.
func caseBoxes(n int, box func(x0, x1, y0, y1, z0, z1 float32)) {
	wide := caseWide(n)
	box(-0.2, wide+0.2, -pressTilt-0.3, 0, -keyLen-0.5, 0.2)
	box(-0.2, wide+0.2, 0, 0.75, -keyLen-0.5, -keyLen-0.08)
}

// block draws a part of the piano that does not move.
func block(x0, x1, y0, y1, z0, z1 float32, col rl.Color) {
	bevelBox(x0, x1, y0, y1, z0, z1, [4]float32{}, 0, [2]float32{z0, z1}, 0, col)
}

// keyColor is the colour of a key's top: white or black, or gold (the hidden
// tone) and red (a wrong key) when the bonus round is over.
func (g *Game) keyColor(k pianoKey3D) rl.Color {
	if g.bonusShown() {
		switch {
		case g.pianoRight(k.pitch):
			return colStar // the bonus is gold: its key too
		case k.pitch == g.bonus.key-1:
			return colWrong
		}
	}
	if g.lit(k.pitch, rl.GetTime()) {
		// tonetrinn: right is green and wrong is red on the keys too, as
		// on the buttons and the staff; the rest of the way home is gold
		if g.kind == kindDegree && g.answered && len(g.q.tones) > 1 {
			if k.pitch == g.keyOf(g.q.tones[1].midi) {
				return colRight
			}
			if g.chosen >= 0 && g.chosen != g.q.choice && k.pitch == g.keyOf(g.degreeTones(g.chosen, g.q.root)[1].midi) {
				return colWrong
			}
		}
		pk := &g.piano
		sh := pk.shade[k.pitch]
		if rl.GetTime() < pk.shadeAt[k.pitch] {
			sh = pk.shadeBefore[k.pitch] // the stroke before, till the key is struck again
		}
		switch sh {
		case 1:
			return colStarLight // a tone above the keys: light, as high tones are
		case -1:
			return colStarDeep // below: dark
		}
		return colStar // played in the comparison: gold, as the bonus
	}
	if k.black {
		return rl.NewColor(34, 33, 36, 255) // a key's black: not quite the ink, so its facets can catch the light
	}
	return colKeyWhite
}

// keyColoured reports whether key k is drawn in a colour of its own, not
// its plain white or black: such a key bears its name.
func (g *Game) keyColoured(k pianoKey3D) bool {
	c := g.keyColor(k)
	return c != colKeyWhite && c != rl.NewColor(34, 33, 36, 255)
}

// renderPiano draws the model onto its surface, sized to the piano's place
// on the screen in real pixels. It runs before the frame is drawn.
func (g *Game) renderPiano() {
	followTheme() // before the frame: the case's wood follows the theme
	r := g.pianoRect()
	scale, _ := viewScale()
	scale *= DrawScale() // sharp on a Retina screen: as many pixels as are shown
	w, h := int32(r.Width*scale), int32(r.Height*scale)
	if w <= 0 || h <= 0 {
		return
	}
	p := &g.piano
	// each key moves towards down while held or just struck, else up
	now := rl.GetTime()
	step := min(1, rl.GetFrameTime()*28)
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
	sig := fingerprint(14695981039346656037)
	sig.nums(int64(w), int64(h), int64(p.held), int64(math.Float32bits(in)))
	sig.text(name)
	sig.text(g.bonus.typed)
	sig.col(woodColor)
	if keyNames {
		sig.nums(1)
	}
	for i, d := range p.depth {
		if d > 0 { // to a ten-thousandth, as the string had it
			sig.nums(int64(i), int64(math.Round(float64(d)*1e4)))
		}
	}
	for _, k := range octaveKeys[octaves(float32(w)/float32(h))] {
		if c := g.keyColor(k); c != (rl.Color{}) {
			sig.nums(int64(k.pitch))
			sig.col(c)
		}
	}
	top, rows := pianoRows(r, scale, h)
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
	part("piano-namn")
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
		for _, k := range octaveKeys[octaves(float32(w)/float32(h))] {
			if g.keyColoured(k) {
				litNames = true
				break
			}
		}
	}
	if keyNames || litNames {
		for pc := range label {
			if isBlack(pc) {
				name := strings.ToUpper(tr(pitchName(pc)))
				for _, r := range name {
					stack[pc] = append(stack[pc], g.labelTexture(string(r), -1))
				}
				continue
			}
			label[pc] = g.labelTexture(pitchName(pc), -1)
			if n := g.typedOf(pitchName(pc)); n > 0 {
				typed[pc] = g.labelTexture(pitchName(pc), n)
			}
		}
	}
	part("piano-kasse")
	cam := pianoCamera(float32(w) / float32(h))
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
	n := octaves(float32(w) / float32(h))
	var cols [24]rl.Color
	for _, k := range octaveKeys[n] {
		cols[k.pitch] = g.keyColor(k)
	}
	PianoEye = cam.Position
	pianoMode = 0
	if PianoLook == 1 {
		// the case alone, kept as a picture: its wood is worked out
		// when the surface, the eye or the wood changes, never for a
		// key that moves
		want := fingerprint(14695981039346656037)
		want.nums(int64(w), int64(h), int64(p.top), int64(p.rows),
			int64(n))
		eye := [...]float32{cam.Position.X, cam.Position.Y,
			cam.Position.Z, cam.Target.X, cam.Target.Y,
			cam.Target.Z, cam.Fovy}
		for _, v := range eye {
			want.nums(int64(math.Float32bits(v)))
		}
		want.col(woodColor)
		if p.caseFor != want {
			if p.caseTex.ID != 0 {
				rl.UnloadRenderTexture(p.caseTex)
			}
			p.caseTex = rl.LoadRenderTexture(w, p.rows)
			rl.SetTextureFilter(p.caseTex.Texture, rl.FilterPoint)
			p.caseFor = want
			pianoMode = 1
			open(p.caseTex)
			drawPianoMesh(n, &p.depth, &cols, woodColor)
			shut()
		}
		pianoMode, pianoBake = 2, p.caseTex.Texture
		pianoSize = [2]float32{float32(w), float32(p.rows)}
	}
	part("piano-tangentar")
	open(p.target)
	if !drawPianoMesh(n, &p.depth, &cols, woodColor) {
		caseBoxes(n, func(x0, x1, y0, y1, z0, z1 float32) { block(x0, x1, y0, y1, z0, z1, woodColor) })
		for _, k := range octaveKeys[n] {
			drawKey(k, p.depth[k.pitch], cols[k.pitch])
		}
	}
	part("piano-preg")
	if nameTex.ID != 0 || keyNames || litNames {
		// the name of the hidden tone, pressed into its key once he says it;
		// with a keyboard, in the bonus, every key's name, which is typed
		rl.DrawRenderBatchActive()
		rl.DisableDepthTest()
		for _, k := range octaveKeys[n] {
			named := nameTex.ID != 0 && g.pianoRight(k.pitch)
			// with a keyboard every key bears its name, to be typed; on the
			// phone only a key in colour, as the ghost plays it: a key the
			// finger taps, white as it is, bears none
			if !named && !(litNames && g.keyColoured(k)) && !(keyNames && !touch) {
				continue
			}
			switch {
			case named:
				// the answer's own name, on every device: it stays when
				// the letters to type have gone
				if k.black {
					pressStack(k, nameStack, 0, g.keyColor(k), g.piano.depth[k.pitch])
				} else {
					pressName(k, nameTex, g.keyColor(k), in, g.piano.depth[k.pitch])
				}
			case len(stack[k.pitch%12]) > 0:
				pressStack(k, stack[k.pitch%12], g.typedOf(pitchName(k.pitch%12)), g.keyColor(k), g.piano.depth[k.pitch])
			case label[k.pitch%12].ID != 0:
				pressLabel(k, label[k.pitch%12], typed[k.pitch%12], g.keyColor(k), g.piano.depth[k.pitch])
			}
		}
		rl.DrawRenderBatchActive()
		rl.EnableDepthTest()
	}
	part("piano-lukk")
	shut()
}

// strike starts the press animation of a key.
func (g *Game) strike(pitch int) { g.piano.struckAt[pitch] = rl.GetTime() }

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
	ray := rl.GetScreenToWorldRayEx(rl.NewVector2(u, v), pianoCamera(float32(p.w)/float32(p.h)), p.w, p.h)
	best, bestDist := -1, float32(math.MaxFloat32)
	for _, k := range octaveKeys[octaves(float32(p.w)/float32(p.h))] {
		hit := rl.GetRayCollisionBox(ray, rl.NewBoundingBox(rl.NewVector3(k.x0, k.y0, k.z0), rl.NewVector3(k.x1, k.y1, k.z1)))
		if hit.Hit && hit.Distance < bestDist {
			best, bestDist = k.pitch, hit.Distance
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

// GEHOER_HEILT_KLAVER=1: the whole view on the surface, to compare
var wholePiano = os.Getenv("GEHOER_HEILT_KLAVER") != ""

// pianoRows is the part of the view r the piano itself is drawn in: its
// first row of pixels, and how many, of the view's h. Where the width
// holds the piano the view is far taller than it, ten thousand pixels on
// a phone: more than a texture may be in Chrome, which then drew black
// over the whole screen (Sak 128). All of the view but the piano is empty.
func pianoRows(r rl.Rectangle, scale float32, h int32) (top, rows int32) {
	d := pianoDrawn(r)
	if d.Height <= 0 || wholePiano {
		return 0, h
	}
	// with room round it: pianoDrawn finds the corners in a small picture
	pad := max(8, 0.06*d.Height*scale)
	top = max(0, int32((d.Y-r.Y)*scale-pad))
	rows = min(h, int32((d.Y+d.Height-r.Y)*scale+pad)+1) - top
	if rows <= 0 {
		return 0, h
	}
	return top, rows
}

// keyName is the name of the hidden tone to press into its key, and how far
// it has come in (0 to 1); "" when there is none. It comes on the key the
// very frame the key turns green: the same test as keyColor.
func (g *Game) keyName() (string, float32) {
	b := &g.bonus
	if !g.bonusShown() || len(b.names) == 0 || sayToneName && b.namedAt == 0 {
		return "", 0
	}
	name := []rune(tr(b.names[0]))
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
	m := rl.MeasureTextEx(g.buttonFont, name, size, 0)
	t := rl.LoadRenderTexture(int32(m.X)+16, int32(m.Y)+8)
	rl.SetTextureFilter(t.Texture, rl.FilterBilinear)
	rl.BeginTextureMode(t)
	rl.ClearBackground(rl.NewColor(255, 255, 255, 0)) // white, so the soft edges stay white
	rl.DrawTextEx(g.buttonFont, name, rl.NewVector2(8, 4), size, 0, rl.White)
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
	letters := []rune(tr(name))
	letters[0] = unicode.ToUpper(letters[0])
	key := fmt.Sprint(string(letters), "/", upTo)
	if t, ok := p.upright[key]; ok {
		return t
	}
	if p.upright == nil {
		p.upright = map[string]rl.RenderTexture2D{}
	}
	const size = 128 // the font's own size: sharp
	m := rl.MeasureTextEx(g.buttonFont, string(letters), size, 0)
	t := rl.LoadRenderTexture(int32(m.X)+16, int32(m.Y)+8)
	rl.SetTextureFilter(t.Texture, rl.FilterBilinear)
	rl.BeginTextureMode(t)
	rl.ClearBackground(rl.NewColor(255, 255, 255, 0)) // white, so the soft edges stay white
	shown := letters
	if upTo >= 0 && upTo < len(letters) {
		shown = letters[:upTo]
	}
	rl.DrawTextEx(g.buttonFont, string(shown), rl.NewVector2(8, 4), size, 0, rl.White)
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
	if g.kind == kindDegree {
		// a degree is not typed: a key bears its name only in colour
		return false
	}
	return g.answered && g.bonus.state == bonusPending
}

// typedOf is how many letters of the name have been typed, if what is
// typed so far is how the name begins; else 0.
func (g *Game) typedOf(name string) int {
	t := []rune(strings.ToLower(g.bonus.typed))
	n := []rune(strings.ToLower(tr(name)))
	if g.bonus.state != bonusPending || len(t) == 0 || len(t) > len(n) || string(n[:len(t)]) != string(t) {
		return 0
	}
	return len(t)
}

// isBlack reports whether the pitch class pc is a black key.
func isBlack(pc int) bool { return pc == 1 || pc == 3 || pc == 6 || pc == 8 || pc == 10 }

// nameAt is where a name lies on key k: its middle, front to back, and how
// wide and long it is, near the key's front where a finger rests, as wide
// as the key allows.
func nameAt(k pianoKey3D, tex rl.RenderTexture2D) (cz, w, h float32) {
	cz, room := k.z1-0.95, (k.x1-k.x0)*0.85
	if k.black {
		cz = k.z1 - 0.6
	}
	h = 0.95 // the letters' line, front to back, in key widths
	w = h * float32(tex.Texture.Width) / float32(tex.Texture.Height)
	if w > room {
		w, h = room, room*float32(tex.Texture.Height)/float32(tex.Texture.Width)
	}
	return
}

// pressName presses the name into the top of key k, near its front where a
// finger rests: the letters a shade darker than the key, with a dark lip
// along their far edges and a light one along their near edges, as cut in.
func pressName(k pianoKey3D, tex rl.RenderTexture2D, top rl.Color, in, depth float32) {
	cz, w, h := nameAt(k, tex)
	h *= 0.7 + 0.3*in // it settles in as it comes
	w *= 0.7 + 0.3*in
	pressAt(k, tex, cz, w, h, shade(top, 1.22), shade(top, 0.55), shade(top, 0.8), in, depth)
}

// pressLabel presses a key's name into its top just as pressName does the
// answer's, in the same place and the same perspective, as cut in: a shade
// off the key's colour (darker on a light key, lighter on a dark one); the
// letters typed, in filled, over them in the key's strongest contrast.
func pressLabel(k pianoKey3D, tex, filled rl.RenderTexture2D, top rl.Color, depth float32) {
	cz, w, h := nameAt(k, tex)
	light, dark, ink, full := shade(top, 1.22), shade(top, 0.55), shade(top, 0.8), rl.NewColor(30, 30, 30, 255)
	if lum := 0.2126*float32(top.R) + 0.7152*float32(top.G) + 0.0722*float32(top.B); lum < 140 {
		light, dark, ink, full = mix(top, rl.White, 0.14), shade(top, 0.4), mix(top, rl.White, 0.42), rl.NewColor(245, 243, 238, 255)
	}
	pressAt(k, tex, cz, w, h, light, dark, ink, 1, depth)
	if filled.ID != 0 {
		pressAt(k, filled, cz, w, h, light, dark, full, 1, depth)
	}
}

// pressStack presses a black key's name into its top in capitals, one
// letter under the other along the key, each laid flat in the same
// perspective as a white key's letter, the last at the key's near end
// (bottom-justified); the first typed of them filled.
func pressStack(k pianoKey3D, letters []rl.RenderTexture2D, typed int, top rl.Color, depth float32) {
	if len(letters) == 0 {
		return
	}
	room := (k.x1 - k.x0) * 0.85
	light, dark, ink, full := mix(top, rl.White, 0.14), shade(top, 0.4), mix(top, rl.White, 0.42), rl.NewColor(245, 243, 238, 255)
	if lum := 0.2126*float32(top.R) + 0.7152*float32(top.G) + 0.0722*float32(top.B); lum >= 140 {
		light, dark, ink, full = shade(top, 1.22), shade(top, 0.55), shade(top, 0.8), rl.NewColor(30, 30, 30, 255)
	}
	// one height for every letter: the widest one's fitted to the key
	aspect := float32(0)
	for _, t := range letters {
		aspect = max(aspect, float32(t.Texture.Width)/float32(t.Texture.Height))
	}
	h := room / aspect
	line := h * 0.82 // capitals close up
	z := k.z1 - 0.15 - h/2
	for j := len(letters) - 1; j >= 0; j-- {
		t := letters[j]
		w := h * float32(t.Texture.Width) / float32(t.Texture.Height)
		c := ink
		if j < typed {
			c = full
		}
		pressAt(k, t, z, w, h, light, dark, c, 1, depth)
		z -= line
	}
}

// pressAt lays tex on the top of key k, w across and h front to back,
// centred at cz: a light lip along its near edges, a dark one along its
// far edges, and the letters themselves in ink.
func pressAt(k pianoKey3D, tex rl.RenderTexture2D, cz, w, h float32, light, dark, ink rl.Color, in, depth float32) {
	// a key that is down tips about its far end, as in bevelBox: the
	// letters lie on its top and go down with it
	drop := func(z float32) float32 { return -depth * pressTilt * (z - k.z0) / (k.z1 - k.z0) }
	y := float32(keyH)
	if k.black {
		y = blackTop
	}
	y += 0.002
	cx := (k.x0 + k.x1) / 2
	quad := func(dz float32, c rl.Color) {
		rl.Color4ub(c.R, c.G, c.B, uint8(float32(c.A)*in))
		x0, x1, z0, z1 := cx-w/2, cx+w/2, cz-h/2+dz, cz+h/2+dz
		// a render texture is upside down: its top row is at v = 1
		rl.TexCoord2f(0, 1)
		rl.Vertex3f(x0, y+drop(z0), z0)
		rl.TexCoord2f(0, 0)
		rl.Vertex3f(x0, y+drop(z1), z1)
		rl.TexCoord2f(1, 0)
		rl.Vertex3f(x1, y+drop(z1), z1)
		rl.TexCoord2f(1, 1)
		rl.Vertex3f(x1, y+drop(z0), z0)
	}
	lip := h * 0.035
	rl.SetTexture(tex.Texture.ID)
	rl.Begin(rl.Quads)
	quad(lip, light) // light along the near edges, as on a pressed-in letter
	quad(-lip, dark) // dark along the far edges
	quad(0, ink)
	rl.End()
	rl.SetTexture(0)
}

// pianoRect is where the 3D piano is drawn. On the Mac it stands under the
// staff, like the keys under the music on a piano's desk, and wide; it is
// there to be seen more than played.
func (g *Game) pianoRect() rl.Rectangle {
	if touch {
		return g.phone().pianoView
	}
	// wide, centred on the window, and between the staff above and the
	// answers below with the same room on both sides: more than the answers
	// stand apart, so the wood does not read as one more row of them
	w := min(1000, (ScreenWidth-2*margin)*dial("mac.piano.breidd", 0.85, 0.3, 1))
	st := g.macStaff()
	above := st.Y + st.Height
	if g.bandCanvas.Height > 0 {
		above = max(above, g.bandCanvas.Y+g.bandCanvas.Height) // the band over the hidden notes reaches lower
	}
	room := dial("mac.piano.luft", 24, 6, 60)
	r := pianoBetween((ScreenWidth-w)/2, w, above+room, g.macAnswersTop()-room)
	return nudged("piano", r)
}

// pianoBetween is the view in which the drawn piano, rail to wood, fills
// top to bottom. Worked out once for each place: it asks the camera many
// times, and the piano's place is asked for many times a frame.
func pianoBetween(x, w, top, bottom float32) rl.Rectangle {
	key := [4]float32{x, w, top, bottom}
	if r, ok := pianoPlaces[key]; ok {
		return r
	}
	r := pianoViewTo(x, w, top, bottom)
	for i := 0; i < 6; i++ {
		d := pianoDrawn(r)
		if d.Height <= 0 {
			break
		}
		r.Height *= (bottom - top) / d.Height
		r.Y += top - pianoDrawn(r).Y
	}
	if len(pianoPlaces) > 64 {
		pianoPlaces = map[[4]float32]rl.Rectangle{}
	}
	pianoPlaces[key] = r
	return r
}

var pianoPlaces = map[[4]float32]rl.Rectangle{}

// RenderPiano draws the 3D piano for the next frame (for the layout preview).
func (g *Game) RenderPiano() {
	if g.screen == screenExercise {
		g.renderPiano()
	}
}

// pitchNames is the usual name of each pitch class; pitchName picks the
// one of the language shown.
var pitchNames = [12]string{"c", "ciss", "d", "ess", "e", "f", "fiss",
	"g", "ass", "a", "b", "h"}
var englishPitchNames = [12]string{"c", "c#", "d", "eb", "e", "f", "f#",
	"g", "ab", "a", "bb", "b"}

func pitchName(pc int) string {
	if english {
		return englishPitchNames[pc]
	}
	return pitchNames[pc]
}

// pianoBackY is where the top of the rail behind the keys is drawn on the
// canvas, when the piano is drawn into r.
func pianoBackY(r rl.Rectangle) float32 {
	scale, _ := viewScale()
	w, h := int32(r.Width*scale), int32(r.Height*scale)
	if w <= 0 || h <= 0 {
		return r.Y
	}
	cam := pianoCamera(float32(w) / float32(h))
	n := octaves(float32(w) / float32(h))
	p := rl.GetWorldToScreenEx(rl.NewVector3(caseWide(n)/2, 0.75, -keyLen-0.5), cam, w, h)
	return r.Y + p.Y/scale
}

// pianoFrontY is where the bottom of the case's front is drawn on
// the canvas, when the piano is drawn into r.
func pianoFrontY(r rl.Rectangle) float32 {
	scale, _ := viewScale()
	w, h := int32(r.Width*scale), int32(r.Height*scale)
	if w <= 0 || h <= 0 {
		return r.Y + r.Height
	}
	cam := pianoCamera(float32(w) / float32(h))
	p := rl.GetWorldToScreenEx(rl.NewVector3(-0.2, -pressTilt-0.3, 0.2), cam, w, h) // the case's near bottom corner: its lowest point
	return r.Y + p.Y/scale
}

// pianoViewTo grows the view under top so the drawn front edge of the
// piano lands on bottom, not the edge of the picture.
func pianoViewTo(x, w, top, bottom float32) rl.Rectangle {
	// the phone's layout asks for it many times a frame, and each answer
	// asks the camera over and over: worked out once for each place
	scale, _ := viewScale()
	key := [5]float32{x, w, top, bottom, scale}
	if r, ok := pianoViews[key]; ok {
		return r
	}
	if len(pianoViews) > 64 {
		pianoViews = map[[5]float32]rl.Rectangle{}
	}
	r := pianoViewFit(x, w, top, bottom)
	pianoViews[key] = r
	return r
}

var pianoViews = map[[5]float32]rl.Rectangle{}

func pianoViewFit(x, w, top, bottom float32) rl.Rectangle {
	// the height of the view whose drawn front lands on bottom: the camera
	// changes with the view's shape, so it is searched for
	lo, hi := float32(1), 4*(bottom-top)
	for range 30 {
		mid := (lo + hi) / 2
		if pianoFrontY(rl.NewRectangle(x, top, w, mid)) > bottom {
			hi = mid
		} else {
			lo = mid
		}
	}
	return rl.NewRectangle(x, top, w, lo)
}

// The light on the keys: from the top left, a little from the front, as
// on the sugar and the buttons; the eye looks from the front and above.
var (
	keyLight = rl.Vector3Normalize(rl.NewVector3(-0.35, 0.85, 0.4))
	keyHalf  = rl.Vector3Normalize(rl.Vector3Add(keyLight, rl.Vector3Normalize(rl.NewVector3(0, 0.6, 0.8))))
)

// faceNormal is the outward normal of the face a, b, d of a box round centre.
func faceNormal(a, b, d, centre rl.Vector3) rl.Vector3 {
	n := rl.Vector3Normalize(rl.Vector3CrossProduct(rl.Vector3Subtract(b, a), rl.Vector3Subtract(d, a)))
	mid := rl.Vector3Scale(rl.Vector3Add(b, d), 0.5)
	if rl.Vector3DotProduct(n, rl.Vector3Subtract(mid, centre)) < 0 {
		n = rl.Vector3Negate(n)
	}
	return n
}

// lit shades a face's colour by how it turns to the light. A dark colour
// (a black key) also gets a shine where a face looks towards the light and
// the eye, so its facets show; a light one hardly needs it.
func lit(c rl.Color, n rl.Vector3) rl.Color {
	d := max(0, rl.Vector3DotProduct(n, keyLight))
	f := 0.68 + 0.4*d
	lum := (float32(c.R) + float32(c.G) + float32(c.B)) / (3 * 255)
	spec := float32(math.Pow(float64(max(0, rl.Vector3DotProduct(n, keyHalf))), 6)) * 95 * (1 - lum)
	ch := func(v uint8) uint8 { return uint8(min(255, float32(v)*f+spec)) }
	return rl.NewColor(ch(c.R), ch(c.G), ch(c.B), c.A)
}

// pianoDrawn is where the piano drawn into r actually lands on the canvas:
// the corners of its case and keys, seen through its camera. The view r
// has room round the model, more on one side than another; a frame round
// the piano goes round this. The layout asks for it many times a frame,
// and each answer asks the camera a dozen times: worked out once for each r.
func pianoDrawn(r rl.Rectangle) rl.Rectangle {
	if d, ok := pianoDrawns[r]; ok {
		return d
	}
	if len(pianoDrawns) > 64 {
		pianoDrawns = map[rl.Rectangle]rl.Rectangle{}
	}
	d := pianoDrawnFit(r)
	pianoDrawns[r] = d
	return d
}

var pianoDrawns = map[rl.Rectangle]rl.Rectangle{}

func pianoDrawnFit(r rl.Rectangle) rl.Rectangle {
	if r.Width <= 0 || r.Height <= 0 {
		return r
	}
	const H = 1000
	W := int32(H * r.Width / r.Height)
	cam := pianoCamera(float32(W) / H)
	x0, y0, x1, y1 := float32(math.Inf(1)), float32(math.Inf(1)), float32(math.Inf(-1)), float32(math.Inf(-1))
	for _, v := range caseCorners(octaves(float32(W) / H)) {
		p := rl.GetWorldToScreenEx(v, cam, W, H)
		x0, y0, x1, y1 = min(x0, p.X), min(y0, p.Y), max(x1, p.X), max(y1, p.Y)
	}
	// what falls outside the view is cut off, and so not drawn
	x0, y0, x1, y1 = max(x0, 0), max(y0, 0), min(x1, float32(W)), min(y1, H)
	k := r.Height / H
	return rl.NewRectangle(r.X+x0*k, r.Y+y0*k, (x1-x0)*k, (y1-y0)*k)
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
	now := rl.GetTime()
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
