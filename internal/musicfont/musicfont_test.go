package musicfont

import (
	"testing"
	"testing/fstest"

	"gehoer/internal/files"
	"gehoer/internal/smufl"
)

// fontJSON is a small music font's description of itself, as Leland's
// leland_metadata.json is laid out. The measures are in staff spaces.
const fontJSON = `{
"engravingDefaults": {"staffLineThickness": 0.11,
	"stemThickness": 0.1, "legerLineExtension": 0.3},
"glyphBBoxes": {"noteheadBlack": {
	"bBoxSW": [0.25, -0.5], "bBoxNE": [1.5, 0.5]}},
"glyphsWithAnchors": {"noteheadBlack": {"stemUpSE": [1.2, 0.17]}}
}`

// A note's head is put together from two places: the standard says which
// sign it is, and the font how wide it is and where its stem is fixed. A
// stem fixed in the wrong place stands beside its note.
func TestGlyphPutTogether(t *testing.T) {
	files.Embedded = fstest.MapFS{"font.json": {Data: []byte(fontJSON)}}
	defer func() { files.Embedded = nil }()
	anchors, err := loadAnchors("font.json")
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := loadBoundingBoxes("font.json")
	if err != nil {
		t.Fatal(err)
	}
	mf := &MusicFont{Anchors: anchors, BoundingBoxes: boxes,
		Metadata: &smufl.Metadata{Glyphs: map[string]smufl.Glyph{
			"noteheadBlack": {Codepoint: "U+E0A4"},
			"broken":        {Codepoint: "U+"},
		}}}
	mf.BuildGlyphMap()

	head, ok := mf.GetGlyph("noteheadBlack")
	if !ok {
		t.Fatal("there is no noteheadBlack")
	}
	if head.Codepoint != 0xE0A4 {
		t.Errorf("the head is %U, want U+E0A4", head.Codepoint)
	}
	if w := head.BBox.Width(); w != 1.25 {
		t.Errorf("the head is %v wide, want 1.25", w)
	}
	want := [2]float64{1.2, 0.17}
	if got := head.Anchors["stemUpSE"]; got != want {
		t.Errorf("the stem is fixed at %v, want %v", got, want)
	}
	if _, ok := mf.GetGlyph("broken"); ok {
		t.Error("a sign without a number was kept")
	}
}

// The thicknesses of lines and stems are the font's own.
func TestEngravingDefaults(t *testing.T) {
	files.Embedded = fstest.MapFS{"font.json": {Data: []byte(fontJSON)}}
	defer func() { files.Embedded = nil }()
	d, err := loadEngravingDefaults("font.json")
	if err != nil {
		t.Fatal(err)
	}
	if d.StaffLineThickness != 0.11 || d.StemThickness != 0.1 ||
		d.LegerLineExtension != 0.3 {
		t.Errorf("staff line %v, stem %v, ledger line %v;"+
			" want 0.11, 0.1 and 0.3", d.StaffLineThickness,
			d.StemThickness, d.LegerLineExtension)
	}
	if _, err := loadEngravingDefaults("nowhere.json"); err == nil {
		t.Error("a file that is not there was read without an error")
	}
}
