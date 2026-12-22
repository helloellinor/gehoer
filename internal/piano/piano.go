// Package piano is the piano on a phone: a small 3D model, one or two
// octaves of keys as low-poly boxes on a key bed, seen from above and in
// front, as when sitting at a piano. A key pressed tips down about its
// far end, as a real key does on its balance rail, and comes up again
// when let go. What the keys show (which is lit, which named) is the
// game's; here is how they are built, seen and drawn.
//
// World units: a white key is 1 wide and KeyLen long; x runs along the
// keyboard, y up, and z from the far end (negative) towards the player
// (0).
package piano

import (
	"math"
	"os"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	KeyLen   = 5.0                  // white key, front to back
	KeyH     = 0.7                  // white key, height of its top
	BlackLen = KeyLen / look.Golden // black key, from the back: φ, 3.09
	BlackTop = 1.05                 // black key, height of its top
	// half the gap between white keys: they almost touch
	KeyGap = 0.012
	// how far the front of a pressed key goes down
	PressTilt = 0.32
)

// Key is a key of the model: its box when up, and its pitch.
type Key struct {
	Pitch          int // semitones above middle c: 0 = c ... 23 = the h above
	Black          bool
	X0, X1, Y0, Y1 float32
	Z0, Z1         float32 // far end, near end
	// a white key is narrower at the back, where the black keys lie
	// beside it: BX0 and BX1 are its sides there
	BX0, BX1 float32
}

// blackKeys are the centres of the black keys, in white-key widths from
// the left of the octave, and their pitches.
var blackKeys = []struct {
	at    float32
	pitch int
}{{0.92, 1}, {2.08, 3}, {3.88, 6}, {5, 8}, {6.12, 10}}

const BlackHalf = 0.29 // half the width of a black key

// Whites is how many white keys the piano has with n octaves: upright
// one, lying down two, which hold every question as it is.
func Whites(n int) int { return 7*n + TopC(n) }

// CaseWide is how wide the case is: as the white keys.
func CaseWide(n int) float32 { return float32(Whites(n)) }

// TopC is 1 when the piano has the c above its octaves. None has now:
// upright, the extra c was confusing (2026-12-12).
func TopC(n int) int { return 0 }

// KeysFor builds the keys of one or two octaves, white keys first.
func KeysFor(octaves int) []Key {
	var keys []Key
	for o := 0; o < octaves+TopC(octaves); o++ {
		x := float32(7 * o)
		for i, p := range []int{0, 2, 4, 5, 7, 9, 11} {
			if o == octaves && p > 0 {
				break // the c above the octave alone
			}
			k := Key{
				Pitch: 12*o + p,
				X0:    x + float32(i) + KeyGap,
				X1:    x + float32(i+1) - KeyGap,
				Y0:    0, Y1: KeyH,
				Z0: -KeyLen, Z1: 0,
			}
			k.BX0, k.BX1 = k.X0, k.X1
			if o == octaves {
				// the c on top, as a keyboard ends: whole, no black key
				// beside it and no notch for one
				keys = append(keys, k)
				continue
			}
			for _, b := range blackKeys {
				c := x + b.at
				if c > k.X0 && c < k.X1+KeyGap*2 &&
					c < (k.X0+k.X1)/2+0.6 &&
					c > (k.X0+k.X1)/2 {
					k.BX1 = c - BlackHalf - KeyGap // a black key on the right
				}
				if c < k.X1 && c > k.X0-KeyGap*2 && c < (k.X0+k.X1)/2 {
					k.BX0 = c + BlackHalf + KeyGap // a black key on the left
				}
			}
			keys = append(keys, k)
		}
	}
	for o := 0; o < octaves; o++ {
		x := float32(7 * o)
		for _, b := range blackKeys {
			keys = append(keys, Key{
				Pitch: 12*o + b.pitch, Black: true,
				X0: x + b.at - BlackHalf,
				X1: x + b.at + BlackHalf,
				Y0: 0.35, Y1: BlackTop,
				Z0: -KeyLen, Z1: -KeyLen + BlackLen,
			})
		}
	}
	return keys
}

var OctaveKeys = [3][]Key{nil, KeysFor(1), KeysFor(2)}

// Octaves is how many octaves the piano shows: two on a long flat surface
// (the phone lying down), one when upright.
func Octaves(aspect float32) int {
	if aspect > 2.5 {
		return 2
	}
	return 1
}

// camera looks at the keys from in front and a little above, as when
// sitting at a piano: the keys run back into the screen, narrowing towards
// the back. It stands as near as it can with the whole piano, case and all,
// inside a surface of the given shape, so nothing of it is cut off.
func Camera(aspect float32) rl.Camera3D {
	// asked several times a frame, for a shape or two of piano: kept
	key := [3]float32{aspect,
		look.ReadDial("klaver.vinkel", 20, 4, 60),
		look.ReadDial("klaver.linse", 10, 2, 60)}
	if cam, ok := cameras[key]; ok {
		return cam
	}
	if len(cameras) > 16 { // a window being resized
		cameras = map[[3]float32]rl.Camera3D{}
	}
	cameras[key] = findCamera(aspect, float64(key[1]), key[2])
	return cameras[key]
}

var cameras = map[[3]float32]rl.Camera3D{}

// CaseCorners are the corners of the piano's case, the key bed and the
// rail behind the keys, and the tops of the black keys above the rail.
func CaseCorners(n int) []rl.Vector3 {
	wide := CaseWide(n)
	var pts []rl.Vector3
	for _, x := range []float32{-0.2, wide + 0.2} {
		for _, y := range []float32{-PressTilt - 0.3, 0.75} {
			for _, z := range []float32{-KeyLen - 0.5, 0.2} {
				pts = append(pts, rl.NewVector3(x, y, z))
			}
		}
	}
	for _, x := range []float32{0.6, wide - 0.6} {
		for _, z := range []float32{-KeyLen, -KeyLen + BlackLen} {
			pts = append(pts, rl.NewVector3(x, BlackTop, z))
		}
	}
	return pts
}

// trialHeight is the height in pixels of the surface the camera is tried
// out on. Only the surface's shape matters, not its size.
const trialHeight = 1000

// onScreen is the smallest box round the piano of n octaves, case and
// all, as cam shows it on a surface w pixels wide and trialHeight high:
// left, top, right and bottom.
func onScreen(cam rl.Camera3D, n int, w int32) (x0, y0, x1, y1 float32) {
	// from a box turned inside out, which the first corner sets right
	x0, y0 = math.MaxFloat32, math.MaxFloat32
	x1, y1 = -math.MaxFloat32, -math.MaxFloat32
	for _, corner := range CaseCorners(n) {
		p := rl.GetWorldToScreenEx(corner, cam, w, trialHeight)
		x0, y0 = min(x0, p.X), min(y0, p.Y)
		x1, y1 = max(x1, p.X), max(y1, p.Y)
	}
	return x0, y0, x1, y1
}

// A viewpoint is what stays the same while the camera is moved about to
// find its place (findCamera): how it is turned, its lens, and what it is
// to show.
type viewpoint struct {
	octaves int
	width   int32 // the trial surface's, in pixels
	// how much the lens takes in from top to bottom, in degrees
	fovy float32
	// from what the camera looks at towards the eye
	back rl.Vector3
	// up on the screen, in the world
	up rl.Vector3
}

// camera looks at target from distance away.
func (v *viewpoint) camera(target rl.Vector3, distance float32) rl.Camera3D {
	eye := rl.Vector3Add(target, rl.Vector3Scale(v.back, distance))
	return rl.Camera3D{
		Position:   eye,
		Target:     target,
		Up:         rl.NewVector3(0, 1, 0),
		Fovy:       v.fovy,
		Projection: rl.CameraPerspective,
	}
}

// fits tells whether cam shows the whole piano, with a pixel to spare.
func (v *viewpoint) fits(cam rl.Camera3D) bool {
	x0, y0, x1, y1 := onScreen(cam, v.octaves, v.width)
	return x0 >= 1 && y0 >= 1 &&
		x1 <= float32(v.width)-1 && y1 <= trialHeight-1
}

// nearest is the shortest distance from target at which the whole piano
// fits. It is searched for by halving: the piano fits from far and not
// from near, and the point midway takes the place of one of them, till
// they meet.
func (v *viewpoint) nearest(target rl.Vector3) float32 {
	near, far := float32(1), float32(2000)
	for range 40 {
		midway := (near + far) / 2
		if v.fits(v.camera(target, midway)) {
			far = midway
		} else {
			near = midway
		}
	}
	return far
}

// centred is target moved up or down the screen, so that the piano seen
// from distance lies as far from the top as from the bottom.
func (v *viewpoint) centred(target rl.Vector3, distance float32) rl.Vector3 {
	_, top, _, bottom := onScreen(v.camera(target, distance),
		v.octaves, v.width)
	// how much of the world a pixel covers, that far off
	halfLens := float64(v.fovy) / 2 * math.Pi / 180
	perPixel := 2 * distance * float32(math.Tan(halfLens)) / trialHeight
	move := (trialHeight/2 - (top+bottom)/2) * perPixel
	return rl.Vector3Add(target, rl.Vector3Scale(v.up, move))
}

// findCamera sets the camera elevation degrees above the keys, with a
// lens of fovy degrees, and moves it in until the piano just fits.
func findCamera(aspect float32, elevation float64, fovy float32) rl.Camera3D {
	n := Octaves(aspect)
	angle := elevation * math.Pi / 180
	sin, cos := float32(math.Sin(angle)), float32(math.Cos(angle))
	v := viewpoint{
		octaves: n,
		width:   int32(trialHeight * aspect),
		fovy:    fovy,
		back:    rl.NewVector3(0, sin, cos),
		up:      rl.NewVector3(0, cos, -sin),
	}
	// from the middle of the piano. How near it can stand and where the
	// piano's middle is on the screen each change the other a little, so
	// both are found over again a few times
	target := rl.NewVector3(CaseWide(n)/2, KeyH/2, -KeyLen/2-0.2)
	distance := float32(1)
	for range 4 {
		distance = v.nearest(target)
		target = v.centred(target, distance)
	}
	// a hundredth further off than where it just fits
	return v.camera(target, distance*1.01)
}

// BevelBox draws a block whose top edges are bevelled: its sides rise from
// the footprint x0..x1, z0..z1 (z1 near) to just under the top, narrowing
// by taper; then a bevel on each side (left, right, near, far; zero for a
// sharp edge) leads in to the top face. A key that is down by depth tips
// about its far end (hinge: z0..z1 of the whole key); the near end sinks most.
func BevelBox(x0, x1, y0, y1, z0, z1 float32, bevel [4]float32,
	taper float32, hinge [2]float32, depth float32, top rl.Color) {
	tris := make([]rl.Vector3, 0, 60)
	cols := make([]rl.Color, 0, 20)
	BevelQuads(x0, x1, y0, y1, z0, z1, bevel, taper, hinge, depth,
		func(a, b, c, d rl.Vector3, n rl.Vector3) {
			// each face is lit by how it turns to the light
			col := Lit(top, n)
			tris = append(tris, a, b, c, a, c, d)
			cols = append(cols, col, col)
		})
	look.DrawTriangles3D(tris, cols)
}

// BevelQuads gives the faces of a BevelBox, each four corners and its
// outward normal.
func BevelQuads(x0, x1, y0, y1, z0, z1 float32, bevel [4]float32,
	taper float32, hinge [2]float32, depth float32,
	quad func(a, b, c, d, n rl.Vector3)) {
	drop := func(z float32) float32 {
		return -depth * PressTilt * (z - hinge[0]) /
			(hinge[1] - hinge[0])
	}
	v := func(x, y, z float32) rl.Vector3 {
		return rl.NewVector3(x, y+drop(z), z)
	}
	h := max(bevel[0], bevel[1], bevel[2], bevel[3])
	// three rings of corners, far left, far right, near right, near left
	ring := func(y, l, r, n, f float32) [4]rl.Vector3 {
		return [4]rl.Vector3{v(x0+l, y, z0+f), v(x1-r, y, z0+f),
			v(x1-r, y, z1-n), v(x0+l, y, z1-n)}
	}
	b := ring(y0, 0, 0, 0, 0)
	m := ring(y1-h, taper, taper, 0, 0)
	t := ring(y1, taper+bevel[0], taper+bevel[1], bevel[2], bevel[3])
	centre := rl.NewVector3((b[0].X+t[2].X)/2,
		(b[0].Y+t[2].Y)/2, (b[0].Z+t[2].Z)/2)
	q := func(a, b, c, d rl.Vector3) {
		quad(a, b, c, d, FaceNormal(a, b, d, centre))
	}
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

// KeyBoxes gives the blocks a key is made of, as BevelBox takes them, and
// whether each is the shaded front under a white key's cap. A white key
// has a cap, a little thicker than the rest and bevelled at the front, that
// sticks out over its front face as on a real piano; behind the black keys
// it is narrower. A black key narrows to a bevelled top.
func KeyBoxes(k Key, box func(x0, x1, y0, y1, z0, z1 float32,
	bevel [4]float32, taper float32, under bool)) {
	if k.Black {
		box(k.X0, k.X1, k.Y0, k.Y1, k.Z0, k.Z1,
			[4]float32{0.05, 0.05, 0.08, 0}, 0.05, false)
		return
	}
	const capH, lip, edge = 0.14, 0.05, 0.035
	split := k.Z0 + BlackLen // where the black keys end
	box(k.BX0, k.BX1, k.Y0, k.Y1, k.Z0, split,
		[4]float32{edge, edge, 0, 0}, 0, false)
	box(k.X0, k.X1, k.Y1-capH, k.Y1, split, k.Z1,
		[4]float32{edge, edge, edge, 0}, 0, false)
	box(k.X0+0.01, k.X1-0.01, k.Y0, k.Y1-capH, split, k.Z1-lip,
		[4]float32{}, 0, true)
}

// UnderShade is how much darker the front under a white key's cap is.
const UnderShade = 0.97

// DrawKey draws a key, down by depth, its top in the colour top.
func DrawKey(k Key, depth float32, top rl.Color) {
	KeyBoxes(k, func(x0, x1, y0, y1, z0, z1 float32,
		bevel [4]float32, taper float32, under bool) {
		c := top
		if under {
			c = look.Shade(top, UnderShade)
		}
		BevelBox(x0, x1, y0, y1, z0, z1, bevel, taper,
			[2]float32{k.Z0, k.Z1}, depth, c)
	})
}

// CaseBoxes gives the blocks of the piano's case for n octaves: the key
// bed, deep and reaching out in front of the keys as a key slip, so a key
// that goes down sinks into the housing and is never seen below it; and
// the rail behind the keys.
func CaseBoxes(n int, box func(x0, x1, y0, y1, z0, z1 float32)) {
	wide := CaseWide(n)
	box(-0.2, wide+0.2, -PressTilt-0.3, 0, -KeyLen-0.5, 0.2)
	box(-0.2, wide+0.2, 0, 0.75, -KeyLen-0.5, -KeyLen-0.08)
}

// Block draws a part of the piano that does not move.
func Block(x0, x1, y0, y1, z0, z1 float32, col rl.Color) {
	BevelBox(x0, x1, y0, y1, z0, z1, [4]float32{}, 0,
		[2]float32{z0, z1}, 0, col)
}

// GEHOER_WHOLE_PIANO=1: the whole view on the surface, to compare
var Whole = os.Getenv("GEHOER_WHOLE_PIANO") != ""

// Rows is the part of the view r the piano itself is drawn in: its
// first row of pixels, and how many, of the view's h. Where the width
// holds the piano the view is far taller than it, ten thousand pixels on
// a phone: more than a texture may be in Chrome, which then drew black
// over the whole screen (Sak 128). All of the view but the piano is empty.
func Rows(r rl.Rectangle, scale float32, h int32) (top, rows int32) {
	d := Drawn(r)
	if d.Height <= 0 || Whole {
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

// NameAt is where a name lies on key k: its middle, front to back, and how
// wide and long it is, near the key's front where a finger rests, as wide
// as the key allows.
func NameAt(k Key, tex rl.RenderTexture2D) (cz, w, h float32) {
	cz, room := k.Z1-0.95, (k.X1-k.X0)*0.85
	if k.Black {
		cz = k.Z1 - 0.6
	}
	h = 0.95 // the letters' line, front to back, in key widths
	w = h * float32(tex.Texture.Width) / float32(tex.Texture.Height)
	if w > room {
		w, h = room, room*float32(tex.Texture.Height)/float32(tex.Texture.Width)
	}
	return
}

// PressName presses the name into the top of key k, near its front where a
// finger rests: the letters a shade darker than the key, with a dark lip
// along their far edges and a light one along their near edges, as cut in.
func PressName(k Key, tex rl.RenderTexture2D, top rl.Color, in, depth float32) {
	cz, w, h := NameAt(k, tex)
	h *= 0.7 + 0.3*in // it settles in as it comes
	w *= 0.7 + 0.3*in
	c := onLightKey(top)
	PressAt(k, tex, cz, w, h, c.light, c.dark, c.ink, in, depth)
}

// nameColors are the colours a name is pressed into a key's top with.
type nameColors struct {
	light rl.Color // the lip along the letters' near edges
	dark  rl.Color // the lip along their far edges
	ink   rl.Color // the letters, a shade off the key's colour
	typed rl.Color // the letters typed, in the strongest contrast
}

// onLightKey are the colours on a key whose top is light: the letters
// darker than it, and nearly black when typed.
func onLightKey(top rl.Color) nameColors {
	return nameColors{
		light: look.Shade(top, 1.22),
		dark:  look.Shade(top, 0.55),
		ink:   look.Shade(top, 0.8),
		typed: rl.NewColor(30, 30, 30, 255),
	}
}

// onDarkKey are the colours on a key whose top is dark: the letters
// lighter than it, and nearly white when typed.
func onDarkKey(top rl.Color) nameColors {
	return nameColors{
		light: look.Mix(top, rl.White, 0.14),
		dark:  look.Shade(top, 0.4),
		ink:   look.Mix(top, rl.White, 0.42),
		typed: rl.NewColor(245, 243, 238, 255),
	}
}

// onKey are the colours on a key by how light its top looks to the eye,
// which sees green as the lightest and blue as the darkest: 0 for black,
// 255 for white.
func onKey(top rl.Color) nameColors {
	lightness := 0.2126*float32(top.R) + 0.7152*float32(top.G) +
		0.0722*float32(top.B)
	if lightness < 140 {
		return onDarkKey(top)
	}
	return onLightKey(top)
}

// PressLabel presses a key's name into its top just as PressName does the
// answer's, in the same place and the same perspective, as cut in: a shade
// off the key's colour (darker on a light key, lighter on a dark one); the
// letters typed, in filled, over them in the key's strongest contrast.
func PressLabel(k Key, tex, filled rl.RenderTexture2D, top rl.Color,
	depth float32) {
	cz, w, h := NameAt(k, tex)
	c := onKey(top)
	PressAt(k, tex, cz, w, h, c.light, c.dark, c.ink, 1, depth)
	if filled.ID != 0 {
		PressAt(k, filled, cz, w, h, c.light, c.dark, c.typed, 1, depth)
	}
}

// PressStack presses a black key's name into its top in capitals, one
// letter under the other along the key, each laid flat in the same
// perspective as a white key's letter, the last at the key's near end
// (bottom-justified); the first typed of them filled.
func PressStack(k Key, letters []rl.RenderTexture2D, typed int,
	top rl.Color, depth float32) {
	if len(letters) == 0 {
		return
	}
	room := (k.X1 - k.X0) * 0.85
	c := onKey(top)
	// one height for every letter: the widest one's fitted to the key
	aspect := float32(0)
	for _, t := range letters {
		aspect = max(aspect, float32(t.Texture.Width)/float32(t.Texture.Height))
	}
	h := room / aspect
	line := h * 0.82 // capitals close up
	z := k.Z1 - 0.15 - h/2
	for j := len(letters) - 1; j >= 0; j-- {
		t := letters[j]
		w := h * float32(t.Texture.Width) / float32(t.Texture.Height)
		ink := c.ink
		if j < typed {
			ink = c.typed
		}
		PressAt(k, t, z, w, h, c.light, c.dark, ink, 1, depth)
		z -= line
	}
}

// PressAt lays tex on the top of key k, w across and h front to back,
// centred at cz: a light lip along its near edges, a dark one along its
// far edges, and the letters themselves in ink.
func PressAt(k Key, tex rl.RenderTexture2D, cz, w, h float32,
	light, dark, ink rl.Color, in, depth float32) {
	// a key that is down tips about its far end, as in BevelBox: the
	// letters lie on its top and go down with it
	drop := func(z float32) float32 {
		return -depth * PressTilt * (z - k.Z0) / (k.Z1 - k.Z0)
	}
	y := float32(KeyH)
	if k.Black {
		y = BlackTop
	}
	y += 0.002
	cx := (k.X0 + k.X1) / 2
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

// Between is the view in which the drawn piano, rail to wood, fills
// top to bottom. Worked out once for each place: it asks the camera many
// times, and the piano's place is asked for many times a frame.
func Between(x, w, top, bottom, scale float32) rl.Rectangle {
	key := [5]float32{x, w, top, bottom, scale}
	if r, ok := places[key]; ok {
		return r
	}
	r := ViewTo(x, w, top, bottom, scale)
	for i := 0; i < 6; i++ {
		d := Drawn(r)
		if d.Height <= 0 {
			break
		}
		r.Height *= (bottom - top) / d.Height
		r.Y += top - Drawn(r).Y
	}
	if len(places) > 64 {
		places = map[[5]float32]rl.Rectangle{}
	}
	places[key] = r
	return r
}

var places = map[[5]float32]rl.Rectangle{}

// FrontY is where the bottom of the case's front is drawn on
// the canvas, when the piano is drawn into r; scale is how many pixels a
// canvas unit is.
func FrontY(r rl.Rectangle, scale float32) float32 {
	w, h := int32(r.Width*scale), int32(r.Height*scale)
	if w <= 0 || h <= 0 {
		return r.Y + r.Height
	}
	cam := Camera(float32(w) / float32(h))
	// the case's near bottom corner: its lowest point
	p := rl.GetWorldToScreenEx(rl.NewVector3(-0.2, -PressTilt-0.3, 0.2),
		cam, w, h)
	return r.Y + p.Y/scale
}

// ViewTo grows the view under top so the drawn front edge of the
// piano lands on bottom, not the edge of the picture. The picture is a whole
// number of pixels, so it hangs on scale, how many there are to a canvas
// unit.
func ViewTo(x, w, top, bottom, scale float32) rl.Rectangle {
	// the phone's layout asks for it many times a frame, and each answer
	// asks the camera over and over: worked out once for each place
	key := [5]float32{x, w, top, bottom, scale}
	if r, ok := views[key]; ok {
		return r
	}
	if len(views) > 64 {
		views = map[[5]float32]rl.Rectangle{}
	}
	r := ViewFit(x, w, top, bottom, scale)
	views[key] = r
	return r
}

var views = map[[5]float32]rl.Rectangle{}

func ViewFit(x, w, top, bottom, scale float32) rl.Rectangle {
	// the height of the view whose drawn front lands on bottom: the camera
	// changes with the view's shape, so it is searched for
	lo, hi := float32(1), 4*(bottom-top)
	for range 30 {
		mid := (lo + hi) / 2
		if FrontY(rl.NewRectangle(x, top, w, mid), scale) > bottom {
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
	KeyLight = rl.Vector3Normalize(rl.NewVector3(-0.35, 0.85, 0.4))
	KeyHalf  = rl.Vector3Normalize(rl.Vector3Add(KeyLight,
		rl.Vector3Normalize(rl.NewVector3(0, 0.6, 0.8))))
)

// FaceNormal is the outward normal of the face a, b, d of a box round centre.
func FaceNormal(a, b, d, centre rl.Vector3) rl.Vector3 {
	n := rl.Vector3Normalize(rl.Vector3CrossProduct(
		rl.Vector3Subtract(b, a), rl.Vector3Subtract(d, a)))
	mid := rl.Vector3Scale(rl.Vector3Add(b, d), 0.5)
	if rl.Vector3DotProduct(n, rl.Vector3Subtract(mid, centre)) < 0 {
		n = rl.Vector3Negate(n)
	}
	return n
}

// Lit shades a face's colour by how it turns to the light. A dark colour
// (a black key) also gets a shine where a face looks towards the light and
// the eye, so its facets show; a light one hardly needs it.
func Lit(c rl.Color, n rl.Vector3) rl.Color {
	d := max(0, rl.Vector3DotProduct(n, KeyLight))
	f := 0.68 + 0.4*d
	lum := (float32(c.R) + float32(c.G) + float32(c.B)) / (3 * 255)
	spec := float32(math.Pow(float64(max(0,
		rl.Vector3DotProduct(n, KeyHalf))), 6)) * 95 * (1 - lum)
	ch := func(v uint8) uint8 { return uint8(min(255, float32(v)*f+spec)) }
	return rl.NewColor(ch(c.R), ch(c.G), ch(c.B), c.A)
}

// Drawn is where the piano drawn into r actually lands on the canvas:
// the corners of its case and keys, seen through its camera. The view r
// has room round the model, more on one side than another; a frame round
// the piano goes round this. The layout asks for it many times a frame,
// and each answer asks the camera a dozen times: worked out once for each r.
func Drawn(r rl.Rectangle) rl.Rectangle {
	if d, ok := drawns[r]; ok {
		return d
	}
	if len(drawns) > 64 {
		drawns = map[rl.Rectangle]rl.Rectangle{}
	}
	d := DrawnFit(r)
	drawns[r] = d
	return d
}

var drawns = map[rl.Rectangle]rl.Rectangle{}

func DrawnFit(r rl.Rectangle) rl.Rectangle {
	if r.Width <= 0 || r.Height <= 0 {
		return r
	}
	const H = trialHeight
	W := int32(H * r.Width / r.Height)
	aspect := float32(W) / H
	x0, y0, x1, y1 := onScreen(Camera(aspect), Octaves(aspect), W)
	// what falls outside the view is cut off, and so not drawn
	x0, y0, x1, y1 = max(x0, 0), max(y0, 0), min(x1, float32(W)), min(y1, H)
	k := r.Height / H
	return rl.NewRectangle(r.X+x0*k, r.Y+y0*k, (x1-x0)*k, (y1-y0)*k)
}
