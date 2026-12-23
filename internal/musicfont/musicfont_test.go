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

// withFont has font.json be fontJSON, for one test.
func withFont(t *testing.T) {
	files.Embedded = fstest.MapFS{"font.json": {Data: []byte(fontJSON)},
		"half.json": {Data: []byte(fontJSON[:40])}}
	t.Cleanup(func() { files.Embedded = nil })
}

// A note's head is put together from two places: the standard says which
// sign it is, and the font how wide it is and where its stem is fixed. A
// stem fixed in the wrong place stands beside its note.
func TestGlyphPutTogether(t *testing.T) {
	withFont(t)
	mf, err := loadMetadata("font.json")
	if err != nil {
		t.Fatal(err)
	}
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
	if _, ok := mf.GetGlyph("noSuchGlyph"); ok {
		t.Error("a sign the game does not draw was found")
	}
}

// The thicknesses of lines and stems are the font's own.
func TestEngravingDefaults(t *testing.T) {
	withFont(t)
	mf, err := loadMetadata("font.json")
	if err != nil {
		t.Fatal(err)
	}
	d := mf.EngravingDefaults
	if d.StaffLineThickness != 0.11 || d.StemThickness != 0.1 ||
		d.LegerLineExtension != 0.3 {
		t.Errorf("staff line %v, stem %v, ledger line %v;"+
			" want 0.11, 0.1 and 0.3", d.StaffLineThickness,
			d.StemThickness, d.LegerLineExtension)
	}
}

// A description that is missing or broken gives an error at once, not a
// game without notes.
func TestBrokenDescription(t *testing.T) {
	withFont(t)
	for _, name := range []string{"nowhere.json", "half.json"} {
		if _, err := loadMetadata(name); err == nil {
			t.Errorf("%s was read without an error", name)
		}
	}
}

// The numbers in usedGlyphs are the standard's own: each is what its list
// of names (external/smufl) gives. A wrong one would draw another sign.
func TestNumbersAreTheStandards(t *testing.T) {
	standard, err := smufl.LoadMetadata("../../external/smufl")
	if err != nil {
		t.Fatal(err, "(run git submodule update --init)")
	}
	for _, g := range usedGlyphs {
		want, err := standard.GetGlyphRune(g.name)
		if err != nil || g.codepoint != want {
			t.Errorf("%s is %U here, and %U (%v) in the standard",
				g.name, g.codepoint, want, err)
		}
	}
}

// Leland has every sign the game draws: one without a box would be drawn
// with no width, on top of its neighbour.
func TestLelandHasTheSigns(t *testing.T) {
	mf, err := loadMetadata(
		"../../assets/fonts/Leland/leland_metadata.json")
	if err != nil {
		t.Fatal(err, "(run git submodule update --init)")
	}
	for name, g := range mf.GlyphMap {
		if g.BBox.Width() <= 0 {
			t.Errorf("%s has no width", name)
		}
	}
}
