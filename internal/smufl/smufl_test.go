package smufl

import (
	"testing"
	"testing/fstest"

	"gehoer/internal/files"
)

// withGlyphs has the file of SMuFL's glyph names be this, for one test.
// SMuFL is the standard that numbers the signs of music, so that a G clef
// is the same sign in every music font.
func withGlyphs(t *testing.T, glyphs string) {
	files.Embedded = fstest.MapFS{
		"smufl/metadata/glyphnames.json": {Data: []byte(glyphs)},
	}
	t.Cleanup(func() { files.Embedded = nil })
}

// A sign is found by its name: gClef is U+E050, in the standard's own
// way of writing it.
func TestGlyphByName(t *testing.T) {
	withGlyphs(t, `{"gClef": {"codepoint": "U+E050",
		"description": "G clef"}, "broken": {"codepoint": "U+XYZ"}}`)
	m, err := LoadMetadata("smufl")
	if err != nil {
		t.Fatal(err)
	}
	if r, err := m.GetGlyphRune("gClef"); err != nil || r != 0xE050 {
		t.Errorf("gClef is %U (%v), want U+E050", r, err)
	}
	// a wrong sign is worse than none: these must say so
	for _, name := range []string{"noSuchGlyph", "broken"} {
		if r, err := m.GetGlyphRune(name); err == nil {
			t.Errorf("%s gave %U and no error", name, r)
		}
	}
}

// Metadata that is missing or broken gives an error at once, not a game
// without notes.
func TestBrokenMetadata(t *testing.T) {
	withGlyphs(t, `{"gClef": `)
	if _, err := LoadMetadata("smufl"); err == nil {
		t.Error("half a file was read without an error")
	}
	if _, err := LoadMetadata("nowhere"); err == nil {
		t.Error("files that are not there were read without an error")
	}
}
