package game

import (
	"math"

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
	keyLen    = 5.0   // white key, front to back
	keyH      = 0.7   // white key, height of its top
	blackLen  = 3.1   // black key, from the back
	blackTop  = 1.05  // black key, height of its top
	keyGap    = 0.012 // half the gap between white keys: they almost touch
	pressTilt = 0.32  // how far the front of a pressed key goes down
)

// pianoLow is the lowest key of the piano: middle c.
const pianoLow = 60

// pianoRange is the lowest and highest tone on the piano as it is shown now:
// one octave from middle c upright, two lying down.
func (g *Game) pianoRange() (lo, hi int) {
	r := g.phone().pianoView
	n := 1
	if r.Height > 0 {
		n = octaves(r.Width / r.Height)
	}
	return pianoLow, pianoLow + 12*n - 1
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

// keysFor builds the keys of one or two octaves, white keys first.
func keysFor(octaves int) []pianoKey3D {
	var keys []pianoKey3D
	for o := 0; o < octaves; o++ {
		x := float32(7 * o)
		for i, p := range []int{0, 2, 4, 5, 7, 9, 11} {
			k := pianoKey3D{pitch: 12*o + p, x0: x + float32(i) + keyGap, x1: x + float32(i+1) - keyGap, y0: 0, y1: keyH, z0: -keyLen, z1: 0}
			k.bx0, k.bx1 = k.x0, k.x1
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
	target   rl.RenderTexture2D
	w, h     int32
	depth    [24]float32 // 0 up, 1 all the way down
	struckAt [24]float64 // when the key was last struck
}

// camera looks down on the keys from in front, far enough back that the
// whole octave fits a surface of the given shape.
func pianoCamera(aspect float32) rl.Camera3D {
	// Nearly parallel lines: the keys' long edges run almost straight up
	// the screen, closing in just a little towards the back. The keys fill
	// the width; the tilt is as steep as the height allows.
	n := octaves(aspect)
	width := 7*float64(n) + 0.6     // with room for the nearer, larger front
	view := width / float64(aspect) // height of the view, in world units
	// the drawn height of the keys from front edge to back rail at tilt e
	tall := func(e float64) float64 { return (keyLen+0.6)*math.Sin(e) + (keyH+0.6)*math.Cos(e) }
	el := 8.0 * math.Pi / 180
	for e := 70.0; e >= 8; e-- {
		if tall(e*math.Pi/180) <= view*0.99 {
			el = e * math.Pi / 180
			break
		}
	}
	view = math.Max(view, tall(el)/0.99)
	target := rl.NewVector3(3.5*float32(n), keyH/2, -keyLen/2-0.2)
	// a long lens from far off: the keys narrow only a little towards the back
	const fovy = 2.0
	d := view / 2 / math.Tan(fovy/2*math.Pi/180)
	pos := rl.NewVector3(target.X, target.Y+float32(d*math.Sin(el)), target.Z+float32(d*math.Cos(el)))
	return rl.Camera3D{Position: pos, Target: target, Up: rl.NewVector3(0, 1, 0), Fovy: fovy, Projection: rl.CameraPerspective}
}

// bevelBox draws a block whose top edges are bevelled: its sides rise from
// the footprint x0..x1, z0..z1 (z1 near) to just under the top, narrowing
// by taper; then a bevel on each side (left, right, near, far; zero for a
// sharp edge) leads in to the top face. A key that is down by depth tips
// about its far end (hinge: z0..z1 of the whole key); the near end sinks most.
func bevelBox(x0, x1, y0, y1, z0, z1 float32, bevel [4]float32, taper float32, hinge [2]float32, depth float32, top rl.Color) {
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
	quad := func(a, b, c, d rl.Vector3, col rl.Color) {
		rl.DrawTriangle3D(a, b, c, col)
		rl.DrawTriangle3D(a, c, d, col)
	}
	front, side, edge, edgeSide := shade(top, 0.72), shade(top, 0.84), shade(top, 0.9), shade(top, 0.95)
	if top == colInk {
		// light catches the edges of a black key
		front, side, edge, edgeSide = shade(top, 1.9), shade(top, 1.4), shade(top, 2.4), shade(top, 1.8)
	}
	quad(b[0], b[1], b[2], b[3], front) // bottom
	quad(b[1], b[0], m[0], m[1], front) // far side
	quad(b[3], b[2], m[2], m[3], front) // near side, the key's front
	quad(b[0], b[3], m[3], m[0], side)  // left
	quad(b[2], b[1], m[1], m[2], side)  // right
	quad(m[1], m[0], t[0], t[1], edge)  // bevels: far,
	quad(m[3], m[2], t[2], t[3], edge)  // near,
	quad(m[0], m[3], t[3], t[0], edgeSide)
	quad(m[2], m[1], t[1], t[2], edgeSide)
	quad(t[3], t[2], t[1], t[0], top) // top
}

// drawKey draws a key. A white key has a cap, a little thicker than the
// rest and bevelled at the front, that sticks out over its front face as
// on a real piano; behind the black keys it is narrower. A black key
// narrows to a bevelled top.
func drawKey(k pianoKey3D, depth float32, top rl.Color) {
	hinge := [2]float32{k.z0, k.z1}
	if k.black {
		bevelBox(k.x0, k.x1, k.y0, k.y1, k.z0, k.z1, [4]float32{0.05, 0.05, 0.08, 0}, 0.05, hinge, depth, top)
		return
	}
	const capH, lip, edge = 0.14, 0.05, 0.035
	split := k.z0 + blackLen // where the black keys end
	bevelBox(k.bx0, k.bx1, k.y0, k.y1, k.z0, split, [4]float32{edge, edge, 0, 0}, 0, hinge, depth, top)
	bevelBox(k.x0, k.x1, k.y1-capH, k.y1, split, k.z1, [4]float32{edge, edge, edge, 0}, 0, hinge, depth, top)
	bevelBox(k.x0+0.01, k.x1-0.01, k.y0, k.y1-capH, split, k.z1-lip, [4]float32{}, 0, hinge, depth, shade(top, 0.97))
}

// block draws a part of the piano that does not move.
func block(x0, x1, y0, y1, z0, z1 float32, col rl.Color) {
	bevelBox(x0, x1, y0, y1, z0, z1, [4]float32{}, 0, [2]float32{z0, z1}, 0, col)
}

// keyColor is the colour of a key's top: white or black, or green and red
// when the bonus round is over.
func (g *Game) keyColor(k pianoKey3D) rl.Color {
	if g.answered && g.bonus.state != bonusPending && g.bonus.state != bonusNone && len(g.q.tones) > 0 {
		switch {
		case g.pianoRight(k.pitch):
			return colRight
		case k.pitch == g.bonus.key-1:
			return colWrong
		}
	}
	if k.black {
		return colInk
	}
	return rl.NewColor(250, 249, 245, 255)
}

// renderPiano draws the model onto its surface, sized to the piano's place
// on the screen in real pixels. It runs before the frame is drawn.
func (g *Game) renderPiano() {
	r := g.phone().pianoView
	scale, _ := viewScale()
	w, h := int32(r.Width*scale), int32(r.Height*scale)
	if w <= 0 || h <= 0 {
		return
	}
	p := &g.piano
	if p.w != w || p.h != h {
		if p.w > 0 {
			rl.UnloadRenderTexture(p.target)
		}
		p.target = rl.LoadRenderTexture(w, h)
		rl.SetTextureFilter(p.target.Texture, rl.FilterBilinear)
		p.w, p.h = w, h
	}
	// each key moves towards down while held or just struck, else up
	held := -1
	if rl.IsMouseButtonDown(rl.MouseButtonLeft) {
		held = g.keyAt(mousePos())
	}
	now := rl.GetTime()
	step := min(1, rl.GetFrameTime()*28)
	for i := range p.depth {
		want := float32(0)
		if i == held || now-p.struckAt[i] < 0.12 {
			want = 1
		}
		p.depth[i] += (want - p.depth[i]) * step
	}

	rl.BeginTextureMode(p.target)
	rl.ClearBackground(rl.Blank) // see-through: the piano stands on its own
	cam := pianoCamera(float32(w) / float32(h))
	// The phone's depth buffer has 16 bits. Spread over raylib's default
	// clip range (0.01 to 1000) that is far too coarse to tell neighbouring
	// keys apart; with the clip planes close around the piano it is enough.
	d := float64(rl.Vector3Distance(cam.Position, cam.Target))
	rl.SetClipPlanes(math.Max(1, d-10), d+10) // close around the piano, for the coarse depth buffer
	rl.BeginMode3D(cam)
	rl.DisableBackfaceCulling()
	rl.DrawRenderBatchActive()
	rl.EnableDepthTest()
	// the key bed and the rail behind the keys
	n := octaves(float32(w) / float32(h))
	wide := float32(7 * n)
	wood := rl.NewColor(74, 52, 40, 255)                            // the piano's own material: dark wood
	block(-0.2, wide+0.2, -0.2, 0, -keyLen-0.5, 0.06, wood)         // key bed
	block(-0.2, wide+0.2, 0, 0.75, -keyLen-0.5, -keyLen-0.08, wood) // rail behind the keys
	for _, k := range octaveKeys[n] {
		drawKey(k, p.depth[k.pitch], g.keyColor(k))
	}
	rl.DrawRenderBatchActive()
	rl.EnableBackfaceCulling()
	rl.EndMode3D()
	rl.SetClipPlanes(0.01, 1000) // raylib's defaults again
	rl.EndTextureMode()
}

// strike starts the press animation of a key.
func (g *Game) strike(pitch int) { g.piano.struckAt[pitch] = rl.GetTime() }

// keyAt is the key under a point of the canvas, found by casting a ray from
// the camera through it into the model; -1 when there is none.
func (g *Game) keyAt(pt rl.Vector2) int {
	r := g.phone().pianoView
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
	r := g.phone().pianoView
	p := &g.piano
	if p.w == 0 {
		return
	}
	src := rl.NewRectangle(0, 0, float32(p.w), -float32(p.h)) // render textures are upside down
	rl.DrawTexturePro(p.target.Texture, src, r, rl.Vector2{}, 0, rl.White)
}

// RenderPiano draws the 3D piano for the next frame (for the layout preview).
func (g *Game) RenderPiano() {
	if touch && g.screen == screenExercise {
		g.renderPiano()
	}
}

// pitchNames is the usual name of each pitch class.
var pitchNames = [12]string{"c", "ciss", "d", "ess", "e", "f", "fiss", "g", "ass", "a", "b", "h"}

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
	p := rl.GetWorldToScreenEx(rl.NewVector3(3.5*float32(n), 0.75, -keyLen-0.5), cam, w, h)
	return r.Y + p.Y/scale
}

// pianoFrontY is where the bottom of the key bed's front edge is drawn on
// the canvas, when the piano is drawn into r.
func pianoFrontY(r rl.Rectangle) float32 {
	scale, _ := viewScale()
	w, h := int32(r.Width*scale), int32(r.Height*scale)
	if w <= 0 || h <= 0 {
		return r.Y + r.Height
	}
	cam := pianoCamera(float32(w) / float32(h))
	n := octaves(float32(w) / float32(h))
	p := rl.GetWorldToScreenEx(rl.NewVector3(3.5*float32(n), -0.2, 0.06), cam, w, h)
	return r.Y + p.Y/scale
}

// pianoViewTo grows the view under top so the drawn front edge of the
// piano lands on bottom, not the edge of the picture.
func pianoViewTo(x, w, top, bottom float32) rl.Rectangle {
	r := rl.NewRectangle(x, top, w, bottom-top)
	for i := 0; i < 4; i++ {
		f := pianoFrontY(r)
		if f <= top {
			break
		}
		r.Height *= (bottom - top) / (f - top)
	}
	return r
}
