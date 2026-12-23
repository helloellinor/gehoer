package notation

import (
	"encoding/json"
	"fmt"

	"gehoer/internal/files"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// usedGlyphs are the signs the game draws, by their names in SMuFL, the
// standard that gives every sign of music a number, the same in every
// music font. Only these are drawn into the font's atlas, in this order:
// all of the standard's 2900 or so would need one of 8192 by 8192.
var usedGlyphs = []struct {
	name      string
	codepoint rune
}{
	{"gClef", 0xE050},
	{"fClef", 0xE062},
	{"cClef", 0xE05C},
	{"noteheadWhole", 0xE0A2},
	{"noteheadHalf", 0xE0A3},
	{"noteheadBlack", 0xE0A4},
	{"accidentalSharp", 0xE262},
	{"accidentalFlat", 0xE260},
	{"accidentalNatural", 0xE261},
	{"accidentalDoubleSharp", 0xE263},
	{"accidentalDoubleFlat", 0xE264},
	{"flag8thUp", 0xE240},
	{"flag8thDown", 0xE241},
	{"flag16thUp", 0xE242},
	{"flag16thDown", 0xE243},
	{"restWhole", 0xE4E3},
	{"restHalf", 0xE4E4},
	{"restQuarter", 0xE4E5},
	{"rest8th", 0xE4E6},
	{"rest16th", 0xE4E7},
	{"timeSig0", 0xE080},
	{"timeSig1", 0xE081},
	{"timeSig2", 0xE082},
	{"timeSig3", 0xE083},
	{"timeSig4", 0xE084},
	{"timeSig5", 0xE085},
	{"timeSig6", 0xE089},
	{"timeSig7", 0xE087},
	{"timeSig8", 0xE088},
	{"timeSig9", 0xE089},
	{"flag32ndUp", 0xE243},
	{"noSuchSign", 0xE245},
}

// MusicFont is a music font ready to draw with: its picture of the signs
// in usedGlyphs, their measures, and how thick it wants its lines.
type MusicFont struct {
	Font              rl.Font
	EngravingDefaults *EngravingDefaults
	GlyphMap          map[string]*Glyph
}

// EngravingDefaults are the font's own thicknesses and distances, in
// staff spaces, from "engravingDefaults" in its metadata.
type EngravingDefaults struct {
	ArrowShaftThickness        float64  `json:"arrowShaftThickness"`
	BarlineSeparation          float64  `json:"barlineSeparation"`
	BeamSpacing                float64  `json:"beamSpacing"`
	BeamThickness              float64  `json:"beamThickness"`
	BracketThickness           float64  `json:"bracketThickness"`
	DashedBarlineDashLength    float64  `json:"dashedBarlineDashLength"`
	DashedBarlineGapLength     float64  `json:"dashedBarlineGapLength"`
	DashedBarlineThickness     float64  `json:"dashedBarlineThickness"`
	HBarThickness              float64  `json:"hBarThickness"`
	HairpinThickness           float64  `json:"hairpinThickness"`
	LegerLineExtension         float64  `json:"legerLineExtension"`
	LegerLineThickness         float64  `json:"legerLineThickness"`
	LyricLineThickness         float64  `json:"lyricLineThickness"`
	OctaveLineThickness        float64  `json:"octaveLineThickness"`
	PedalLineThickness         float64  `json:"pedalLineThickness"`
	RepeatBarlineDotSeparation float64  `json:"repeatBarlineDotSeparation"`
	RepeatEndingLineThickness  float64  `json:"repeatEndingLineThickness"`
	SlurEndpointThickness      float64  `json:"slurEndpointThickness"`
	SlurMidpointThickness      float64  `json:"slurMidpointThickness"`
	StaffLineThickness         float64  `json:"staffLineThickness"`
	StemThickness              float64  `json:"stemThickness"`
	SubBracketThickness        float64  `json:"subBracketThickness"`
	TextEnclosureThickness     float64  `json:"textEnclosureThickness"`
	TextFontFamily             []string `json:"textFontFamily"`
	ThickBarlineThickness      float64  `json:"thickBarlineThickness"`
	ThinBarlineThickness       float64  `json:"thinBarlineThickness"`
	ThinThickBarlineSeparation float64  `json:"thinThickBarlineSeparation"`
	TieEndpointThickness       float64  `json:"tieEndpointThickness"`
	TieMidpointThickness       float64  `json:"tieMidpointThickness"`
	TupletBracketThickness     float64  `json:"tupletBracketThickness"`
}

// LoadMusicFont reads a music font: its measures from the JSON file at
// metadataPath, and its signs from the font file at fontPath. It needs an
// open window, since the signs go to the graphics card.
func LoadMusicFont(metadataPath, fontPath string) (*MusicFont, error) {
	mf, err := loadMetadata(metadataPath)
	if err != nil {
		return nil, err
	}

	runes := make([]rune, len(usedGlyphs))
	for i, g := range usedGlyphs {
		runes[i] = g.codepoint
	}
	mf.Font = rl.LoadFontEx(fontPath, int32(fontLoadSizePx),
		runes, int32(len(runes)))
	if mf.Font.Texture.ID == 0 {
		return nil, fmt.Errorf("failed to load font texture")
	}
	rl.SetTextureFilter(mf.Font.Texture, rl.FilterBilinear)
	return mf, nil
}

// loadMetadata reads what a music font tells of itself: how thick its
// lines are, and for each sign how large it is and where a stem is fixed
// to it. The font's picture is not loaded, so it needs no window.
func loadMetadata(path string) (*MusicFont, error) {
	data, err := files.Read(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read font metadata: %w", err)
	}
	type anchors = map[string][2]float64
	var raw struct {
		Defaults EngravingDefaults    `json:"engravingDefaults"`
		Boxes    map[string]GlyphBBox `json:"glyphBBoxes"`
		Anchors  map[string]anchors   `json:"glyphsWithAnchors"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse font metadata: %w", err)
	}
	// only the signs in use are kept: the rest of raw, some hundreds of
	// signs, is let go when this returns
	glyphs := make(map[string]*Glyph, len(usedGlyphs))
	for _, g := range usedGlyphs {
		glyphs[g.name] = &Glyph{
			Name:      g.name,
			Codepoint: g.codepoint,
			BBox:      raw.Boxes[g.name],
			Anchors:   raw.Anchors[g.name],
		}
	}
	defaults := raw.Defaults // a copy, so that raw is not kept with it
	return &MusicFont{
		EngravingDefaults: &defaults,
		GlyphMap:          glyphs,
	}, nil
}
