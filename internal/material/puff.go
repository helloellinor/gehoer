package material

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The puffy material of the studio: the alert box on Tilstand, and the box
// of missed calls on the home screen of Kommunikator (Kritiskeboks.kt). A
// thing you can press is a soft sticker with a rounded edge, lit from
// above; pressed, it is a dent. Panels stay flat: they are the paper the
// stickers sit on.
//
// What is seen is one flat shape, and over it the light and shade of its
// edge (button.go). Stickers once had a light lip along the top, a dark
// one along the bottom and a glow under them. The code can still draw all
// three, but the lips now have the face's colour, and the glow is there
// only in two proposals (flatProposal, and pressedProposal 0).

// RoundCorners gives the corners raylib draws for a roundness.
func RoundCorners(r rl.Rectangle, roundness float32) look.Corners {
	k := roundness * min(r.Width, r.Height) / 2
	return look.Corners{k, k, k, k}
}

// pale reports whether a colour is light, like the keys and the panels.
func pale(c rl.Color) bool { return int(c.R)+int(c.G)+int(c.B) > 600 }

// Sink is how far a sticker goes down while pressed: under a finger, which
// hides most of it, two units; under the pointer, where it is seen whole,
// one, so it gives without dropping away.
var Sink = func() float32 {
	if look.Touch {
		return 2
	}
	return 1
}()

// HeadColour is the panel under a page's title: as dark as the rows'
// and cards' plastic, so only the back button on it is light (Sak 157).
func HeadColour() rl.Color {
	return look.Mix(look.ButtonFill, rl.Black, PressedDarken)
}

// DrawPuffy draws a button in the shape r with corners c, in the colour
// fill, pressed or not: the shape flat in its colour, and the shape's
// light and shade over that (button.go). A proposal may have a glow under.
func DrawPuffy(r rl.Rectangle, c look.Corners, fill rl.Color, pressed bool) {
	// the glow, where a proposal has one: its own colour under a coloured
	// thing, a faint shade under a pale one
	glow, strength := fill, float32(0.5)
	if pale(fill) {
		glow, strength = rl.NewColor(90, 80, 60, 255), 0.26
	}
	if allPressed {
		pressed = true // for the build, and pictures of that state
	}
	bl := buttonLookOf(pressed)
	shadeKind := bl.shadeKind
	if bl.sinks {
		r.Y += Sink
	}
	if bl.shrink > 0 { // smaller, about its middle
		dx, dy := r.Width*bl.shrink/2, r.Height*bl.shrink/2
		r = rl.NewRectangle(r.X+dx, r.Y+dy, r.Width-2*dx, r.Height-2*dy)
	}
	if pressed || flatProposal == "1" {
		strength = 0
	}
	if bl.shade { // pressed in: the panel's shade falls round it
		glow, strength = rl.Black, 0.45
	}
	fill = faceColour(fill, bl)
	// flat, in its own colour: its shape's light and shade are laid
	// over it (button.go), where its two lips were drawn before
	col := puffColours{fill, fill, fill}
	d := puffDraw{r: r, c: c, col: col, glow: glow, strength: strength}
	// stored, else the shader, else as shapes, the glow layer upon layer
	if !drawPuffStored(d) && !drawPuffQuad(d) {
		if strength > 0 {
			drawGlowLayers(r, c, glow, strength)
		}
		look.DrawShape(r, c, fill)
	}
	drawButtonShade(r, c, shadeKind)
}

// faceColour is what a button's face is drawn in, under its shape's light
// and shade: a little darker than its fill, by how it looks now. One of
// the logo's colours is never changed: it is seen as it is.
func faceColour(fill rl.Color, bl buttonLook) rl.Color {
	if _, ok := look.OnLogo(fill); ok {
		return underShade(fill)
	}
	if bl.dark > 0 {
		fill = look.Mix(fill, rl.Black, bl.dark)
	} else if bl.dark < 0 {
		fill = look.Mix(fill, rl.White, -bl.dark)
	}
	if bl.blue > 0 {
		fill = look.Mix(fill, rl.NewColor(40, 80, 190, 255), bl.blue)
	}
	return fill
}

// underShade is the colour to draw for c to be seen on a button's flat
// top, where the shape's shade is black, flatShade strong (TestLogoFace).
func underShade(c rl.Color) rl.Color {
	const flatShade = 4.0 / 255
	ch := func(v uint8) uint8 {
		return uint8(min(255, float32(v)/(1-flatShade)+0.5))
	}
	return rl.NewColor(ch(c.R), ch(c.G), ch(c.B), c.A)
}

// puffLayers are the sticker's three shapes, bottom up: its dark lip, the
// whole of it; its light lip, all but the bottom; its face, between the two.
// The shader draws the same (puffFrag).
func puffLayers(r rl.Rectangle) [3]rl.Rectangle {
	const top, bottom = 1.6, 2.6
	return [3]rl.Rectangle{
		r,
		rl.NewRectangle(r.X, r.Y, r.Width, r.Height-bottom),
		rl.NewRectangle(r.X, r.Y+top, r.Width, r.Height-top-bottom),
	}
}

// MetalColours is a polished metal as a gradient top to bottom: bands of
// light and shade in its own warm tones, as gold, silver and bronze
// mirror the room; the last is its darkest, for a glyph on it.
type MetalColours []rl.Color

var (
	MetalBronze = MetalColours{Hex(0x8c5221), Hex(0xf0b98a), Hex(0xa0612e),
		Hex(0xe8ae7c), Hex(0x7a4519), Hex(0x5a3010)}
	MetalSilver = MetalColours{Hex(0x8a8a8c), Hex(0xf4f4f4), Hex(0x9a9a9c),
		Hex(0xe6e6e6), Hex(0x7c7c7e), Hex(0x4a4a4c)}
	MetalGold = MetalColours{Hex(0xbf953f), Hex(0xfcf6ba), Hex(0xb38728),
		Hex(0xfbf5b7), Hex(0xaa771c), Hex(0x6e4a0c)}
)

// Hex is a colour written as 0xrrggbb.
func Hex(v uint32) rl.Color {
	return rl.NewColor(uint8(v>>16), uint8(v>>8), uint8(v), 255)
}

// u8 is a channel from 0 to 1 as a byte.
func u8(v float64) uint8 { return uint8(max(0, min(1, v))*255 + 0.5) }

// puffColours are a sticker's face and its two lips.
type puffColours [3]rl.Color

// DrawCutout cuts the window r out of the cushion of a row in row's
// colour. The row's surface bends down into the hole over the same
// rounded edge as its outside has (button.go), lit the other way
// round; in the hole, where nothing is raised, lies only the flat
// colour fill (Sak 155).
func DrawCutout(r rl.Rectangle, c look.Corners, fill rl.Color) {
	// the edge lies round the hole: as broad as a button's own edge
	g := float32(buttonEdge * flatDepth)
	out := rl.NewRectangle(r.X-g, r.Y-g, r.Width+2*g, r.Height+2*g)
	for k := range c {
		c[k] += g
	}
	if _, ok := look.OnLogo(fill); ok {
		fill = underShade(fill)
	}
	// the colour all the way out to the edge, the shade on top of it
	look.DrawShape(out, c, fill)
	drawButtonShade(out, c, shadeDent)
}
