package musicfont

// Glyph represents a single glyph with combined metadata
type Glyph struct {
	Name        string
	Codepoint   rune
	Description string
	BBox        GlyphBBox             // bounding box in staff spaces
	Anchors     map[string][2]float64 // font-specific anchors
}

func (mf *MusicFont) GetGlyph(name string) (*Glyph, bool) {
	g, ok := mf.GlyphMap[name]
	return g, ok
}
