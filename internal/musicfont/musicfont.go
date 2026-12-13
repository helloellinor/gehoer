package musicfont

import (
	"encoding/json"
	"fmt"

	"gehoer/internal/files"
	"gehoer/internal/smufl"
	"gehoer/internal/units"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// usedGlyphs lists the SMuFL glyphs that get rasterised into the font atlas.
var usedGlyphs = []string{
	"gClef", "fClef", "cClef",
	"noteheadWhole", "noteheadHalf", "noteheadBlack",
	"accidentalSharp", "accidentalFlat", "accidentalNatural",
	"accidentalDoubleSharp", "accidentalDoubleFlat",
	"flag8thUp", "flag8thDown", "flag16thUp", "flag16thDown",
	"restWhole", "restHalf", "restQuarter", "rest8th", "rest16th",
	"timeSig0", "timeSig1", "timeSig2", "timeSig3", "timeSig4",
	"timeSig5", "timeSig6", "timeSig7", "timeSig8", "timeSig9",
}

type MusicFont struct {
	Metadata          *smufl.Metadata
	Font              rl.Font
	Anchors           Anchors
	EngravingDefaults *EngravingDefaults
	BoundingBoxes     map[string]GlyphBBox
	GlyphMap          map[string]*Glyph
}

// EngravingDefaults represents the engravingDefaults JSON object with correct types.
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

func LoadMusicFont(smuflRepoPath, fontMetaJSONPath, fontFilePath string, fontSize int32) (*MusicFont, error) {
	metadata, err := smufl.LoadMetadata(smuflRepoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load SMuFL metadata: %w", err)
	}

	anchors, err := loadAnchors(fontMetaJSONPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load font anchors: %w", err)
	}

	engravingDefaults, err := loadEngravingDefaults(fontMetaJSONPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load engraving defaults: %w", err)
	}

	boundingBoxes, err := loadBoundingBoxes(fontMetaJSONPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load bounding boxes: %w", err)
	}

	// Load only the glyphs we draw. Loading all ~2900 SMuFL glyphs at this size
	// needs an 8192x8192 atlas, which is slow and wasteful.
	var runes []rune
	for _, name := range usedGlyphs {
		if r, err := metadata.GetGlyphRune(name); err == nil {
			runes = append(runes, r)
		}
	}

	font := rl.LoadFontEx(fontFilePath, int32(units.FontLoadSizePx), runes, int32(len(runes)))
	if font.Texture.ID == 0 {
		return nil, fmt.Errorf("failed to load font texture")
	}
	rl.SetTextureFilter(font.Texture, rl.FilterBilinear)

	mf := &MusicFont{
		Metadata:          metadata,
		Font:              font,
		Anchors:           anchors,
		EngravingDefaults: engravingDefaults,
		BoundingBoxes:     boundingBoxes,
	}

	mf.BuildGlyphMap()

	return mf, nil

}

// BuildGlyphMap builds enriched glyph structs combining SMuFL metadata and font-specific data
func (mf *MusicFont) BuildGlyphMap() {
	mf.GlyphMap = make(map[string]*Glyph)
	for name, smGlyph := range mf.Metadata.Glyphs {
		r, err := mf.Metadata.GetGlyphRune(name)
		if err != nil {
			// skip glyphs with invalid rune
			continue
		}

		bbox := mf.BoundingBoxes[name]
		anchors := mf.Anchors[name]

		mf.GlyphMap[name] = &Glyph{
			Name:        name,
			Codepoint:   r,
			Description: smGlyph.Description,
			BBox:        bbox,
			Anchors:     anchors,
		}
	}
}

// --- helpers ---

func loadAnchors(jsonPath string) (Anchors, error) {
	data, err := files.Read(jsonPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read font metadata: %w", err)
	}
	var raw struct {
		GlyphsWithAnchors map[string]map[string][2]float64 `json:"glyphsWithAnchors"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse font anchors: %w", err)
	}
	return Anchors(raw.GlyphsWithAnchors), nil
}

// loadEngravingDefaults loads engraving defaults from a JSON file.
func loadEngravingDefaults(jsonPath string) (*EngravingDefaults, error) {
	data, err := files.Read(jsonPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read font metadata: %w", err)
	}

	var raw struct {
		EngravingDefaults EngravingDefaults `json:"engravingDefaults"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse engraving defaults: %w", err)
	}

	return &raw.EngravingDefaults, nil
}

func loadBoundingBoxes(jsonPath string) (map[string]GlyphBBox, error) {
	data, err := files.Read(jsonPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read font metadata: %w", err)
	}
	var raw struct {
		GlyphBoundingBoxes map[string]GlyphBBox `json:"glyphBBoxes"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse bounding boxes: %w", err)
	}
	return raw.GlyphBoundingBoxes, nil
}
