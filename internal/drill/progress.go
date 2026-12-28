package drill

import (
	"encoding/json"
	"errors"
	"gehoer/internal/files"
	"hash/crc32"
	"io/fs"
	"log"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Progress is everything the game saves of a player but the cards and
// the logs (CardStore): records, streak, daily goal, medals, weekly tests
// and settings. It is one JSON file, framgang.json. The names in it are
// read by the server and by Gehørsanalyse too, and never change.
type Progress struct {
	// the best result of each lesson in percent, by LessonKey
	Best map[string]int `json:"best"`
	// bonus stars for naming the hidden tone
	Stars int `json:"stars"`
	// the record score per lesson, "fri" and "repetisjon"
	Scores map[string]int `json:"scores,omitempty"`
	// every point ever won, for the rank
	XP int `json:"xp"`
	// the highest level reached in the game, from 1
	BestLevel int `json:"bestLevel"`

	// days in a row with at least one right answer
	StreakDays int `json:"streakDays"`
	// the last such day, YYYY-MM-DD
	StreakLast string `json:"streakLast"`
	// the streak that broke, while it may be repaired: its days and its
	// last day (RollDay, Repair)
	BrokenDays int    `json:"brokenDays,omitempty"`
	BrokenLast string `json:"brokenLast,omitempty"`
	// the day GoalDone counts for
	GoalDay string `json:"goalDay"`
	// right answers today, with the head start
	GoalDone int `json:"goalDone"`
	// settings: the voice is quiet
	VoiceOff bool `json:"voiceOff"`
	// settings: the phone does not buzz
	BuzzOff bool `json:"buzzOff"`
	// settings: no reminder for gjentaking
	RemindOff bool `json:"remindOff"`
	// settings: the keys show no names to type (keyboard only)
	KeyNamesOff bool `json:"keyNamesOff"`
	// settings: a wrong answer does not play the difference by itself
	CompareOff bool `json:"compareOff,omitempty"`
	// the language the player has chosen; none till they do
	Lang string `json:"lang,omitempty"`
	// the language until one is chosen: LangOfDevice, or the name of the
	// one a player had before the game asked every device
	LangAtStart string `json:"langAtStart,omitempty"`
	// the scale the records were set in (see scoreScale)
	ScoreScale int `json:"scoreScale,omitempty"`
	// the collection: the medal won by each shape, by MedalKey
	Medals map[string]int `json:"medals,omitempty"`
	// the rhythm tempo the player chose, beats a minute, by stage
	// title ("fri" for free practice); a stage not here goes at its
	// own tempo (RhythmStage.Bpm)
	RhythmBpm map[string]float64 `json:"rhythmBpm,omitempty"`
	// every Vekeprøve taken, oldest first
	WeeklyTests []WeeklyTest `json:"weeklyTests,omitempty"`
	// how sure the player is of each step of a scale, by ScaleStep.Key
	ScaleSteps map[string]int `json:"scaleSteps,omitempty"`
	// when each of them was last practised, in milliseconds since 1970;
	// a step from before 2026-12-27 has none till it is practised again
	ScaleStepsAt map[string]int64 `json:"scaleStepsAt,omitempty"`

	untouched bool // opened before, and nothing more (Untouched)

	path    string // the file; "" when there is nowhere to save
	seen    uint32 // the checksum of what it last held (twogames.go)
	batch   int    // the batches open (BeginBatch)
	dirty   bool   // changed in a batch, and not written yet
	version int    // counts the changes (Version)
	// the days missed between the broken streak and the day, as last
	// counted, with the two days they were counted from: RepairGoal is
	// asked every frame, and dates are not read anew each time
	missedFrom, missedTo string
	missed               int
	// when the last right answers were given, each with the offset of
	// the clock it was given by (RightAt)
	lastRight []time.Time
}

// LangOfDevice, as LangAtStart, is the device's language, whichever it is
// at each start.
const LangOfDevice = "device"

func LoadProgress() *Progress {
	p := &Progress{Best: map[string]int{}, Scores: map[string]int{}}
	dir, err := files.SavedDir()
	if err != nil {
		p.LangAtStart = LangOfDevice
		return p
	}
	own := filepath.Join(dir, "gehoer", "framgang.json")
	// damaged: there is a file, but it does not parse; it is not
	// written over here, only when the player changes something
	damaged := false
	data, saveTo, err := readOwn(own)
	p.path = saveTo
	switch {
	case err == nil:
		p.seen = crc32.ChecksumIEEE(data)
		if err := json.Unmarshal(data, p); err != nil {
			damaged = true
			log.Printf("drill: %s does not parse: %v", p.path, err)
			backUpDamaged(p.path, data)
		}
		p.untouched = saveTo == own && !damaged &&
			untouchedSave(filepath.Dir(own), data)
	case saveTo == own: // no file: a new player
		p.LangAtStart = LangOfDevice
	}
	if p.Best == nil {
		p.Best = map[string]int{}
	}
	if p.Scores == nil {
		p.Scores = map[string]int{}
	}
	if p.ScoreScale < scoreScale {
		// records set with points of an older, higher scale cannot be
		// reached now: they start again, once
		p.Scores, p.ScoreScale = map[string]int{}, scoreScale
		if p.path == own && !damaged {
			p.Save()
		}
	}
	if p.path == own {
		joinApart(own, p.joinApart, p.writeNow)
	}
	return p
}

// Reload reads the progress anew, when something else than this game has
// put another in place of what was saved. All who hold p then have that.
// Not in a batch: what is changed there is not saved yet.
func (p *Progress) Reload() {
	version := p.version + 1
	*p = *LoadProgress()
	p.version += version
}

// backUpDamaged keeps a saved file that does not parse as path+".bak",
// so the player's data is still there when the game later writes the
// file anew. A .bak already there is kept: it may be the older, better
// one.
func backUpDamaged(path string, data []byte) {
	bak := path + ".bak"
	if _, err := files.ReadSaved(bak); !errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err := files.WriteSaved(bak, data); err != nil {
		log.Printf("drill: keeping %s: %v", bak, err)
	}
}

// scoreScale is the scale points are counted in now: 2 since 2026-12-11
// (10 + speed, combo up to ×5), 0 before (50 + speed, combo up to ×10).
const scoreScale = 2

// LessonKey names a lesson in the saved progress: "program/lesson", the
// lesson counted from 0.
func LessonKey(programID string, lesson int) string {
	return programID + "/" + strconv.Itoa(lesson)
}

// BestScore is a lesson's best result in percent, and whether the lesson
// has been tried at all.
func (p *Progress) BestScore(programID string, lesson int) (int, bool) {
	v, ok := p.Best[LessonKey(programID, lesson)]
	return v, ok
}

// Record keeps a lesson's result in percent, if it is the best so far.
// The points of a run are another matter: RecordScore.
func (p *Progress) Record(programID string, lesson, percent int) {
	key := LessonKey(programID, lesson)
	if old, ok := p.Best[key]; ok && old >= percent {
		return
	}
	p.Best[key] = percent
	p.Save()
}

// RecordScore keeps the points of a run if they beat the record, and
// reports whether they did. key is what was played: a LessonKey, "fri",
// "spel", "repetisjon" or "weeklyTest" (Game.scoreKey).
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
		_ = p.writeNow() // told in the log
	}
}

// Save writes the progress to its file, or in a batch notes that it is to
// be written (EndBatch). Call it after every change: it also makes the
// new Version by which the screens know that something changed. A write
// that fails is logged, and the game goes on.
func (p *Progress) Save() {
	p.version++
	if p.path == "" {
		return
	}
	if p.batch > 0 {
		p.dirty = true
		return
	}
	_ = p.writeNow() // told in the log
}

// Version counts the changes, so a screen knows when to count anew.
func (p *Progress) Version() int { return p.version }

// HeadStart is the right answers the daily goal begins with, a gift for
// coming back (the endowed progress effect, Nunes & Drèze 2006).
const HeadStart = 3

// RollDay starts a new day: the goal with its head start; and when a day
// or more was missed, the streak breaks, and is kept as broken
// (BrokenDays, BrokenLast) so it can still be repaired.
//
// Until 2026-12-18 up to two freezes, one earned every 7 days, carried a
// streak over missed days unseen. The user chose a repair instead: a
// break is made good by catching up (RepairGoal) or by the teacher
// (RepairOrdered), never covered over in advance.
//
// The dates kept may be of another clock than today's: of the place the
// player left, or of UTC, which the browser and Android went by until
// 2026-12-22. They are first set right by today's clock (moveDays), so
// that no streak breaks for that.
//
// A streak may lapse on a day that has begun already: the server joins
// the days of two devices, and leaves it to the game to judge whether
// the streak still goes on, since only the game knows the player's clock
// (cmd/server/mergestreak.go). The goal then goes on.
func (p *Progress) RollDay() { p.RollDayAt(Now()) }

// RollDayAt is RollDay by a clock that is not the game's own.
// Gehørsanalyse asks so whether a streak still goes on where the player
// is (cmd/analyse/clocks.go).
func (p *Progress) RollDayAt(now time.Time) {
	today := now.Format(time.DateOnly)
	begun := p.GoalDay == today
	if begun && !p.lapsed(today) {
		return
	}
	if p.moveDays(now) {
		p.Save()
		return
	}
	if !begun {
		p.GoalDay, p.GoalDone = today, HeadStart
	}
	last := p.StreakLast
	if last == "" || last == today || last == dayBefore(today) {
		p.Save()
		return
	}
	if p.StreakDays > 0 {
		p.BrokenDays, p.BrokenLast = p.StreakDays, last
	}
	p.StreakDays = 0
	p.Save()
}

// lapsed reports whether a streak is counted as going on, though it was
// last kept before yesterday.
func (p *Progress) lapsed(today string) bool {
	return p.StreakDays > 0 && p.StreakLast < today &&
		p.StreakLast < dayBefore(today)
}

// RightAt tells the progress when right answers were given: each one as
// it comes, and the last ones in the log when the game starts. They are
// not saved, since the log has them.
func (p *Progress) RightAt(times ...time.Time) {
	for _, t := range times {
		p.lastRight = LastByClock(p.lastRight, t)
	}
}

// noDayMissed reports whether the streak goes on though its last day is
// before yesterday, by any of the last answers.
//
// Key signatures and whole and half steps are not logged, so the
// streak's last day may be later than the last answer's. It is taken to
// be of the same clock, and that to be UTC (the zero time's) when there
// is no answer in the log.
func (p *Progress) noDayMissed(now time.Time) bool {
	var last time.Time
	for _, t := range p.lastRight {
		if NoDayMissed(t.Format(time.DateOnly), t, now) {
			return true
		}
		last = t
	}
	return NoDayMissed(p.StreakLast, last, now)
}

// moveDays sets the days kept by another clock right by today's. It
// reports whether today has begun already, by that other clock: its
// goal then goes on.
func (p *Progress) moveDays(now time.Time) bool {
	today := now.Format(time.DateOnly)
	yesterday, tomorrow := dayBefore(today), dayAfter(today, 1)

	// a streak that breaks was last kept two days before, or more; one
	// kept yesterday or later was broken by a device on another clock
	if p.BrokenDays > 0 && p.BrokenLast >= yesterday &&
		p.BrokenLast <= tomorrow {
		p.StreakDays = p.BrokenDays
		if p.StreakLast > p.BrokenLast { // and has gone on since
			p.StreakDays += daysBetween(p.BrokenLast, p.StreakLast)
		} else {
			p.StreakLast = p.BrokenLast
		}
		p.BrokenDays, p.BrokenLast = 0, ""
	}

	// played tomorrow: the other clock was ahead, and it was today
	if p.StreakLast == tomorrow {
		p.StreakLast = today
	}
	if p.GoalDay == tomorrow {
		p.GoalDay = today
		return true
	}

	if p.StreakDays > 0 && p.StreakLast < yesterday && p.noDayMissed(now) {
		p.StreakLast = yesterday
	}
	return false
}

// DropDoubleDay takes back a day of the streak that an old game counted
// twice. Until 2026-12-22 the browser and Android went by UTC, and west of
// it their evening is the next day already: whoever played at noon and
// again at 20:00 in New York got two days for one.
//
// answers are the log's (CardStore.Answers), for the game to ask with as
// it starts, before the day begins (RollDay). They must tell of every day
// of the streak, by the dates it was kept by: key signatures and whole and
// half steps are not logged, and one day too many is better than one too
// few. A day dated tomorrow by another clock than UTC was earned on a
// journey, and is kept.
func (p *Progress) DropDoubleDay(answers []AnswerRecord) {
	today := Today()
	tomorrow := dayAfter(today, 1)
	if p.StreakLast != tomorrow {
		return
	}
	dated := map[string]bool{} // by the clock of each answer
	given := map[string]bool{} // by the player's
	for _, r := range answers {
		if !r.Right() {
			continue
		}
		day := r.Time.Format(time.DateOnly)
		_, ahead := r.Time.Zone()
		if day != tomorrow || ahead == 0 {
			dated[day] = true
		}
		given[DayOf(r.Time)] = true
	}
	inRow := func(days map[string]bool, last string) (n int) {
		for ; days[last]; last = dayBefore(last) {
			n++
		}
		return n
	}
	if inRow(dated, tomorrow) == p.StreakDays &&
		inRow(given, today) == p.StreakDays-1 {
		// saved by RollDay, which sets the goal's day right too
		p.StreakDays--
		p.StreakLast = today
	}
}

// PlayedToday reports whether the streak has been kept today.
func (p *Progress) PlayedToday() bool { return p.StreakLast == Today() }

// CatchUpDays is the most days missed that playing can make good.
const CatchUpDays = 3

// RepairGoal is the right answers today, the head start with them, that
// repair the broken streak by catching up: goal for today and goal for
// each day missed. It is 0 when the streak cannot be repaired so: none
// broke, more than CatchUpDays were missed, or today is not the day of
// coming back.
//
// It is asked every frame where the goal is drawn, after RollDay, so it
// counts from GoalDay, the day RollDay set, and reads no clock; the
// days missed are counted once for each pair of days.
func (p *Progress) RepairGoal(goal int) int {
	if p.BrokenDays == 0 {
		return 0
	}
	today := p.GoalDay
	back := p.StreakDays == 0 ||
		p.StreakDays == 1 && p.StreakLast == today
	if !back {
		return 0
	}
	if p.missedFrom != p.BrokenLast || p.missedTo != today {
		p.missedFrom, p.missedTo = p.BrokenLast, today
		p.missed = daysBetween(p.BrokenLast, today) - 1
	}
	if p.missed < 1 || p.missed > CatchUpDays {
		return 0
	}
	return goal * (p.missed + 1)
}

// Repair makes good the broken streak: the days missed count as kept,
// and the streak runs from the broken one's first day through today, or
// through yesterday when today is not played yet. It reports whether
// there was a broken streak to repair.
func (p *Progress) Repair() bool {
	if p.BrokenDays == 0 {
		return false
	}
	start := p.BrokenLast
	for range p.BrokenDays - 1 {
		start = dayBefore(start)
	}
	end := Today()
	if !p.PlayedToday() {
		end = dayBefore(end)
	}
	p.StreakDays = daysBetween(start, end) + 1
	p.StreakLast = end
	p.BrokenDays, p.BrokenLast = 0, ""
	p.Save()
	return true
}

// repairOrder is the file the page writes beside the progress when a
// teacher has repaired the streak (web/account.js, cmd/server): the last
// day of the broken streak the teacher saw, so an order is never taken
// for a later break.
const repairOrder = "bot.txt"

// RepairOrdered reports whether a teacher has ordered the broken streak
// repaired.
func (p *Progress) RepairOrdered() bool {
	if p.path == "" || p.BrokenDays == 0 {
		return false
	}
	order := filepath.Join(filepath.Dir(p.path), repairOrder)
	data, err := files.ReadSaved(order)
	return err == nil && strings.TrimSpace(string(data)) == p.BrokenLast
}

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
