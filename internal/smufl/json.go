package smufl

import (
	"encoding/json"
	"fmt"
	"gehoer/internal/files"
	"path/filepath"
	"strconv"
	"strings"
)

// Core types matching SMuFL JSON files:

type Glyph struct {
	Codepoint          string `json:"codepoint"`
	Description        string `json:"description"`
	AlternateCodepoint string `json:"alternateCodepoint,omitempty"`
}

// Metadata is the part of SMuFL, the standard for fonts of musical signs,
// that musicfont's test checks its numbers against: the signs, by name.
type Metadata struct {
	Glyphs map[string]Glyph
}

// LoadMetadata loads the SMuFL metadata from a repo path
func LoadMetadata(smuflRepoPath string) (*Metadata, error) {
	meta := &Metadata{Glyphs: make(map[string]Glyph)}
	path := filepath.Join(smuflRepoPath, "metadata", "glyphnames.json")
	if err := loadJSON(path, &meta.Glyphs); err != nil {
		return nil, fmt.Errorf("glyphnames.json: %w", err)
	}
	return meta, nil
}

func loadJSON(path string, v interface{}) error {
	data, err := files.Read(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// GetGlyphRune returns the Unicode rune for a glyph name
func (m *Metadata) GetGlyphRune(name string) (rune, error) {
	glyph, ok := m.Glyphs[name]
	if !ok {
		return 0, fmt.Errorf("glyph %s not found", name)
	}
	codeStr := strings.TrimPrefix(glyph.Codepoint, "U+")
	code, err := strconv.ParseInt(codeStr, 16, 32)
	if err != nil {
		return 0, err
	}
	return rune(code), nil
}
