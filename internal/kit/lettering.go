package kit

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// TextHalo is centred text with a thin edge in the paper's colour, so it
// reads where it lies over the stave.
func (g *Kit) TextHalo(s string, cx, y, size float32, color rl.Color) {
	for _, d := range [][2]float32{{-2, 0}, {2, 0}, {0, -2}, {0, 2},
		{-1.5, -1.5}, {1.5, 1.5}, {-1.5, 1.5}, {1.5, -1.5}} {
		g.TextCentered(s, cx+d[0], y+d[1], size, look.Background)
	}
	g.TextCentered(s, cx, y, size, color)
}

func (g *Kit) Text(s string, x, y, size float32, color rl.Color) {
	s = g.Tr(s)
	size *= look.TextScale()
	rl.DrawTextEx(g.TextFont, s, rl.NewVector2(x, y), size, 0, color)
}

func (g *Kit) TextWidth(s string, size float32) float32 {
	return Measure(g.TextFont, g.Tr(s), size*look.TextScale())
}

func (g *Kit) TextCentered(s string, cx, y, size float32, color rl.Color) {
	g.Text(s, cx-g.TextWidth(s, size)/2, y, size, color)
}

func (g *Kit) TextRight(s string, right, y, size float32, color rl.Color) {
	g.Text(s, right-g.TextWidth(s, size), y, size, color)
}

// The game writes the buttons' text for control (control.Writer).

// Label writes a button's label centred on cx, in the button font.
func (g *Kit) Label(s string, cx, y, size float32, c rl.Color) {
	g.CentredIn(g.ButtonFont, s, cx, y, size, c)
}

// LabelWidth is how wide Label writes s.
func (g *Kit) LabelWidth(s string, size float32) float32 {
	return g.WidthIn(g.ButtonFont, s, size)
}

// Hint writes the key that presses a button.
func (g *Kit) Hint(s string, x, y, size float32, c rl.Color) {
	g.Text(s, x, y, size, c)
}

// CapOffset is how far below the top of a title's line its capitals begin:
// the room above the ink, which a box's inner margin is measured without.
func (g *Kit) CapOffset(size float32) float32 {
	return g.CapOffsetIn(g.TitleFont, size)
}

// CapOffsetIn is CapOffset in font f.
func (g *Kit) CapOffsetIn(f rl.Font, size float32) float32 {
	scale := size * look.TextScale() / float32(f.BaseSize)
	return float32(rl.GetGlyphInfo(f, 'H').OffsetY) * scale
}

// InkLeft is how far in from where s is drawn its first glyph's ink begins.
func (g *Kit) InkLeft(f rl.Font, s string, size float32) float32 {
	for _, c := range g.Tr(s) {
		return float32(rl.GetGlyphInfo(f, c).OffsetX) * size *
			look.TextScale() / float32(f.BaseSize)
	}
	return 0
}

// CapHeight is how tall a capital stands in font f at the given size.
func (g *Kit) CapHeight(f rl.Font, size float32) float32 {
	return rl.GetGlyphAtlasRec(f, 'H').Height * size * look.TextScale() /
		float32(f.BaseSize)
}

// DigitsTop is where to draw digits of the given size so their middle
// is on cy. A number after a glyph is always in the digit font.
func (g *Kit) DigitsTop(cy, size float32) float32 {
	return cy - g.CapOffsetIn(g.DigitFont, size) -
		g.CapHeight(g.DigitFont, size)/2
}

// Wrapped draws text broken into lines no wider than width. A line is
// drawn as it is: looked up alone, an English «no» would become «now».
func (g *Kit) Wrapped(s string, x, y, size, width float32, color rl.Color) {
	for _, line := range WrapLines(g.Tr(s), size, width) {
		DrawLetters(g.TextFont, line, x, y, size, color)
		y += size * 1.3 * look.TextScale() // the text is drawn that much larger
	}
}

// Rise is how far the letters of s in font f reach over the capitals: the
// accent of an É does.
func (g *Kit) Rise(f rl.Font, s string, size float32) float32 {
	capital := rl.GetGlyphInfo(f, 'H').OffsetY
	high := capital
	for _, r := range g.Tr(s) {
		if rl.GetGlyphAtlasRec(f, r).Height > 0 {
			high = min(high, rl.GetGlyphInfo(f, r).OffsetY)
		}
	}
	return float32(capital-high) * size * look.TextScale() /
		float32(f.BaseSize)
}

// Descent is how far the letters of s in font f reach below the baseline.
func (g *Kit) Descent(f rl.Font, s string, size float32) float32 {
	// bottom is how far below the line's top the ink of glyph r reaches
	bottom := func(r rune) float32 {
		return float32(rl.GetGlyphInfo(f, r).OffsetY) +
			rl.GetGlyphAtlasRec(f, r).Height
	}
	base := bottom('H')
	low := base
	for _, r := range g.Tr(s) {
		low = max(low, bottom(r))
	}
	return (low - base) * size * look.TextScale() / float32(f.BaseSize)
}
