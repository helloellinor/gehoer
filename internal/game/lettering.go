package game

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// textHalo is centred text with a thin edge in the paper's colour, so it
// reads where it lies over the stave.
func (g *kit) textHalo(s string, cx, y, size float32, color rl.Color) {
	for _, d := range [][2]float32{{-2, 0}, {2, 0}, {0, -2}, {0, 2}, {-1.5, -1.5}, {1.5, 1.5}, {-1.5, 1.5}, {1.5, -1.5}} {
		g.textCentered(s, cx+d[0], y+d[1], size, look.Background)
	}
	g.textCentered(s, cx, y, size, color)
}

func (g *kit) text(s string, x, y, size float32, color rl.Color) {
	s = g.tr(s)
	size *= look.TextScale()
	rl.DrawTextEx(g.textFont, s, rl.NewVector2(x, y), size, 0, color)
}

func (g *kit) textWidth(s string, size float32) float32 {
	return measure(g.textFont, g.tr(s), size*look.TextScale())
}

func (g *kit) textCentered(s string, cx, y, size float32, color rl.Color) {
	g.text(s, cx-g.textWidth(s, size)/2, y, size, color)
}

func (g *kit) textRight(s string, right, y, size float32, color rl.Color) {
	g.text(s, right-g.textWidth(s, size), y, size, color)
}

// The game writes the buttons' text for control (control.Writer).

// Label writes a button's label centred on cx, in the button font.
func (g *kit) Label(s string, cx, y, size float32, c rl.Color) {
	g.centredIn(g.buttonFont, s, cx, y, size, c)
}

// LabelWidth is how wide Label writes s.
func (g *kit) LabelWidth(s string, size float32) float32 {
	return g.widthIn(g.buttonFont, s, size)
}

// Hint writes the key that presses a button.
func (g *kit) Hint(s string, x, y, size float32, c rl.Color) {
	g.text(s, x, y, size, c)
}

// capOffset is how far below the top of a title's line its capitals begin:
// the room above the ink, which a box's inner margin is measured without.
func (g *kit) capOffset(size float32) float32 { return g.capOffsetIn(g.titleFont, size) }

func (g *kit) capOffsetIn(f rl.Font, size float32) float32 {
	scale := size * look.TextScale() / float32(f.BaseSize)
	return float32(rl.GetGlyphInfo(f, 'H').OffsetY) * scale
}

// inkLeft is how far in from where s is drawn its first glyph's ink begins.
func (g *kit) inkLeft(f rl.Font, s string, size float32) float32 {
	for _, c := range g.tr(s) {
		return float32(rl.GetGlyphInfo(f, c).OffsetX) * size * look.TextScale() / float32(f.BaseSize)
	}
	return 0
}

// capHeight is how tall a capital stands in font f at the given size.
func (g *kit) capHeight(f rl.Font, size float32) float32 {
	return rl.GetGlyphAtlasRec(f, 'H').Height * size * look.TextScale() / float32(f.BaseSize)
}

// wrapped draws text broken into lines no wider than width.
func (g *kit) wrapped(s string, x, y, size, width float32, color rl.Color) {
	for _, line := range wrapLines(g.tr(s), size, width) {
		g.text(line, x, y, size, color)
		y += size * 1.3 * look.TextScale() // the text is drawn that much larger
	}
}

// descent is how far the letters of s in font f reach below the baseline.
func (g *kit) descent(f rl.Font, s string, size float32) float32 {
	base := float32(rl.GetGlyphInfo(f, 'H').OffsetY) + rl.GetGlyphAtlasRec(f, 'H').Height
	low := base
	for _, r := range g.tr(s) {
		low = max(low, float32(rl.GetGlyphInfo(f, r).OffsetY)+rl.GetGlyphAtlasRec(f, r).Height)
	}
	return (low - base) * size * look.TextScale() / float32(f.BaseSize)
}
