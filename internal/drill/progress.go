package drill

import (
	"encoding/json"
	"gehoer/internal/files"
	"gehoer/internal/localization"
	"path/filepath"
	"strconv"
	"time"
)

// Progress remembers the best score in percent for every lesson.
type Progress struct {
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
	// the rhythm tempo the player chose, beats a minute, by stage
	// title ("fri" for free practice); a stage not here goes at its
	// own tempo (Rstage.Bpm)
	RhythmBpm map[string]float64 `json:"rhythmBpm,omitempty"`
	path      string
	batch     int
	dirty     bool
	version   int
}

// SystemBokmal tells whether the phone, computer or browser is set to
// bokmål; the game then starts in bokmål until a language is chosen in it.
// The browser build asks the page (gehoerBokmal in web/index.html).
var SystemBokmal = func() bool { return false }

// SystemEnglish: the same for English (gehoerEngelsk on the page).
var SystemEnglish = func() bool { return false }

// SystemLanguage is the device's language, until one is chosen in the
// game.
func SystemLanguage() *localization.Language {
	switch {
	case SystemBokmal():
		return localization.Bokmal
	case SystemEnglish():
		return localization.English
	}
	return localization.Nynorsk
}

func LoadProgress() *Progress {
	p := &Progress{Best: map[string]int{}, Scores: map[string]int{}}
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
			p.Save()
		}
	}
	return p
}

// scoreScale is the scale points are counted in now: 2 since 2026-12-11
// (10 + speed, combo up to ×5), 0 before (50 + speed, combo up to ×10).
const scoreScale = 2

func LessonKey(programID string, lesson int) string {
	return programID + "/" + strconv.Itoa(lesson)
}

// BestScore returns the BestScore score and whether the lesson has been tried.
func (p *Progress) BestScore(programID string, lesson int) (int, bool) {
	v, ok := p.Best[LessonKey(programID, lesson)]
	return v, ok
}

func (p *Progress) Record(programID string, lesson, percent int) {
	key := LessonKey(programID, lesson)
	if old, ok := p.Best[key]; ok && old >= percent {
		return
	}
	p.Best[key] = percent
	p.Save()
}

// RecordScore keeps a score if it beats the record.
// It reports whether it saved.
func (p *Progress) RecordScore(key string, score int) bool {
	if score <= p.Scores[key] {
		return false
	}
	p.Scores[key] = score
	p.Save()
	return true
}

func (p *Progress) AddStar() {
	p.Stars++
	p.Save()
}

// BeginBatch holds back the writing of the file until EndBatch, so one
// answer that changes several things writes once.
func (p *Progress) BeginBatch() { p.batch++ }

// EndBatch writes what was held back since BeginBatch.
func (p *Progress) EndBatch() {
	if p.batch > 0 {
		p.batch--
	}
	if p.batch == 0 && p.dirty {
		p.dirty = false
		p.writeNow()
	}
}

func (p *Progress) Save() {
	p.version++
	if p.path == "" {
		return
	}
	if p.batch > 0 {
		p.dirty = true
		return
	}
	p.writeNow()
}

// Version counts the changes, so a screen knows when to count anew.
func (p *Progress) Version() int { return p.version }

func (p *Progress) writeNow() {
	if data, err := json.MarshalIndent(p, "", "  "); err == nil {
		files.WriteSaved(p.path, data)
	}
}

// HeadStart is the right answers the daily goal begins with, a gift for
// coming back (the endowed progress effect, Nunes & Drèze 2006).
const HeadStart = 3

// Now is the date and time the cards, the logs and the days are kept
// by. cmd/preview stops it, so the statistics come out the same.
var Now = time.Now

// Today is the date as the progress writes it.
func Today() string { return Now().Format("2006-01-02") }

func dayBefore(d string) string {
	t, err := time.Parse("2006-01-02", d)
	if err != nil {
		return ""
	}
	return t.AddDate(0, 0, -1).Format("2006-01-02")
}

// RollDay starts a new day: the goal with its head start, and the
// streak kept by freezes over days that were missed, or lost.
func (p *Progress) RollDay() {
	now := Today()
	if p.GoalDay == now {
		return
	}
	p.GoalDay, p.GoalDone = now, HeadStart
	last := p.StreakLast
	if last == "" || last == now || last == dayBefore(now) {
		p.Save()
		return
	}
	missed := 0
	for d := dayBefore(now); d != last && missed < 400; {
		missed++
		d = dayBefore(d)
	}
	if missed <= p.Freezes {
		// the freezes bridge the gap
		p.Freezes -= missed
		p.StreakLast = dayBefore(now)
	} else {
		p.StreakDays = 0
	}
	p.Save()
}

// PlayedToday reports whether the streak has been kept today.
func (p *Progress) PlayedToday() bool { return p.StreakLast == Today() }

// Passed counts the lessons of a program with a passing score.
func (p *Progress) Passed(prog Program) int {
	n := 0
	for i := range prog.Lessons {
		if v, ok := p.BestScore(prog.ID, i); ok && v >= PassPercent {
			n++
		}
	}
	return n
}
