package material

import (
	"fmt"
	"image/color"
	"math"

	"gehoer/internal/bake"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// FaceKind is what a face is made of.
type FaceKind int

const (
	faceBronze FaceKind = iota
	faceSilver
	faceGold
	FaceDiamond
)

type faceKey struct {
	kind   FaceKind
	w, h   int // in pixels
	corner int // the corners' radius in pixels
}

var faceCache = map[faceKey]rl.Texture2D{}

// DrawFace paints the face of a puffy thing drawn at base, grown to box,
// in kind; the texture is made once for base's size.
func DrawFace(base, box rl.Rectangle, c look.Corners, kind FaceKind) {
	g := puffLayers(box)[2]
	if kind != FaceDiamond {
		g = box // metal is the whole thing: no cushion under
	}
	t, _ := FaceFor(base, c, kind)
	if t.ID == 0 {
		return // worked out on a thread: drawn when it is done
	}
	W, H := float32(t.Width), float32(t.Height)
	end := H / 2                 // an end in the texture: holds its corners
	endOut := end * g.Height / H // an end on the screen, the same shape
	if g.Width < 2*endOut {
		src := rl.NewRectangle(0, 0, W, H)
		rl.DrawTexturePro(t, src, g, rl.Vector2{}, 0, rl.White)
		return
	}
	part := func(sx, sw, dx, dw float32) {
		src := rl.NewRectangle(sx, 0, sw, H)
		dst := rl.NewRectangle(g.X+dx, g.Y, dw, g.Height)
		rl.DrawTexturePro(t, src, dst, rl.Vector2{}, 0, rl.White)
	}
	part(0, end, 0, endOut)
	part(end, W-2*end, endOut, g.Width-2*endOut)
	part(W-end, end, g.Width-endOut, endOut)
}

// FaceFor is the face of a puffy thing drawn at base, in kind, and
// whether it had to be made now.
//
// One face for each metal and height, three heights wide, its ends
// drawn as they are and its middle stretched to the box's width.
// Worked out again for every width, each new digit of the score
// cost a phone up to 3 s, and the faces were never let go (Sak 100).
func FaceFor(base rl.Rectangle, c look.Corners, kind FaceKind) (
	t rl.Texture2D, made bool) {
	f := puffLayers(base)[2]
	if kind != FaceDiamond {
		f = base
	}
	// one size on every screen, sharp on a phone's: the build bakes
	// the faces (package bake), and one baked face fits them all
	const h = 256
	corner := int(c[0]/f.Height*h + 0.5)
	key := faceKey{kind, 3 * h, h, corner}
	t, ok := faceCache[key]
	if !ok {
		t = faceTexture(key)
		if t.ID != 0 { // 0: still worked out on a thread (bake.Later)
			faceCache[key] = t
		}
	}
	return t, !ok
}

// faceTexture is the face as a texture: the metals in satin (satin.go),
// the diamond worked out point by point.
func faceTexture(key faceKey) rl.Texture2D {
	if key.kind != FaceDiamond {
		return satinFace(key)
	}
	w, h := key.w, key.h
	// «plain»: those baked before had their colours multiplied by the cover
	name := fmt.Sprintf("face-diamond-plain-%d", key.corner)
	px := bake.Later(MarkMetal(name), w, h, func() []color.RGBA {
		return diamondPixels(w, h, key.corner)
	})
	if px == nil {
		return rl.Texture2D{} // not done yet
	}
	t := bake.PixelTexture(w, h, px)
	rl.SetTextureFilter(t, rl.FilterBilinear)
	return t
}

// diamondPixels is a w × h face of diamond, its corners round with the
// radius corner. The colour is stored plain, and the cover in A alone: the
// drawing multiplies them, and done here too it made the edge dark. Where
// nothing is covered the colour still stands, clear, since a picture drawn
// smaller or larger mixes each pixel with those beside it.
func diamondPixels(w, h, corner int) []color.RGBA {
	px := make([]color.RGBA, w*h)
	for y := range h {
		for x := range w {
			u := (float64(x) + 0.5) / float64(w)
			v := (float64(y) + 0.5) / float64(h)
			c := diamondAt(u, v, x, y, w, h)
			a := cornerCover(x, y, w, h, corner)
			px[y*w+x] = color.RGBA{u8(c[0]), u8(c[1]), u8(c[2]),
				u8(a)}
		}
	}
	return px
}

// MetalOf is the colours of a metal face; the diamond has none.
func MetalOf(k FaceKind) MetalColours {
	return []MetalColours{MetalBronze, MetalSilver, MetalGold}[k]
}

// cornerCover is how much of pixel (x, y) lies inside a w × h box with
// round corners of radius r: 1 inside, 0 out, between on the edge.
func cornerCover(x, y, w, h, r int) float64 {
	fx, fy := float64(x)+0.5, float64(y)+0.5
	rr := float64(r)
	cx := math.Max(rr, math.Min(float64(w)-rr, fx))
	cy := math.Max(rr, math.Min(float64(h)-rr, fy))
	d := math.Hypot(fx-cx, fy-cy)
	return math.Max(0, math.Min(1, rr-d+0.5))
}

// mixIn moves colour a towards b by t.
func mixIn(a, b [3]float64, t float64) [3]float64 {
	for i := range a {
		a[i] += (b[i] - a[i]) * t
	}
	return a
}

// hueRGB is the pure colour of a hue (0 to 360), as rl.ColorFromHSV at
// full saturation and value: worked out here, since on the web each call
// into raylib crosses a bridge, and diamondAt asks for every pixel (95 000
// calls in one frame, Sak 100)
func hueRGB(hue float64) [3]float64 {
	f := func(n float64) float64 {
		k := math.Mod(n+hue/60, 6)
		return 1 - math.Max(0, math.Min(math.Min(k, 4-k), 1))
	}
	return [3]float64{f(5), f(3), f(1)}
}

// diamondAt is diamond at (u, v) of a w × h face, pixel (x, y): pale
// ice, a faint band of every colour slanting across as light split by a
// prism, a bevel with bright and dark rims, and a few small four-pointed
// sparkles.
func diamondAt(u, v float64, x, y, w, h int) [3]float64 {
	hi, lo := [3]float64{0.95, 0.98, 1}, [3]float64{0.78, 0.88, 0.96}
	c := Ramp([][3]float64{hi, lo}, []float64{0, 1}, v*0.6+0.2)
	// the prism: hue running along a slant, faint
	hue := math.Mod((u*0.8+v*0.5)*360, 360)
	prism := hueRGB(hue)
	c = mixIn(c, prism, 0.14)
	// the bevel
	px, py := float64(x), float64(y)
	const rim = 5 // in the face's own pixels, as cell: one face fits all
	switch {
	case py < rim || px < rim:
		c = mixIn(c, [3]float64{1, 1, 1}, 0.8)
	case py > float64(h)-rim || px > float64(w)-rim:
		c = mixIn(c, [3]float64{0.5, 0.62, 0.75}, 0.7)
	}
	// sparkles: a few small crosses, each in a cell of its own
	const cell = 16
	cx, cy := x/cell, y/cell
	if hashNoise(cx, cy) > 0.86 {
		mx := float64(cx*cell + cell/2)
		my := float64(cy*cell + cell/2)
		dx, dy := math.Abs(px-mx), math.Abs(py-my)
		arm := float64(cell) * 0.45
		if dx*dy < arm*0.6 && dx+dy < arm {
			glow := 1 - (dx+dy)/arm
			c = mixIn(c, [3]float64{1, 1, 1}, glow)
		}
	}
	return c
}
