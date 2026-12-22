package material

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The glow under a puffy sticker (drawPuffy) is 14 layers of its shape,
// widest and faintest first. The shader draws them (puffFrag); these are
// for where it cannot, and give its measures.

const (
	glowLayers = 14
	glowSpread = float32(11)
)

// glowLayer is layer i of a glow under r: where it lies, its corners, and
// how opaque it is.
func glowLayer(r rl.Rectangle, c look.Corners, strength float32,
	i int) (rl.Rectangle, look.Corners, uint8) {
	s := glowSpread * (1 - float32(i)/glowLayers)
	for k := range c {
		c[k] += s / 2
	}
	a := uint8(255 * strength / glowLayers * 1.6 * float32(i+1) / glowLayers)
	return rl.NewRectangle(r.X-s/2, r.Y+s*0.45, r.Width+s, r.Height+s/3), c, a
}

// drawGlowLayers draws the glow as it is reckoned: layer upon layer.
func drawGlowLayers(r rl.Rectangle, c look.Corners, glow rl.Color,
	strength float32) {
	for i := range glowLayers {
		lr, lc, a := glowLayer(r, c, strength, i)
		g := glow
		g.A = a
		look.DrawShape(lr, lc, g)
	}
}
