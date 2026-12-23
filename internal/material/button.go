package material

import (
	"cmp"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"

	"gehoer/internal/bake"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The buttons' shape. Every button and box is raised as the metal's
// Button body: a flat top, its edge rounded off; the same shape as the
// score box's metal, and as deep (Sak 134, chosen from pictures
// 2026-12-11). The button itself is drawn flat in its colour (puff.go);
// the shape's light and shade are laid over it from a small picture:
// white where the shape is lighter than its colour, black where it is
// darker. So one picture serves every colour, and a colour that changes
// costs nothing.
//
// The picture is worked out as a grey Cushion, once for each
// set of corners and depth, at buttonPx pixels a unit, and stretched to
// the button: its corners as they are, its sides and middle drawn out.
// The build bakes them (package bake).

const (
	// buttonDepth is how far in from its edge a button reaches its flat
	// top, as a share of half its shorter side. The metal has the same.
	buttonDepth = 0.18
	buttonPx    = 2 // the picture's pixels a unit of the layout
	// flatDepth and flatHeight make a thing flat, as every button at
	// rest is, the metal and the dents too: its rounded edge is so much
	// of its full breadth, and it stands up so much of its full height
	flatDepth  = 0.45
	flatHeight = 0.6
	// RestDarken is how much darker than its colour a button at rest is.
	RestDarken = 0.07
)

// GEHOER_ALL_PRESSED=1: every button as pressed, for the build to bake
// that state and for pictures of it.
var allPressed = os.Getenv("GEHOER_ALL_PRESSED") != ""

// The buttons were chosen from pictures (Sak 134, 146, 177). The other
// proposals can still be drawn, to compare with:
var (
	// GEHOER_PROPOSAL_FLAT=2 gives the flat buttons their glow. Chosen
	// 2026-12-11: without it (1)
	flatProposal = cmp.Or(os.Getenv("GEHOER_PROPOSAL_FLAT"), "1")
	// GEHOER_PROPOSAL_PRESSED is how a pressed one looks, 0 to 8
	// (buttonLookOf). Chosen 2026-12-12: a dent (1), as the shade round
	// the outside (0) made a pressed button look lifted
	pressedProposal = cmp.Or(os.Getenv("GEHOER_PROPOSAL_PRESSED"), "1")
)

// buttonEdge is the breadth of a button's rounded edge before it is
// flattened, in units: the same on every button.
const buttonEdge = 8

// buttonStrength is how strong the shape's light and shade are laid on:
// 1 as Cushion works them out. GEHOER_PROPOSAL_STRENGTH sets it, for
// pictures to choose from.
var buttonStrength = envFloat("GEHOER_PROPOSAL_STRENGTH", chosenStrength)

// chosenStrength was chosen from pictures, 2026-12-11.
const chosenStrength = 0.6

// The shapes a button's light and shade are worked out for. The number is
// part of a baked picture's name (buttonShade), so it stays; 0 was a
// raised button, till they were all made flat.
const (
	shadeFlat     = iota + 1 // as every button at rest
	shadeDent                // a dent: flat, lit the other way round
	shadeKey                 // a key pushed down: flatter still
	shadeDentDeep            // a dent as deep as a raised button stands up
	shadeNone                // no shape: level with what it lies on
	shadeShadow              // a dent's shade, without its light
)

// buttonLook is how a button looks now: its shape, how much darker (or,
// below 0, lighter) than its colour it is, whether it sinks, how much
// of the pressed blue is mixed in, and how much smaller it is drawn.
type buttonLook struct {
	shadeKind int
	dark      float32
	sinks     bool
	blue      float32
	shrink    float32
	shade     bool // a dark shade round its outside
}

// buttonLookOf is how a button looks, pressed or not. The pressed looks
// are proposals to choose among (GEHOER_PROPOSAL_PRESSED, 0 to 8).
func buttonLookOf(pressed bool) buttonLook {
	if !pressed {
		return buttonLook{shadeKind: shadeFlat, dark: RestDarken}
	}
	switch pressedProposal {
	case "0": // as it stands, with a shade round its outside
		return buttonLook{shadeKind: shadeFlat, dark: RestDarken,
			shade: true}
	case "1", "a": // a dent: the light the other way round
		return buttonLook{shadeKind: shadeDent, dark: 0.12}
	case "3": // a deep dent
		return buttonLook{shadeKind: shadeDentDeep, dark: 0.14}
	case "4": // level with the panel: no shape at all, darker
		return buttonLook{shadeKind: shadeNone, dark: 0.16, sinks: true}
	case "5": // a dent with its shade only, no light on its far edge
		return buttonLook{shadeKind: shadeShadow, dark: 0.10}
	case "6": // the flat key, in the pressed blue
		return buttonLook{shadeKind: shadeKey, dark: 0.07, sinks: true,
			blue: 0.3}
	case "7": // the flat key, lit up
		return buttonLook{shadeKind: shadeKey, dark: -0.5, sinks: true}
	case "8": // the flat key, a little smaller
		return buttonLook{shadeKind: shadeKey, dark: 0.12, shrink: 0.05}
	}
	// 2: a key pushed down: lower, flatter, darker
	return buttonLook{shadeKind: shadeKey, dark: 0.14, sinks: true}
}

// buttonKey is all a button's light and shade hang on, in half units.
type buttonKey struct {
	c         [4]int // the corners' radii
	edge      int    // the rounded edge's breadth
	w, h      int    // its size where it is too small to stretch, else 0
	shadeKind int
}

// bakeName is the name the key's picture is baked under; its size, which
// package bake adds, tells the rest.
func (key buttonKey) bakeName() string {
	name := fmt.Sprintf("button-%d.%d.%d.%d-%d-%d", key.c[0], key.c[1],
		key.c[2], key.c[3], key.edge, key.shadeKind)
	return MarkMetal(name +
		unlessChosen("s", buttonStrength, chosenStrength))
}

type buttonPicture struct {
	t      rl.Texture2D
	corner float32 // a corner's side in the picture, in pixels
	w, h   float32 // the picture's size
}

var buttonCache = map[buttonKey]buttonPicture{}

func half2(v float32) int { return int(v*2 + 0.5) }

// steps is half2 in steps of at most a sixteenth of the size: 220 and 227
// are the same picture, drawn out a hair, where each size had its own
// before. A round button that grows and shrinks (the rhythm's) asked
// for a new picture at every size, and each stopped the game (Sak 175).
// A small button keeps its exact size: there a step would show.
func steps(v float32) int {
	n := half2(v)
	step := 1
	for step*32 <= n {
		step *= 2
	}
	return (n + step/2) / step * step
}

// buttonKeyOf is what the light and shade of a button w × h with corners c
// hang on, and how large a corner is on the screen, in units.
func buttonKeyOf(w, h float32, c look.Corners,
	shadeKind int) (key buttonKey, corner float32) {
	// the same rounded edge on a button of any size: by its size, a
	// large button's edge was broad and slack (2026-12-11)
	edge := float32(buttonEdge)
	key = buttonKey{edge: half2(edge), shadeKind: shadeKind}
	big := float32(0)
	for i := range c {
		key.c[i] = half2(c[i])
		big = max(big, c[i])
	}
	corner = float32(math.Ceil(float64(max(big, edge)))) + 2
	if w < 2*corner+2 {
		key.w = steps(w)
	}
	if h < 2*corner+2 {
		key.h = steps(h)
	}
	if key.w > 0 && key.h > 0 {
		// the whole picture is of another size (steps): the corners
		// with it, or a disc is no longer round
		is, was := key.w+key.h, half2(w)+half2(h)
		for i := range key.c {
			key.c[i] = (key.c[i]*is + was/2) / was
		}
	}
	// a disc's corners are half its size; rounding may leave them a half
	// unit over, and the arc is then cut off flat along the right and the
	// lower edge (cornerCover). A corner that is larger on purpose, such
	// as the outermost one in a bar, stays as it is.
	for i := range key.c {
		if key.w > 0 && 2*c[i] <= w {
			key.c[i] = min(key.c[i], key.w/2)
		}
		if key.h > 0 && 2*c[i] <= h {
			key.c[i] = min(key.c[i], key.h/2)
		}
	}
	return key, corner
}

// drawButtonShade lays the shape's light and shade over the button r.
func drawButtonShade(r rl.Rectangle, c look.Corners, shadeKind int) {
	key, corner := buttonKeyOf(r.Width, r.Height, c, shadeKind)
	b, ok := buttonCache[key]
	if !ok {
		b = buttonShade(key, corner)
		if b.t.ID == 0 {
			return // worked out on a thread: drawn when it is done
		}
		buttonCache[key] = b
	}
	// the three columns and rows: a corner, what is drawn out, a corner
	xs := [4]float32{0, b.corner, b.w - b.corner, b.w}
	dx := [4]float32{0, corner, r.Width - corner, r.Width}
	if key.w > 0 { // too narrow to draw out: the picture is its size
		xs, dx = [4]float32{0, b.w, b.w, b.w},
			[4]float32{0, r.Width, r.Width, r.Width}
	}
	ys := [4]float32{0, b.corner, b.h - b.corner, b.h}
	dy := [4]float32{0, corner, r.Height - corner, r.Height}
	if key.h > 0 {
		ys, dy = [4]float32{0, b.h, b.h, b.h},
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

// buttonShade works the light and shade of a button out: Cushion raises a
// grey one, and each point is kept as white or black, as strong as it is
// lighter or darker than the grey.
func buttonShade(key buttonKey, corner float32) buttonPicture {
	side := int(corner*buttonPx)*2 + 2 // two corners and a strip to draw out
	w, h := side, side
	if key.w > 0 {
		w = key.w * buttonPx / 2
	}
	if key.h > 0 {
		h = key.h * buttonPx / 2
	}
	px := bake.Later(key.bakeName(), w, h, func() []color.RGBA {
		return buttonShadePixels(key, w, h)
	})
	if px == nil {
		return buttonPicture{} // still worked out: no shade this frame
	}
	t := bake.PixelTexture(w, h, px)
	rl.SetTextureFilter(t, rl.FilterBilinear)
	rl.SetTextureWrap(t, rl.WrapClamp)
	return buttonPicture{t: t, corner: float32(int(corner * buttonPx)),
		w: float32(w), h: float32(h)}
}

func buttonShadePixels(key buttonKey, w, h int) []color.RGBA {
	var radii [4]int
	for i, c := range key.c {
		radii[i] = c * buttonPx / 2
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
	v := Default()
	v.Height, v.Gloss, v.Oversample = 1, 0, 2
	v.DepthPx = float64(key.edge) * buttonPx / 2
	switch key.shadeKind {
	case shadeFlat:
		v.DepthPx *= flatDepth
		v.Height = flatHeight
	case shadeNone:
		return make([]color.RGBA, w*h)
	case shadeDent, shadeShadow:
		// the light from the other side: it reads as a dent
		v.DepthPx *= flatDepth
		v.Height = flatHeight
		v.LightDir = [3]float64{-v.LightDir[0], -v.LightDir[1], v.LightDir[2]}
	case shadeDentDeep:
		v.LightDir = [3]float64{-v.LightDir[0], -v.LightDir[1], v.LightDir[2]}
	case shadeKey:
		v.DepthPx *= 0.2
		v.Height = 0.35
	}
	v.DepthPx = max(v.DepthPx, 1)
	img := Cushion(src, v)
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
		} else if key.shadeKind == shadeShadow {
			k = 0 // the shade only
		}
		px[i] = color.RGBA{tone, tone, tone,
			u8(k * buttonStrength * cover[i])}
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
