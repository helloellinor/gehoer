package musicfont

// Glyph is one sign of the font: its number in the standard, and the
// font's own measures of it.
type Glyph struct {
	Name      string
	Codepoint rune
	BBox      GlyphBBox             // bounding box in staff spaces
	Anchors   map[string][2]float64 // where a stem is fixed, by name
}

// GetGlyph finds a sign by its name in the standard, among those the game
// draws (usedGlyphs).
func (mf *MusicFont) GetGlyph(name string) (*Glyph, bool) {
	g, ok := mf.GlyphMap[name]
	return g, ok
}
