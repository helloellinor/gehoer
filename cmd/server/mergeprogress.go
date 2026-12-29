package main

// Merging framgang.json (drill.Progress) of two devices on one account:
// one small file with many things in it, each with a rule of its own.
//
//   - records: the highest (best, scores, bestLevel, medals)
//   - stars, xp: each device's part (mergeearned.go)
//   - goalDone: counted anew by the joined logs
//   - the streak: its days joined (mergestreak.go)
//   - weeklyTests: every one that either device has, once
//   - scaleSteps: each step as it was practised last, as the cards
//     (drill.Progress.JoinScaleSteps)
//   - all the rest, settings and what this server does not know: the
//     newest change
//
// The rules that lower nothing would bring back what was lowered on
// purpose, so a reset has a mark of its own (resetAt).

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"gehoer/internal/drill"
)

// ruled are the fields of framgang.json that have a rule of their own.
// Every other field follows the rule for settings (newestChange), one
// that a newer game has added too. TestEveryFieldHasARule stops a new
// field in drill.Progress from getting that rule unseen.
var ruled = map[string]bool{
	"best": true, "scores": true, "scoreScale": true,
	"bestLevel": true, "medals": true,
	"stars": true, "xp": true, "goalDay": true, "goalDone": true,
	"streakDays": true, "streakLast": true,
	"brokenDays": true, "brokenLast": true,
	"weeklyTests": true, "rhythmBpm": true, "resetAt": true,
	"scaleSteps": true, "scaleStepsAt": true,
}

// progressFile is framgang.json as it was read.
type progressFile struct {
	progress drill.Progress
	// resetAt is when the player set the progress back to nothing.
	// Nothing in the game does that today, and no file has the field.
	// The day the game gets a reset, it must write resetAt, the time
	// (RFC 3339), and keep it in the file from then on. Without it, the
	// other device's stars and records would all come back.
	resetAt time.Time
	fields  map[string]string // every field, as written, without spaces
	tests   []weeklyTest
	// earned is, of a merged file, whose the points are
	earned drill.Earned
}

// weeklyTest is a Vekeprøve, with its text the same however its fields
// were ordered.
type weeklyTest struct {
	day, text string
	right     int
}

// readProgress reads framgang.json. An error means that it is damaged:
// the game reads it into the same struct, and can't either.
func readProgress(content string) (*progressFile, error) {
	f := &progressFile{fields: map[string]string{}}
	data := []byte(content)
	if err := json.Unmarshal(data, &f.progress); err != nil {
		return nil, err
	}
	var more struct {
		ResetAt time.Time        `json:"resetAt"`
		Tests   []map[string]any `json:"weeklyTests"`
	}
	if err := json.Unmarshal(data, &more); err != nil {
		return nil, err
	}
	f.resetAt = more.ResetAt
	for _, test := range more.Tests {
		text, err := json.Marshal(test) // its fields by name
		if err != nil {
			return nil, err
		}
		day, _ := test["day"].(string)
		right, _ := test["right"].(float64)
		f.tests = append(f.tests, weeklyTest{day, string(text),
			int(min(max(right, 0), mostRight))})
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, errors.New("no progress, but null")
	}
	for name, value := range raw {
		var b bytes.Buffer
		if err := json.Compact(&b, value); err != nil {
			return nil, err
		}
		f.fields[name] = b.String()
	}
	return f, nil
}

// device is what one of the two brings to the merge.
type device struct {
	file    *progressFile // nil when it has none, or a damaged one
	answers []logLine     // svar.jsonl
	bonus   []logLine     // bonus.jsonl
	earned  *drill.Earned // earned.json, nil when it has none
	lost    bool          // it has one, that can't be read
	sentBy  string        // the device's name to the server, or ""
}

// unaware tells whether the device has not heard of the reset at t. Its
// records, counts, streak and cards are then from before the reset, or
// can't be told from those that are, and are left out. Its answers from
// after the reset are in the log, and are counted from there.
//
//	phone    100 stars, then a reset at noon, then 3 stars
//	laptop   100 stars, 2 more at one o'clock, offline
//	merged   5 stars
func (d device) unaware(t time.Time) bool {
	return d.file == nil || d.file.resetAt.Before(t)
}

// newestReset is when the progress was last reset on either device, the
// zero time when it never was.
func newestReset(a, b device) time.Time {
	var at time.Time
	for _, d := range []device{a, b} {
		if d.file != nil && d.file.resetAt.After(at) {
			at = d.file.resetAt
		}
	}
	return at
}

// mergeProgress merges the two devices' framgang.json. all is both
// devices' logs joined; all three hold only lines from after the newest
// reset (linesAfter). known is the file as the sending device had it
// when it last was in step with the server, nil when it did not say.
// It gives nil when neither device has the file.
func mergeProgress(stored, sent device, all device,
	known *progressFile) (*progressFile, error) {
	if stored.file == nil && sent.file == nil {
		return nil, nil
	}
	resetAt := newestReset(stored, sent)
	var files []*progressFile // of those that have one
	var aware []device        // and of those, who know of the reset
	for _, d := range []device{stored, sent} {
		if d.file != nil {
			files = append(files, d.file)
		}
		if !d.unaware(resetAt) {
			aware = append(aware, d)
		}
	}

	out := map[string]any{}
	for name, value := range mergeSettings(stored, sent, known) {
		out[name] = value
	}
	mergeRecords(out, aware)
	least := mergeCounts(out, aware, files, all)
	earned := mergeEarned(aware, least)
	sum := earned.Sum()
	out["xp"], out["stars"] = sum.XP, sum.Stars

	var streaks []streak
	for _, d := range aware {
		streaks = append(streaks, streakOf(&d.file.progress))
	}
	s := mergeStreaks(streaks, all.answers)
	out["streakDays"], out["streakLast"] = s.days, s.last
	if s.brokenDays > 0 {
		out["brokenDays"] = s.brokenDays
		out["brokenLast"] = s.brokenLast
	}

	if tests := mergeTests(files, resetAt); len(tests) > 0 {
		out["weeklyTests"] = tests
	}
	if !resetAt.IsZero() {
		out["resetAt"] = resetAt
	}
	data, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	merged, err := readProgress(string(data))
	if err == nil {
		merged.earned = earned
	}
	return merged, err
}

// write is the file again, laid out as the game writes it.
func (f *progressFile) write() (string, error) {
	fields := make(map[string]json.RawMessage, len(f.fields))
	for name, value := range f.fields {
		fields[name] = json.RawMessage(value)
	}
	data, err := json.MarshalIndent(fields, "", "  ")
	return string(data), err
}

// mergeRecords takes the highest of each record: 70 % in a lesson on
// the phone and 90 % on the laptop is 90 %. The steps of the scales are
// no records, since a miss lowers them, and have their own rule.
//
// The scores have a scale. When the game changes how points are given,
// it empties them once (drill.LoadProgress), for the old ones could
// never be beaten. So only scores of the newest scale count: a laptop
// not opened since then must not bring the old ones back.
func mergeRecords(out map[string]any, aware []device) {
	best, scores := map[string]int{}, map[string]int{}
	medals := map[string]int{}
	var steps drill.Progress // its steps alone
	level, scale := 0, 0
	for _, d := range aware {
		scale = max(scale, d.file.progress.ScoreScale)
	}
	for _, d := range aware {
		p := &d.file.progress
		highest(best, p.Best)
		highest(medals, p.Medals)
		steps.JoinScaleSteps(p)
		level = max(level, p.BestLevel)
		if p.ScoreScale == scale {
			highest(scores, p.Scores)
		}
	}
	out["best"], out["bestLevel"] = best, level
	if len(scores) > 0 {
		out["scores"] = scores
	}
	if scale > 0 {
		out["scoreScale"] = scale
	}
	if len(medals) > 0 {
		out["medals"] = medals
	}
	if len(steps.ScaleSteps) > 0 {
		out["scaleSteps"] = steps.ScaleSteps
	}
	if len(steps.ScaleStepsAt) > 0 {
		out["scaleStepsAt"] = steps.ScaleStepsAt
	}
}

// highest raises each record in to that is higher in from.
func highest(to, from map[string]int) {
	for key, n := range from {
		if old, ok := to[key]; !ok || n > old {
			to[key] = n
		}
	}
}

// pointsPerRight is the XP a right answer is counted as when two
// devices are merged and its line tells no more: the least it gives
// (praise.BasePoints).
//
// What a line proves (logLine.points) is used only when a device keeps no
// count of its own (mergeearned.go). The log does not say what the combo
// and the luck made of an answer, so what the one device won beyond this
// is then lost, always from the one that won less of it.
const pointsPerRight = 10

// mostRight is more than any Vekeprøve asks.
const mostRight = 1000

// proved is the points that the answers, the hidden tones and the tests
// are sure to have given, each counted once.
func proved(answers, bonus []logLine, tests []weeklyTest) (n int) {
	for _, line := range answers {
		n += line.points
	}
	for _, line := range bonus {
		n += line.points
	}
	once := map[weeklyTest]bool{}
	for _, test := range tests {
		if !once[test] {
			n += pointsPerRight * test.right
			once[test] = true
		}
	}
	return n
}

// counted is a count of two devices together, when each has counted on
// its own. The highest of the two loses some: from 100 stars, the phone
// wins 10 and the laptop 20; the highest is 120, and the truth 130.
//
// But each star is a line in the log as well. What a device has beyond
// its own lines is its surplus: stars from before there was a log, say.
// Both have the same, or the one has a little more. So the count is the
// larger surplus and all the lines of the joined log:
//
//	phone    110 stars, 60 lines    surplus 50
//	laptop   120 stars, 70 lines    surplus 50
//	joined              80 lines    50 + 80 = 130
//
// It is never below what either device had, for the joined log has all
// the lines of both.
func counted(lines int, surplus []int) int {
	if len(surplus) == 0 {
		return lines
	}
	return lines + slices.Max(surplus)
}

func count(lines []logLine, which func(logLine) bool) int {
	n := 0
	for _, line := range lines {
		if which(line) {
			n++
		}
	}
	return n
}

// mergeCounts counts today's right answers anew (counted), and gives the
// XP and the stars that the logs tell of. Today is the newest goalDay.
//
// The day's goal goes back to its head start each morning. That is not
// undone: only the newest day is counted. On that day the surplus is
// the head start, and the exercises that count but are not logged.
func mergeCounts(out map[string]any, aware []device,
	files []*progressFile, all device) drill.EarnedPart {
	goalDay := ""
	for _, f := range files {
		goalDay = max(goalDay, f.progress.GoalDay)
	}
	star := func(l logLine) bool { return l.star }
	today := func(l logLine) bool {
		return l.right && l.day == goalDay
	}
	var stars, xp, goal []int
	var tests []weeklyTest
	for _, d := range aware {
		p := &d.file.progress
		stars = append(stars, p.Stars-count(d.bonus, star))
		xp = append(xp, p.XP-proved(d.answers, d.bonus, d.file.tests))
		tests = append(tests, d.file.tests...)
		if p.GoalDay == goalDay {
			goal = append(goal, p.GoalDone-count(d.answers, today))
		}
	}
	if len(goal) == 0 && goalDay != "" {
		// only a device that has not heard of the reset was open then
		goal = append(goal, drill.HeadStart)
	}
	out["goalDay"] = goalDay
	out["goalDone"] = counted(count(all.answers, today), goal)
	return drill.EarnedPart{
		XP:    counted(proved(all.answers, all.bonus, tests), xp),
		Stars: counted(count(all.bonus, star), stars)}
}

// mergeTests is every Vekeprøve, once, the oldest first. Two taken on
// one day, one on each device, both stay. After a reset, only those of
// a later day do, on a device that has not heard of it.
func mergeTests(files []*progressFile,
	resetAt time.Time) []json.RawMessage {
	var tests []weeklyTest
	for _, f := range files {
		for _, test := range f.tests {
			if f.resetAt.Before(resetAt) &&
				test.day <= resetAt.Format(time.DateOnly) {
				continue
			}
			tests = append(tests, test)
		}
	}
	slices.SortFunc(tests, func(a, b weeklyTest) int {
		return cmp.Or(cmp.Compare(a.day, b.day),
			cmp.Compare(a.text, b.text))
	})
	var out []json.RawMessage
	for _, test := range slices.Compact(tests) {
		out = append(out, json.RawMessage(test.text))
	}
	return out
}

// mergeSettings merges every field without a rule of its own, and the
// rhythm tempos, each a setting by itself.
func mergeSettings(stored, sent device,
	known *progressFile) map[string]any {
	out := map[string]any{}
	for name, value := range between(stored, sent, known,
		(*progressFile).settings) {
		out[name] = json.RawMessage(value)
	}
	// the language a device starts in is its own, and never
	// the account's (internal/localization/device.go)
	delete(out, "langAtStart")
	if stored.file != nil {
		if v, ok := stored.file.fields["langAtStart"]; ok {
			out["langAtStart"] = json.RawMessage(v)
		}
	}
	tempos := map[string]json.RawMessage{}
	for title, bpm := range between(stored, sent, known,
		(*progressFile).tempos) {
		tempos[title] = json.RawMessage(bpm)
	}
	if len(tempos) > 0 {
		out["rhythmBpm"] = tempos
	}
	return out
}

func (f *progressFile) settings() map[string]string {
	out := map[string]string{}
	for name, value := range f.fields {
		if !ruled[name] {
			out[name] = value
		}
	}
	return out
}

func (f *progressFile) tempos() map[string]string {
	var raw map[string]json.RawMessage
	out := map[string]string{}
	// read once already, as a map of numbers: there is no error left
	_ = json.Unmarshal([]byte(f.fields["rhythmBpm"]), &raw)
	for title, bpm := range raw {
		out[title] = string(bpm)
	}
	return out
}

// between is the newest change of what the two devices have. A device
// without a file has changed nothing.
func between(stored, sent device, known *progressFile,
	of func(*progressFile) map[string]string) map[string]string {
	switch {
	case stored.file == nil:
		return of(sent.file)
	case sent.file == nil:
		return of(stored.file)
	case known == nil:
		return newestChange(of(stored.file), of(sent.file), nil)
	}
	return newestChange(of(stored.file), of(sent.file), of(known))
}

// newestChange merges settings, which have no times of their own. The
// time a device sends them says little: a laptop taken out after a
// month sends last, with the oldest settings. So the device also sends
// what it knew when it last was in step. What differs from that, it has
// changed since, and that change came last:
//
//	known    voice on,  bokmål
//	stored   voice on,  English    changed on the phone
//	sent     voice off, bokmål     changed on this laptop
//	merged   voice off, English
//
// When both have changed the same one, the one sent last wins. Here,
// and only here, the order of the two devices matters.
//
// Without known (nil: a page from before this), what the server has
// stands, and is only added to.
func newestChange(stored, sent,
	known map[string]string) map[string]string {
	out := map[string]string{}
	for name, value := range stored {
		out[name] = value
	}
	for name, value := range sent {
		old, had := known[name]
		_, both := stored[name]
		if known != nil && (!had || old != value) ||
			known == nil && !both {
			out[name] = value
		}
	}
	for name := range known {
		if _, still := sent[name]; !still {
			delete(out, name) // taken away on the device
		}
	}
	return out
}
