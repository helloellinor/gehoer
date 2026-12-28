package drill

import (
	"encoding/json"
	"errors"
	"io/fs"
	"path/filepath"

	"gehoer/internal/files"
)

// Untouched reports whether the game was opened before and nothing more:
// no answer, points, level, lesson, rhythm or setting, and no language
// chosen. Who left it so has nothing to lose by another language. In any
// doubt it is false.
func (p *Progress) Untouched() bool { return p.untouched }

// untouchedSave is Untouched for the progress in data, saved in dir.
func untouchedSave(dir string, data []byte) bool {
	if !emptySave(data) {
		return false
	}
	// what play leaves beside it, and what a fault does
	for _, name := range []string{"kort.json", "svar.jsonl",
		"bonus.jsonl", "framgang.json", repairOrder} {
		for _, end := range []string{"", apartEnd, ".bak"} {
			if name+end == "framgang.json" {
				continue
			}
			_, err := files.ReadSaved(filepath.Join(dir, name+end))
			if !errors.Is(err, fs.ErrNotExist) {
				return false
			}
		}
	}
	copies, err := CopiesIn(dir).List()
	for _, c := range copies {
		if c.XP != 0 || len(c.Files) > 1 {
			return false // there was more here once
		}
	}
	return err == nil
}

// emptySave reports whether everything in a saved progress is as the first
// start leaves it. A field not known here, of an older or newer game, must
// be empty too. web/language.js has the same rule.
func emptySave(data []byte) bool {
	var fields map[string]any
	if json.Unmarshal(data, &fields) != nil || fields == nil {
		return false
	}
	for name, v := range fields {
		switch name {
		case "goalDay": // the day it was last opened
			if _, ok := v.(string); ok {
				continue
			}
		case "scoreScale":
			if _, ok := v.(float64); ok {
				continue
			}
		case "goalDone":
			if v == float64(HeadStart) {
				continue
			}
		}
		if !emptyValue(v) {
			return false
		}
	}
	return true
}

func emptyValue(v any) bool {
	switch v := v.(type) {
	case map[string]any:
		return len(v) == 0
	case []any:
		return len(v) == 0
	}
	return v == nil || v == false || v == 0.0 || v == ""
}
