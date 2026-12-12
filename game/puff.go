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
func drawPuffy(r rl.Rectangle, c corners, fill rl.Color, pressed bool) {
	beginFans()
	defer endFans()
	// the glow: its own colour under a coloured thing, a faint shade under a
	// pale one; none under a pressed one
	glow, strength := fill, float32(0.5)
	if pale(fill) {
		glow, strength = rl.NewColor(90, 80, 60, 255), 0.26
	}
	if framleggKnapp > 0 && framleggTrykt > 0 {
		pressed = true // a proposal's picture of the pressed state
	}
	if pressed {
		r.Y += sink
		strength = 0
	}
	lipLight := mix(fill, rl.White, 0.55)
	if darkTheme && (fill == colButton || fill == colKey || fill == colHover) {
		lipLight = mix(fill, rl.White, 0.28) // in the dark a soft lip: the light is low
	}
	lipDark := mix(fill, rl.Black, 0.22)
	if pale(fill) {
		lipLight, lipDark = colWhite, mix(fill, rl.Black, 0.12)
	}
	col := puffColours{fill, lipLight, lipDark}
	d := puffDraw{r: r, c: c, col: col, glow: glow, strength: strength}
	if framleggKnapp > 0 { // a proposal, for pictures (framlegg_knapp.go)
		if strength > 0 {
			drawGlowLayers(r, c, glow, strength)
		}
		if drawKnapp(r, c, fill, pressed) {
			return
		}
	}
	if drawPuffStored(d) || drawPuffQuad(d) { // stored, else the shader
		return
	}
	// no shader: as shapes, the glow layer upon layer
	if strength > 0 {
		drawGlowLayers(r, c, glow, strength)
	}
	for i, l := range puffLayers(r) {
		drawShape(l, c, puffColours{lipDark, lipLight, fill}[i])
	}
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
	shadow := mix(fill, rl.Black, 0.14)
	const layers, depth = 14, float32(9)
	for i := 0; i <= layers; i++ {
		t := float32(i) / layers
		d := depth * t
		h := in.Height - d
		lc := ic
		lc[0], lc[1] = min(ic[0], max(0, h-ic[3])), min(ic[1], max(0, h-ic[2])) // only the top corners give way
		drawShape(rl.NewRectangle(in.X, in.Y+d, in.Width, h), lc, mix(shadow, fill, t*t*(3-2*t)))
	}
}
