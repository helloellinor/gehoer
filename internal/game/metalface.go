package game

import (
	"fmt"
	"gehoer/internal/look"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The faces of the score box at the steps of the combo, worked out point
// by point as a texture, as real metal and stone look: brushed bronze,
// silver and gold, and a cut diamond.

// faceKind is what a face is made of.
type faceKind int

const (
	faceBronze faceKind = iota
	faceSilver
	faceGold
	faceDiamond
)

type faceKey struct {
	kind   faceKind
	style  int // how metal is drawn: see faceStyle
	w, h   int // in pixels
	corner int // the corners' radius in pixels
}

// The ways of drawing a metal button tried out, by number:
// 0 Kupla, 1 Børsta, 2 Fasa, 3 Polert, 4 Kule.

// faceStyle is the way the box is drawn: Fasa, a metal cushion
// (telleksjon.png, chosen 2026-12-11).
var faceStyle = 2

// metalLooks are the two ways all the game's metal may look alike: the
// medal balls' mirror on the box too (Sphere), or the box's bevel on the
// balls too (Fasa). setMetalLook picks one for both.
var metalLooks = []string{"Kule-metall", "Fasa", "Kombinert"}
var metalLook = 1 // Fasa: all of it cushions, in metal colours

func setMetalLook(i int) {
	metalLook = i
	faceStyle = []int{4, 2, 5}[i]
}

var faceCache = map[faceKey]rl.Texture2D{}

// drawFace paints the face of a puffy thing drawn at base, grown to box,
// in kind; the texture is made once for base's size.
func drawFace(base, box rl.Rectangle, c look.Corners, kind faceKind) {
	g := puffLayers(box)[2]
	if kind != faceDiamond {
		g = box // metal is the whole thing: no cushion under
	}
	t, _ := faceFor(base, c, kind)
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

// faceFor is the face of a puffy thing drawn at base, in kind, and
// whether it had to be made now.
//
// One face for each metal and height, three heights wide, its ends
// drawn as they are and its middle stretched to the box's width.
// Worked out again for every width, each new digit of the score
// cost a phone up to 3 s, and the faces were never let go (Sak 100).
func faceFor(base rl.Rectangle, c look.Corners, kind faceKind) (
	t rl.Texture2D, made bool) {
	f := puffLayers(base)[2]
	if kind != faceDiamond {
		f = base
	}
	// one size on every screen, sharp on a phone's: the build bakes
	// the faces (baked.go), and one baked face fits them all
	const h = 256
	corner := int(c[0]/f.Height*h + 0.5)
	key := faceKey{kind, faceStyle, 3 * h, h, corner}
	t, ok := faceCache[key]
	if !ok {
		t = faceTexture(key)
		if t.ID != 0 { // 0: still worked out on a thread (bakedLater)
			faceCache[key] = t
		}
	}
	return t, !ok
}

// faceTexture works a face out point by point.
func faceTexture(key faceKey) rl.Texture2D {
	if key.kind != faceDiamond {
		return satinFace(key) // the metals: satin (satin.go)
	}
	w, h := key.w, key.h
	name := fmt.Sprintf("face-diamond-%d", key.corner)
	px := look.BakedLater(name, w, h, func() []color.RGBA {
		return facePixels(key)
	})
	if px == nil {
		return rl.Texture2D{} // not done yet
	}
	t := look.PixelTexture(w, h, px)
	rl.SetTextureFilter(t, rl.FilterBilinear)
	return t
}

// facePixels works faceTexture's picture out.
func facePixels(key faceKey) []color.RGBA {
	w, h := key.w, key.h
	px := look.BlankPixels(w, h, rl.Blank)
	for y := range h {
		for x := range w {
			a := cornerCover(x, y, w, h, key.corner)
			if a <= 0 {
				continue
			}
			u := (float64(x) + 0.5) / float64(w)
			v := (float64(y) + 0.5) / float64(h)
			var c [3]float64
			switch key.kind {
			case faceDiamond:
				c = diamondAt(u, v, x, y, w, h)
			default:
				m := metalOf(key.kind)
				c = metalAt(key.style, m, u, v, x, y, w, h)
			}
			px[y*w+x] = color.RGBA{u8(c[0] * a), u8(c[1] * a),
				u8(c[2] * a), u8(a)} // premultiplied
		}
	}
	return px
}

// metalOf is the metal of a face.
func metalOf(k faceKind) metal {
	return []metal{metalBronze, metalSilver, metalGold}[k]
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

// hash is a fixed noise in 0..1 for whole numbers.
func hash(a, b int) float64 {
	n := uint32(a*374761393+b*668265263) ^ 0x5bd1e995
	n = (n ^ n>>13) * 1274126177
	return float64((n^n>>16)&0xffff) / 0xffff
}

// brushedAt is brushed metal m at (u, v) of the face, pixel row y and
// column x: its bands top to bottom, fine streaks along each row as the
// brush left them, and a soft glint slanting across.
func brushedAt(m metal, u, v float64, y, x int) [3]float64 {
	bands := m[:len(m)-1]
	var stops [][3]float64
	var at []float64
	for i, b := range bands {
		stops = append(stops, light(b, 0))
		at = append(at, float64(i)/float64(len(bands)-1))
	}
	c := ramp(stops, at, v)
	// the brush: each row a little lighter or darker, and a grain
	streak := (hash(y, 7)-0.5)*0.09 + (hash(y, x/9)-0.5)*0.04
	// the glint: a soft bright line slanting from top right
	d := (u*0.5 + v) - 0.62
	glint := 0.45 * math.Exp(-d*d/0.004)
	for i := range c {
		c[i] = math.Max(0, math.Min(1, c[i]+streak))
		c[i] += (1 - c[i]) * glint
	}
	return c
}

// metalAt is metal m drawn in style at (u, v) of a w × h face, pixel
// (x, y). m[1] is its brightest, m[2] its middle, m[4] its deep tone.
func metalAt(style int, m metal, u, v float64, x, y, w, h int) [3]float64 {
	hi, mid, deep := light(m[1], 0), light(m[2], 0), light(m[4], 0)
	switch style {
	case 0: // Kupla: domed, light on top, darker to the bottom, a soft
		// highlight high up, as a raised button lit from above
		c := ramp([][3]float64{hi, mid, deep}, []float64{0, 0.45, 1}, v)
		d := (v - 0.2) / 0.16
		e := (u - 0.5) / 0.55
		return mixIn(c, [3]float64{1, 1, 1}, 0.5*math.Exp(-d*d-e*e))
	case 1: // Børsta: the metal's bands with brush streaks and a glint
		return brushedAt(m, u, v, y, x)
	case 2: // Fasa: flat metal with a bevelled rim: bright on the top
		// and left, dark on the bottom and right
		c := ramp([][3]float64{hi, mid}, []float64{0, 1}, v*0.6+0.2)
		px, py := float64(x), float64(y)
		rim := 5.0 * DrawScaleF()
		switch {
		case py < rim || px < rim:
			c = mixIn(c, hi, 0.7)
		case py > float64(h)-rim || px > float64(w)-rim:
			c = mixIn(c, deep, 0.75)
		}
		return c
	}
	if style == 5 {
		return barAt(m[2], x, y, w, h)
	}
	if style == 4 {
		// Sphere: the same mirror as the medal balls (metalShade), the
		// face bent as a cylinder lying along it, round at the ends
		ny := (v - 0.5) * 1.5
		side := math.Max(0, math.Abs(u-0.5)-0.42) * 6
		nx := math.Copysign(side, u-0.5)
		nz := math.Sqrt(math.Max(0.05, 1-nx*nx-ny*ny))
		return metalShade(m[2], nx, ny, nz)
	}
	// Polished: domed and polished: the sky bright at the top, the metal
	// itself, and a bright floor bounced back at the very bottom
	c := ramp([][3]float64{hi, mid, mid, deep, hi},
		[]float64{0, 0.35, 0.55, 0.85, 1}, v)
	d := (u*0.4 + v) - 0.3
	return mixIn(c, [3]float64{1, 1, 1}, 0.35*math.Exp(-d*d/0.006))
}

// barAt is metal c as a cast bar or a square coin at pixel (x, y) of a
// w × h face: a raised rim round it, bevelled on both sides, and a flat
// field inside, softly mirroring the room, where the number is struck.
// It is lit as the balls are (blendShade), so all metal feels alike.
func barAt(c rl.Color, x, y, w, h int) [3]float64 {
	k := DrawScaleF()
	px, py := float64(x)+0.5, float64(y)+0.5
	// the nearest edge, and the way out to it
	d, dx, dy := px, -1.0, 0.0
	for _, e := range [][3]float64{{float64(w) - px, 1, 0},
		{py, 0, -1}, {float64(h) - py, 0, 1}} {
		if e[0] < d {
			d, dx, dy = e[0], e[1], e[2]
		}
	}
	outer, top, inner := 3*k, 6*k, 9*k // the rim's three bands
	v := py / float64(h)
	ny := (v - 0.5) * 0.9 // the field: a soft bend, sky above
	nx, s := 0.0, 0.0
	switch {
	case d < outer: // the outer bevel: turned out
		nx, ny, s = 0.62*dx, 0.62*dy, 1
	case d < top: // the rim's top: flat, high
		nx, ny = 0, -0.15
	case d < inner: // the inner bevel: turned in, to the field
		nx, ny, s = -0.62*dx, -0.62*dy, 1
	}
	nz := math.Sqrt(math.Max(0.05, 1-nx*nx-ny*ny))
	col := blendShade(c, nx, ny, nz, s)
	if d >= top && d < inner {
		return col
	}
	// the field and the rim's top: polished, a little brighter
	return mixIn(col, light(c, 0.35), 0.3)
}

// mixIn moves colour a towards b by t.
func mixIn(a, b [3]float64, t float64) [3]float64 {
	for i := range a {
		a[i] += (b[i] - a[i]) * t
	}
	return a
}

// DrawScaleF is DrawScale as a float64.
func DrawScaleF() float64 { return float64(look.DrawScale()) }

// RenderFaceSheet paints the game's metal in each look (rows): the score
// box in bronze, silver, gold and diamond, and the medal balls beside,
// into the PNG at path: for choosing one look for all. Run by cmd/chipicons.
func (g *Game) RenderFaceSheet(path string) {
	// a plate is a minor tenth wider than high: 96 × 2^(15/12) = 228
	const bw, bh, gap, label = 228, 96, 30, 190
	rows := len(metalLooks)
	w := int32(label + 4*(bw+gap) + 3*(bh+gap) + gap)
	h := int32(rows*(bh+gap) + gap)
	rt := rl.LoadRenderTexture(w, h)
	rl.BeginTextureMode(rt)
	rl.ClearBackground(look.Background)
	was := metalLook
	round := look.Corners{look.Small, look.Small, look.Small, look.Small}
	for s := range metalLooks {
		setMetalLook(s)
		y := float32(gap + s*(bh+gap))
		g.text(metalLooks[s], 10, y+bh/2-12, 26, look.Ink)
		for k := range 4 {
			x := float32(label + k*(bw+gap))
			r := rl.NewRectangle(x, y, bw, bh)
			fill := hex(0xbfe0f2) // diamond's ice
			note := sugarKey{filled: true, note: true}
			note.c = hex(0x2f6aa8)
			if k < 3 {
				m := metalOf(faceKind(k))
				fill, note.c = m[2], m[len(m)-1]
			}
			drawPuffy(r, round, fill, false)
			drawFace(r, r, round, faceKind(k))
			note.flags = k + 1
			drawSugar(x+40, y+bh/2, 22, note, rl.White)
			g.digits("1240", x+75, y+bh/2-15, 30, look.Ink)
		}
		// the medals: bronze, silver, gold
		for k := range 3 {
			x := float32(label + 4*(bw+gap) + k*(bh+gap))
			drawMedal(x+bh/2, y+bh/2, bh/2*0.8, medalBronze+k)
		}
	}
	setMetalLook(was)
	rl.EndTextureMode()
	img := rl.LoadImageFromTexture(rt.Texture)
	rl.ImageFlipVertical(img)
	rl.ExportImage(*img, path)
	rl.UnloadImage(img)
	rl.UnloadRenderTexture(rt)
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

// diamondAt is diamond, bevelled as the metals are (Fasa), at (u, v)
// of a w × h face, pixel (x, y): pale ice, a faint band of every colour
// slanting across as light split by a prism, the bevel's bright and dark
// rims, and a few small four-pointed sparkles.
func diamondAt(u, v float64, x, y, w, h int) [3]float64 {
	hi, lo := [3]float64{0.95, 0.98, 1}, [3]float64{0.78, 0.88, 0.96}
	c := ramp([][3]float64{hi, lo}, []float64{0, 1}, v*0.6+0.2)
	// the prism: hue running along a slant, faint
	hue := math.Mod((u*0.8+v*0.5)*360, 360)
	prism := hueRGB(hue)
	c = mixIn(c, prism, 0.14)
	// the bevel, as Fasa
	px, py := float64(x), float64(y)
	rim := 5.0 * DrawScaleF()
	switch {
	case py < rim || px < rim:
		c = mixIn(c, [3]float64{1, 1, 1}, 0.8)
	case py > float64(h)-rim || px > float64(w)-rim:
		c = mixIn(c, [3]float64{0.5, 0.62, 0.75}, 0.7)
	}
	// sparkles: a few small crosses, each in a cell of its own
	cell := int(16 * DrawScaleF())
	cx, cy := x/cell, y/cell
	if hash(cx, cy) > 0.86 {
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
