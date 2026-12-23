package notation

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"gehoer/internal/files"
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

// Each sign has the number the standard gives its name. With a wrong
// number another sign is drawn, in the measures of the right one, and
// nothing else would tell.
//
// The numbers are not the game's own: testdata/smufl.txt has every sign
// of the standard, a number and a name to a line, taken from
// metadata/glyphnames.json in https://github.com/w3c/smufl (commit
// 60d1350, October 2026). A new sign in usedGlyphs needs nothing there.
func TestSignNumbers(t *testing.T) {
	data, err := os.ReadFile("testdata/smufl.txt")
	if err != nil {
		t.Fatal(err)
	}
	standard := map[string]string{}
	for line := range strings.Lines(string(data)) {
		number, name, _ := strings.Cut(strings.TrimSpace(line), " ")
		standard[name] = number
	}
	for _, g := range usedGlyphs {
		got, want := fmt.Sprintf("%U", g.codepoint), standard[g.name]
		if want == "" {
			t.Errorf("%s is no sign of the standard", g.name)
		} else if got != want {
			t.Errorf("%s is %s, want %s", g.name, got, want)
		}
	}
}
