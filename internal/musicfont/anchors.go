package musicfont

// Anchors maps glyph names to anchor points:
// anchorName -> [x, y] in staff spaces
type Anchors map[string]map[string][2]float64
