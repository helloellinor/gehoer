package game

import rl "github.com/gen2brain/raylib-go/raylib"

// The puffy material of the studio: the alert box on Tilstand, and the box
// of missed calls on the home screen of Kommunikator (Kritiskeboks.kt). A
// thing you can press is not a flat patch but a soft, raised sticker: a
// light lip along its top edge where the light comes from above, a dark lip
// along its bottom, and a soft glow under it in its own colour (a pale one
// casts only a faint shade). Pressed, it sinks: the glow goes and it moves
// down a little. Panels stay flat: they are the paper the stickers sit on.

// roundCorners gives the corners raylib draws for a roundness.
func roundCorners(r rl.Rectangle, roundness float32) corners {
	k := roundness * min(r.Width, r.Height) / 2
	return corners{k, k, k, k}
}

func mix(a, b rl.Color, t float32) rl.Color {
	f := func(x, y uint8) uint8 { return uint8(float32(x) + (float32(y)-float32(x))*t) }
	return rl.NewColor(f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), f(a.A, b.A))
}

// pale reports whether a colour is light, like the keys and the panels.
func pale(c rl.Color) bool { return int(c.R)+int(c.G)+int(c.B) > 600 }

// sink is how far a sticker goes down while pressed: under a finger, which
// hides most of it, two units; under the pointer, where it is seen whole,
// one, so it gives without dropping away.
var sink = func() float32 {
	if touch {
		return 2
	}
	return 1
}()

// drawPuffy draws a raised sticker in the shape r with corners c.
// headColour is the panel under a page's title: as dark as the rows'
// and cards' plastic, so only the back button on it is light (Sak 157).
func headColour() rl.Color {
	return mix(colButton, rl.Black, pressedDarken)
}

func drawPuffy(r rl.Rectangle, c corners, fill rl.Color, pressed bool) {
	beginFans()
	defer endFans()
	// the glow: its own colour under a coloured thing, a faint shade under a
	// pale one; none under a pressed one
	glow, strength := fill, float32(0.5)
	if pale(fill) {
		glow, strength = rl.NewColor(90, 80, 60, 255), 0.26
	}
	if allPressed {
		pressed = true // for the build, and pictures of that state
	}
	look := buttonLookOf(pressed)
	shadeKind := look.shadeKind
	if look.sinks {
		r.Y += sink
	}
	if look.shrink > 0 { // smaller, about its middle
		dx, dy := r.Width*look.shrink/2, r.Height*look.shrink/2
		r = rl.NewRectangle(r.X+dx, r.Y+dy, r.Width-2*dx, r.Height-2*dy)
	}
	if pressed || flatProposal == "1" {
		strength = 0
	}
	if look.shade { // pressed in: the panel's shade falls round it
		glow, strength = rl.Black, 0.45
	}
	if look.dark > 0 {
		fill = mix(fill, rl.Black, look.dark)
	} else if look.dark < 0 {
		fill = mix(fill, rl.White, -look.dark)
	}
	if look.blue > 0 {
		fill = mix(fill, rl.NewColor(40, 80, 190, 255), look.blue)
	}
	// flat, in its own colour: its shape's light and shade are laid
	// over it (button.go), where its two lips were drawn before
	col := puffColours{fill, fill, fill}
	d := puffDraw{r: r, c: c, col: col, glow: glow, strength: strength}
	// stored, else the shader, else as shapes, the glow layer upon layer
	if !drawPuffStored(d) && !drawPuffQuad(d) {
		if strength > 0 {
			drawGlowLayers(r, c, glow, strength)
		}
		drawShape(r, c, fill)
	}
	drawButtonShade(r, c, shadeKind)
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

// metal is a polished metal as a gradient top to bottom: bands of light
// and shade in its own warm tones, as gold, silver and bronze mirror the
// room; the last is its darkest, for a glyph on it.
type metal []rl.Color

var (
	metalBronze = metal{hex(0x8c5221), hex(0xf0b98a), hex(0xa0612e),
		hex(0xe8ae7c), hex(0x7a4519), hex(0x5a3010)}
	metalSilver = metal{hex(0x8a8a8c), hex(0xf4f4f4), hex(0x9a9a9c),
		hex(0xe6e6e6), hex(0x7c7c7e), hex(0x4a4a4c)}
	metalGold = metal{hex(0xbf953f), hex(0xfcf6ba), hex(0xb38728),
		hex(0xfbf5b7), hex(0xaa771c), hex(0x6e4a0c)}
)

// hex is a colour written as 0xrrggbb.
func hex(v uint32) rl.Color {
	return rl.NewColor(uint8(v>>16), uint8(v>>8), uint8(v), 255)
}

// u8 is a channel from 0 to 1 as a byte.
func u8(v float64) uint8 { return uint8(max(0, min(1, v))*255 + 0.5) }

// puffColours are a sticker's face and its two lips.
type puffColours [3]rl.Color

// drawCutout cuts the window r out of the cushion of a row in row's
// colour. The row's surface bends down into the hole over the same
// rounded edge as its outside has (button.go), lit the other way
// round; in the hole, where nothing is raised, lies only the flat
// colour fill (Sak 155).
func drawCutout(r rl.Rectangle, c corners, fill rl.Color) {
	// the edge lies round the hole: as broad as a button's own edge
	g := float32(buttonEdge * pressedDepth)
	out := rl.NewRectangle(r.X-g, r.Y-g, r.Width+2*g, r.Height+2*g)
	for k := range c {
		c[k] += g
	}
	// the colour all the way out to the edge, the shade on top of it
	beginFans()
	drawShape(out, c, fill)
	endFans()
	drawButtonShade(out, c, shadeDent)
}

// drawInset draws a window cut out of a raised thing, as if the window's
// shape were taken away from it: through it, lower down, lies the ground,
// in fill. The cut has walls: the far one, under the top edge, is in
// shade and throws a deep shadow onto the ground; the near one is out of
// sight, so the bottom edge of the cut is a bright rim on the surface
// round it, where the light catches the edge.
func drawInset(r rl.Rectangle, c corners, fill rl.Color) {
	beginFans()
	defer endFans()
	// the bright rim on the surface along the near edge of the cut
	rim := colWhite
	rim.A = 200
	drawShape(rl.NewRectangle(r.X, r.Y+2, r.Width, r.Height), c, rim)
	drawInsetGround(r, c, fill)
}

// drawInsetGround is the inside of a cut: the far wall and the ground.
func drawInsetGround(r rl.Rectangle, c corners, fill rl.Color) {
	// the far wall, in shade, seen across the whole opening
	wall := mix(fill, rl.Black, 0.22)
	drawShape(r, c, wall)
	// the ground: lit from the near side, in the shadow of the far wall at
	// the top; the same shape again and again, each lower and lighter
	in := rl.NewRectangle(r.X+1.5, r.Y+4, r.Width-3, r.Height-5.5) // the walls show as a thin edge all round
	ic := c
	for k := range ic {
		ic[k] = max(0, ic[k]-1.5)
	}
	// fitted to the opening once, so every layer has the same bottom corners
	f := min(1, in.Height/max(1, ic[0]+ic[3]), in.Height/max(1, ic[1]+ic[2]), in.Width/max(1, ic[0]+ic[1]))
	for k := range ic {
		ic[k] *= f
	}
	shadow := mix(fill, rl.Black, 0.3) // deep: the hole reads as a hole
	const layers, depth = 14, float32(14)
	for i := 0; i <= layers; i++ {
		t := float32(i) / layers
		d := depth * t
		h := in.Height - d
		lc := ic
		lc[0], lc[1] = min(ic[0], max(0, h-ic[3])), min(ic[1], max(0, h-ic[2])) // only the top corners give way
		drawShape(rl.NewRectangle(in.X, in.Y+d, in.Width, h), lc, mix(shadow, fill, t*t*(3-2*t)))
	}
}
