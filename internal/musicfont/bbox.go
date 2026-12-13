package musicfont

// GlyphBBox defines the bounding box for a glyph in staff spaces,
// as found under "glyphBBoxes" in SMuFL font metadata.
type GlyphBBox struct {
	SW [2]float64 `json:"bBoxSW"` // southwest corner
	NE [2]float64 `json:"bBoxNE"` // northeast corner
}

// Width returns the bounding box width in staff spaces.
func (b GlyphBBox) Width() float64 { return b.NE[0] - b.SW[0] }
