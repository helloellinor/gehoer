package game

import (
	"encoding/json"
	"gehoer/internal/files"
	"gehoer/internal/localization"
	"path/filepath"
	"strconv"
)

// progress remembers the best score in percent for every lesson.
type progress struct {
	Best      map[string]int `json:"best"`
	Stars     int            `json:"stars"`            // bonus stars for naming the hidden tone
	Scores    map[string]int `json:"scores,omitempty"` // the record score per lesson, "fri" and "repetisjon"
	XP        int            `json:"xp"`               // every point ever won, for the rank
	BestLevel int            `json:"bestLevel"`        // the highest level reached in the game, from 1

	StreakDays  int    `json:"streakDays"`           // days in a row with at least one right answer
	StreakLast  string `json:"streakLast"`           // the last such day, YYYY-MM-DD
	Freezes     int    `json:"freezes"`              // missed days the streak survives, at most two
	GoalDay     string `json:"goalDay"`              // the day GoalDone counts for
	GoalDone    int    `json:"goalDone"`             // right answers today, with the head start
	VoiceOff    bool   `json:"voiceOff"`             // settings: the voice is quiet
	BuzzOff     bool   `json:"buzzOff"`              // settings: the phone does not buzz
	RemindOff   bool   `json:"remindOff"`            // settings: no reminder for gjentaking
	KeyNamesOff bool   `json:"keyNamesOff"`          // settings: the keys show no names to type (keyboard only)
	CompareOff  bool   `json:"compareOff,omitempty"` // settings: a wrong answer does not play the difference by itself
	Lang        string `json:"lang,omitempty"`
	// the scale the records were set in (see scoreScale)
	ScoreScale int            `json:"scoreScale,omitempty"`
	Medals     map[string]int `json:"medals,omitempty"` // the collection: the medal won by each shape, by medalKey
	path       string
}

// SystemBokmal tells whether the phone, computer or browser is set to
// bokmål; the game then starts in bokmål until a language is chosen in it.
// The browser build asks the page (gehoerBokmal in web/index.html).
var SystemBokmal = func() bool { return false }

// SystemEnglish: the same for English (gehoerEngelsk on the page).
var SystemEnglish = func() bool { return false }

// systemLanguage is the device's language, until one is chosen in the
// game.
func systemLanguage() *localization.Language {
	switch {
	case SystemBokmal():
		return localization.Bokmal
	case SystemEnglish():
		return localization.English
	}
	return localization.Nynorsk
}

func loadProgress() *progress {
	p := &progress{Best: map[string]int{}, Scores: map[string]int{}}
	dir, err := files.SavedDir()
	if err != nil {
		return p
	}
	p.path = filepath.Join(dir, "gehoer", "framgang.json")
	if data, err := files.ReadSaved(p.path); err == nil {
		json.Unmarshal(data, p)
		if p.Best == nil {
			p.Best = map[string]int{}
		}
	}
	if p.Scores == nil {
		p.Scores = map[string]int{}
	}
	if p.ScoreScale < scoreScale {
		// records set with points of an older, higher scale cannot be
		// reached now: they start again, once
		p.Scores, p.ScoreScale = map[string]int{}, scoreScale
		if p.path != "" {
			p.save()
		}
	}
	return p
}

// scoreScale is the scale points are counted in now: 2 since 2026-12-11
// (10 + speed, combo up to ×5), 0 before (50 + speed, combo up to ×10).
const scoreScale = 2

func lessonKey(programID string, lesson int) string {
	return programID + "/" + strconv.Itoa(lesson)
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

// recordScore keeps a score if it beats the record.
// It reports whether it saved.
func (p *progress) recordScore(key string, score int) bool {
	if score <= p.Scores[key] {
		return false
	}
	p.Scores[key] = score
	p.save()
	return true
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
		files.WriteSaved(p.path, data)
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
