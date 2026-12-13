package game

import (
	"cmp"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"strconv"

	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The buttons' shape. Every button and box is raised as pute's Knapp: a
// flat top, its edge rounded off; the same shape as the score box's
// metal, and as deep (Sak 134, chosen from pictures 2026-12-11). The
// button itself is drawn flat in its colour, with its glow, as before
// (puff.go); the shape's light and shade are laid over it from a small
// picture: white where the shape is lighter than its colour, black where
// it is darker. So one picture serves every colour, and a colour that
// changes costs nothing.
//
// The picture is worked out by pute for a grey button, once for each
// set of corners and depth, at knappPx pixels a unit, and stretched to
// the button: its corners as they are, its sides and middle drawn out.
// The build bakes them (baked.go).

const (
	// knappDjupn is how far in from its edge a button reaches its flat
	// top, as a share of half its shorter side. The metal has the same.
	knappDjupn = 0.18
	knappPx    = 2 // the picture's pixels a unit of the layout
	// pressed: flatter, as if pushed in, and a little darker
	knappTryktDjupn = 0.45
	knappTryktHoegd = 0.6
	knappTryktMoerk = 0.07
)

// GEHOER_ALLE_TRYKTE=1: every button as pressed, for the build to bake
// that state and for pictures of it.
var alleTrykte = os.Getenv("GEHOER_ALLE_TRYKTE") != ""

// Proposals, for pictures only (Sak 134, 146), until one is chosen:
// GEHOER_FRAMLEGG_FLAT=1: the flat shape (till now the pressed one) is
// every button's own, without its glow; =2: with its glow. The metal is
// then as flat, and its outermost edge, white with mirrored light, is
// cut away. GEHOER_FRAMLEGG_TRYKT=a: a pressed button is a dent, lit
// the other way round; =b: a key pushed down, lower, flatter, darker.
var (
	// chosen 2026-12-11: the flat shape without its glow (1), and
	// pressed the same with a shade round its outside (0)
	framleggFlat = cmp.Or(os.Getenv("GEHOER_FRAMLEGG_FLAT"), "1")
	// pressed: a dent (1). Chosen 2026-12-12 (Sak 177): the shade round
	// the outside (0) made a pressed button look lifted
	framleggTrykt = cmp.Or(os.Getenv("GEHOER_FRAMLEGG_TRYKT"), "1")
)

// knappKant is the breadth of a button's rounded edge before it is
// flattened, in units: the same on every button.
const knappKant = 8

// knappStyrke is how strong the shape's light and shade are laid on:
// 1 as pute works them out. GEHOER_FRAMLEGG_STYRKE sets it, for
// pictures to choose from.
var knappStyrke = func() float64 {
	s, err := strconv.ParseFloat(os.Getenv("GEHOER_FRAMLEGG_STYRKE"), 64)
	if err != nil {
		return 0.6 // chosen from pictures, 2026-12-11
	}
	return s
}()

// The shapes a button's light and shade are worked out for.
const (
	slagHeva     = iota // raised
	slagFlat            // flatter
	slagDokk            // a dent: flat, lit the other way round
	slagTast            // a key pushed down: flatter still
	slagDokkDjup        // a dent as deep as a raised button stands up
	slagIngen           // no shape: level with what it lies on
	slagSkugge          // a dent's shade, without its light
)

// knappSyn is how a button looks now: its shape, how much darker (or,
// below 0, lighter) than its colour it is, whether it sinks, how much
// of the pressed blue is mixed in, and how much smaller it is drawn.
type knappSyn struct {
	slag   int
	dark   float32
	sinks  bool
	blue   float32
	shrink float32
	shade  bool // a dark shade round its outside
}

// knappSlag is how a button looks, pressed or not. The pressed looks
// are proposals to choose among (GEHOER_FRAMLEGG_TRYKT, 1 to 8).
func knappSlag(pressed bool) knappSyn {
	switch {
	case framleggFlat == "" && pressed:
		return knappSyn{slag: slagFlat, dark: knappTryktMoerk,
			sinks: true}
	case framleggFlat == "":
		return knappSyn{slag: slagHeva}
	case !pressed:
		return knappSyn{slag: slagFlat, dark: knappTryktMoerk}
	}
	switch framleggTrykt {
	case "0": // as it stands, with a shade round its outside
		return knappSyn{slag: slagFlat, dark: knappTryktMoerk,
			shade: true}
	case "1", "a": // a dent: the light the other way round
		return knappSyn{slag: slagDokk, dark: 0.12}
	case "3": // a deep dent
		return knappSyn{slag: slagDokkDjup, dark: 0.14}
	case "4": // level with the panel: no shape at all, darker
		return knappSyn{slag: slagIngen, dark: 0.16, sinks: true}
	case "5": // a dent with its shade only, no light on its far edge
		return knappSyn{slag: slagSkugge, dark: 0.10}
	case "6": // the flat key, in the pressed blue
		return knappSyn{slag: slagTast, dark: 0.07, sinks: true,
			blue: 0.3}
	case "7": // the flat key, lit up
		return knappSyn{slag: slagTast, dark: -0.5, sinks: true}
	case "8": // the flat key, a little smaller
		return knappSyn{slag: slagTast, dark: 0.12, shrink: 0.05}
	}
	// 2: a key pushed down: lower, flatter, darker
	return knappSyn{slag: slagTast, dark: 0.14, sinks: true}
}

// knappKey is all a button's light and shade hang on, in half units.
type knappKey struct {
	c    [4]int // the corners' radii
	kant int    // the rounded edge's breadth
	w, h int    // its size where it is too small to stretch, else 0
	slag int
}

type knappBilete struct {
	t      rl.Texture2D
	hj     float32 // a corner's side in the picture, in pixels
	bw, bh float32 // the picture's size
}

var knappCache = map[knappKey]knappBilete{}

func halvt(v float32) int { return int(v*2 + 0.5) }

// stega is halvt in steps of about a sixteenth of the size: 225 and 228
// are the same picture, drawn out a hair, where each size had its own
// before. A round button that grows and shrinks (the rhythm's) asked
// for a new picture at every size, and each stopped the game (Sak 175).
// A small button keeps its exact size: there a step would show.
func stega(v float32) int {
	n := halvt(v)
	step := 1
	for step*32 <= n {
		step *= 2
	}
	return (n + step/2) / step * step
}

// drawKnappShade lays the shape's light and shade over the button r.
func drawKnappShade(r rl.Rectangle, c corners, slag int) {
	// the same rounded edge on a button of any size: by its size, a
	// large button's edge was broad and slack (2026-12-11)
	kant := float32(knappKant)
	key := knappKey{kant: halvt(kant), slag: slag}
	big := float32(0)
	for i := range c {
		key.c[i] = halvt(c[i])
		big = max(big, c[i])
	}
	hj := float32(math.Ceil(float64(max(big, kant)))) + 2 // in units
	if r.Width < 2*hj+2 {
		key.w = stega(r.Width)
	}
	if r.Height < 2*hj+2 {
		key.h = stega(r.Height)
	}
	b, ok := knappCache[key]
	if !ok {
		b = knappShade(key, hj)
		if b.t.ID == 0 {
			return // worked out on a thread: drawn when it is done
		}
		knappCache[key] = b
	}
	// the three columns and rows: a corner, what is drawn out, a corner
	xs := [4]float32{0, b.hj, b.bw - b.hj, b.bw}
	dx := [4]float32{0, hj, r.Width - hj, r.Width}
	if key.w > 0 { // too narrow to draw out: the picture is its size
		xs, dx = [4]float32{0, b.bw, b.bw, b.bw},
			[4]float32{0, r.Width, r.Width, r.Width}
	}
	ys := [4]float32{0, b.hj, b.bh - b.hj, b.bh}
	dy := [4]float32{0, hj, r.Height - hj, r.Height}
	if key.h > 0 {
		ys, dy = [4]float32{0, b.bh, b.bh, b.bh},
			[4]float32{0, r.Height, r.Height, r.Height}
	}
	for j := range 3 {
		for i := range 3 {
			sw, sh := xs[i+1]-xs[i], ys[j+1]-ys[j]
			dw, dh := dx[i+1]-dx[i], dy[j+1]-dy[j]
			if sw <= 0 || sh <= 0 || dw <= 0 || dh <= 0 {
				continue
			}
			src := rl.NewRectangle(xs[i], ys[j], sw, sh)
			dst := rl.NewRectangle(r.X+dx[i], r.Y+dy[j], dw, dh)
			rl.DrawTexturePro(b.t, src, dst, rl.Vector2{}, 0,
				rl.White)
		}
	}
}

// knappShade works the light and shade of a button out: pute raises a
// grey one, and each point is kept as white or black, as strong as it is
// lighter or darker than the grey.
func knappShade(key knappKey, hj float32) knappBilete {
	side := int(hj*knappPx)*2 + 2 // two corners and a strip to draw out
	w, h := side, side
	if key.w > 0 {
		w = key.w * knappPx / 2
	}
	if key.h > 0 {
		h = key.h * knappPx / 2
	}
	name := fmt.Sprintf("knapp-%d.%d.%d.%d-%d-%d", key.c[0], key.c[1],
		key.c[2], key.c[3], key.kant, key.slag)
	px := bakedLater(name, w, h, func() []color.RGBA {
		return knappShadePixels(key, w, h)
	})
	if px == nil {
		return knappBilete{} // still worked out: no shade this frame
	}
	t := pixelTexture(w, h, px)
	rl.SetTextureFilter(t, rl.FilterBilinear)
	rl.SetTextureWrap(t, rl.WrapClamp)
	return knappBilete{t: t, hj: float32(int(hj * knappPx)),
		bw: float32(w), bh: float32(h)}
}

func knappShadePixels(key knappKey, w, h int) []color.RGBA {
	var radii [4]int
	for i, c := range key.c {
		radii[i] = c * knappPx / 2
	}
	const grey = 128
	cover := make([]float64, w*h)
	// a clear pixel all round: the edge is measured from what is clear
	src := image.NewNRGBA(image.Rect(0, 0, w+2, h+2))
	for y := range h {
		for x := range w {
			a := cover4(x, y, w, h, radii)
			cover[y*w+x] = a
			if a > 0 {
				src.SetNRGBA(x+1, y+1,
					color.NRGBA{grey, grey, grey, u8(a)})
			}
		}
	}
	v := material.Standard()
	v.Profil, v.Hoegd, v.Glans, v.Overs = material.Kule, 1, 0, 2
	v.DjupnPx = float64(key.kant) * knappPx / 2
	switch key.slag {
	case slagFlat:
		v.DjupnPx *= knappTryktDjupn
		v.Hoegd = knappTryktHoegd
	case slagIngen:
		return make([]color.RGBA, w*h)
	case slagDokk, slagSkugge:
		// the light from the other side: it reads as a dent
		v.DjupnPx *= knappTryktDjupn
		v.Hoegd = knappTryktHoegd
		v.Lys = [3]float64{-v.Lys[0], -v.Lys[1], v.Lys[2]}
	case slagDokkDjup:
		v.Lys = [3]float64{-v.Lys[0], -v.Lys[1], v.Lys[2]}
	case slagTast:
		v.DjupnPx *= 0.2
		v.Hoegd = 0.35
	}
	v.DjupnPx = max(v.DjupnPx, 1)
	img := material.Pute(src, v)
	px := make([]color.RGBA, w*h)
	for i := range px {
		p := img.NRGBAAt(i%w+1, i/w+1)
		if p.A == 0 {
			continue
		}
		// lighter than the grey: white; darker: black; as strong as
		// the colour is to be moved that way, and no more than the
		// button covers the pixel
		d := (float64(p.R) - grey) / 255
		k := d / (1 - grey/255.0)
		tone := uint8(255)
		if d < 0 {
			k, tone = -d/(grey/255.0), 0
		} else if key.slag == slagSkugge {
			k = 0 // the shade only
		}
		px[i] = color.RGBA{tone, tone, tone,
			u8(k * knappStyrke * cover[i])}
	}
	return px
}

// cover4 is cornerCover with a radius of its own at each corner: top
// left, top right, bottom right, bottom left.
func cover4(x, y, w, h int, c [4]int) float64 {
	i := 0
	switch left, top := x < w/2, y < h/2; {
	case !left && top:
		i = 1
	case !left && !top:
		i = 2
	case left && !top:
		i = 3
	}
	return cornerCover(x, y, w, h, c[i])
}
