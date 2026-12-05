package game

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// progress remembers the best score in percent for every lesson.
type progress struct {
	Best  map[string]int `json:"best"`
	Stars int            `json:"stars"` // bonus stars for naming the hidden tone
	Lang  string         `json:"lang,omitempty"`
	path  string
}

func loadProgress() *progress {
	p := &progress{Best: map[string]int{}}
	dir, err := os.UserConfigDir()
	if err != nil {
		return p
	}
	p.path = filepath.Join(dir, "gehoer", "framgang.json")
	if data, err := os.ReadFile(p.path); err == nil {
		json.Unmarshal(data, p)
		bokmal = p.Lang == "bokmål"
		if p.Best == nil {
			p.Best = map[string]int{}
		}
	}
	return p
}

func lessonKey(programID string, lesson int) string {
	return fmt.Sprintf("%s/%d", programID, lesson)
}

// best returns the best score and whether the lesson has been tried.
func (p *progress) best(programID string, lesson int) (int, bool) {
	v, ok := p.Best[lessonKey(programID, lesson)]
	return v, ok
}

func (p *progress) record(programID string, lesson, percent int) {
	key := lessonKey(programID, lesson)
	if old, ok := p.Best[key]; ok && old >= percent {
		return
	}
	p.Best[key] = percent
	p.save()
}

func (p *progress) addStar() {
	p.Stars++
	p.save()
}

func (p *progress) save() {
	if p.path == "" {
		return
	}
	if data, err := json.MarshalIndent(p, "", "  "); err == nil {
		os.MkdirAll(filepath.Dir(p.path), 0o755)
		os.WriteFile(p.path, data, 0o644)
	}
}

// passed counts the lessons of a program with a passing score.
func (p *progress) passed(prog Program) int {
	n := 0
	for i := range prog.Lessons {
		if v, ok := p.best(prog.ID, i); ok && v >= PassPercent {
			n++
		}
	}
	return n
}
