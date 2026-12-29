package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"gehoer/internal/drill"
	"gehoer/internal/praise"
)

// fields is a made-up framgang.json, by the names of its fields.
type fields map[string]any

func (f fields) file(t *testing.T) *progressFile {
	t.Helper()
	data, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	p, err := readProgress(string(data))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// starLine is a star as the game writes it to bonus.jsonl.
func starLine(at time.Time) string {
	return fmt.Sprintf(`{"time":%q,"shape":7,"tone":"G","typed":"G",`+
		`"result":"stjerne"}`, at.Format(time.RFC3339Nano))
}

// rights is n right answers and stars is n stars, a second apart.
func rights(at time.Time, n int) string {
	return lines(n, func(i int) string {
		return answerLine(at.Add(time.Duration(i)*time.Second), 7, 7)
	})
}

func stars(at time.Time, n int) string {
	return lines(n, func(i int) string {
		return starLine(at.Add(time.Duration(i) * time.Second))
	})
}

func lines(n int, line func(int) string) string {
	var b strings.Builder
	for i := range n {
		b.WriteString(line(i) + "\n")
	}
	return b.String()
}

// merged merges two devices' files, and joins their logs first, with
// what is from before a reset left out, as for a whole document.
func merged(t *testing.T, a, b device, known *progressFile) *progressFile {
	t.Helper()
	reset := newestReset(a, b)
	for _, d := range []*device{&a, &b} {
		d.answers = linesAfter(d.answers, reset)
		d.bonus = linesAfter(d.bonus, reset)
	}
	got, err := mergeProgress(a, b, device{
		answers: joinLogs(a.answers, b.answers),
		bonus:   joinLogs(a.bonus, b.bonus)}, known)
	if err != nil {
		t.Fatal(err)
	}
	// written and read again it is the same
	content, err := got.write()
	if err != nil {
		t.Fatal(err)
	}
	read, err := readProgress(content)
	if err != nil || !reflect.DeepEqual(read.fields, got.fields) {
		t.Errorf("read again: %v (%v)\nwant %v", read, err, got)
	}
	return got
}

// bothWays merges a with b and b with a, tells if they differ, and
// gives the result.
func bothWays(t *testing.T, a, b device) *progressFile {
	t.Helper()
	got, other := merged(t, a, b, nil), merged(t, b, a, nil)
	if !reflect.DeepEqual(got.fields, other.fields) {
		t.Errorf("a with b: %v\nb with a: %v",
			got.fields, other.fields)
	}
	return got
}

var morning = time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)

// The example at counted, and the one in the design: from 100 stars, the
// phone wins 10 and the laptop 20.
func TestStarsAreCounted(t *testing.T) {
	shared := stars(morning, 50) // and 50 from before the log
	phone := device{file: fields{"stars": 110}.file(t),
		bonus: readLog(shared +
			stars(morning.Add(time.Hour), 10))}
	laptop := device{file: fields{"stars": 120}.file(t),
		bonus: readLog(shared +
			stars(morning.Add(2*time.Hour), 20))}
	if n := bothWays(t, phone, laptop).progress.Stars; n != 130 {
		t.Errorf("%d stars, want 130", n)
	}
}

// The design's example: from 1000 XP, the phone wins 350 with 10 right
// answers and the laptop 260 with 8. All of it would be 1610. Of the 260
// the lines tell of 240.
func TestXPIsCounted(t *testing.T) {
	shared := rights(morning, 50)
	phone := device{file: fields{"xp": 1350}.file(t),
		answers: readLog(shared +
			rights(morning.Add(time.Hour), 10))}
	laptop := device{file: fields{"xp": 1260}.file(t),
		answers: readLog(shared +
			rights(morning.Add(2*time.Hour), 8))}
	if n := bothWays(t, phone, laptop).progress.XP; n != 1590 {
		t.Errorf("%d XP, want 1590", n)
	}
	if pointsPerRight != praise.BasePoints {
		t.Error("a right answer gives other points than counted here")
	}
}

// Today's goal: the head start once, then both devices' right answers
// and the exercises that are not logged.
func TestGoalIsCounted(t *testing.T) {
	const start = drill.HeadStart
	phone := device{answers: readLog(rights(morning, 4)),
		// 4 logged and 2 key signatures
		file: fields{"goalDay": fri, "goalDone": start + 6}.file(t)}
	laptop := device{
		answers: readLog(rights(morning.Add(time.Hour), 5)),
		file:    fields{"goalDay": fri, "goalDone": start + 5}.file(t)}
	n := bothWays(t, phone, laptop).progress.GoalDone
	if want := start + 4 + 5 + 2; n != want {
		t.Errorf("goal %d, want %d", n, want)
	}

	// put back to the head start this morning: yesterday's stays gone
	today := device{answers: phone.answers,
		file: fields{"goalDay": sat, "goalDone": start}.file(t)}
	got := bothWays(t, laptop, today).progress
	if got.GoalDay != sat || got.GoalDone != start {
		t.Errorf("goal %d on %s, want the head start on %s",
			got.GoalDone, got.GoalDay, sat)
	}
}

func TestRecordsAreTheHighest(t *testing.T) {
	type records = map[string]int
	phone := device{file: fields{"scoreScale": 2, "bestLevel": 4,
		"best":   records{"a/0": 70, "a/1": 0},
		"scores": records{"spel": 900, "fri": 20},
		"medals": records{"0/7": 1, "0/4": 3}}.file(t)}
	laptop := device{file: fields{"scoreScale": 2, "bestLevel": 6,
		"best":   records{"a/0": 90, "b/0": 50},
		"scores": records{"spel": 800, "repetisjon": 5},
		"medals": records{"0/7": 2}}.file(t)}
	got := bothWays(t, phone, laptop).progress
	for name, c := range map[string]struct{ have, want records }{
		"best":   {got.Best, records{"a/0": 90, "a/1": 0, "b/0": 50}},
		"medals": {got.Medals, records{"0/7": 2, "0/4": 3}},
		"scores": {got.Scores, records{
			"spel": 900, "fri": 20, "repetisjon": 5}},
	} {
		if !reflect.DeepEqual(c.have, c.want) {
			t.Errorf("%s: %v, want %v", name, c.have, c.want)
		}
	}
	if got.BestLevel != 6 {
		t.Errorf("level %d, want 6", got.BestLevel)
	}
}

// Scores of an older scale were emptied on purpose, and stay so.
func TestOldScoresStayGone(t *testing.T) {
	old := device{file: fields{
		"scores": map[string]int{"spel": 9000}}.file(t)}
	now := device{file: fields{"scoreScale": 2,
		"scores": map[string]int{"spel": 300}}.file(t)}
	got := bothWays(t, old, now).progress
	if got.Scores["spel"] != 300 || got.ScoreScale != 2 {
		t.Errorf("score %d of scale %d, want 300 of 2",
			got.Scores["spel"], got.ScoreScale)
	}
}

func TestWeeklyTestsAreJoined(t *testing.T) {
	test := func(day string, right int) map[string]any {
		return map[string]any{"day": day, "right": right,
			"total": 12, "later": "unknown"}
	}
	phone := device{file: fields{"weeklyTests": []any{
		test(mon, 8), test(fri, 9)}}.file(t)}
	laptop := device{file: fields{"weeklyTests": []any{
		test(mon, 8), test(fri, 11), test(sat, 7)}}.file(t)}
	got := bothWays(t, phone, laptop)
	var days []string
	for _, w := range got.progress.WeeklyTests {
		days = append(days, w.Day)
	}
	want := []string{mon, fri, fri, sat}
	if !reflect.DeepEqual(days, want) {
		t.Errorf("tests on %v, want %v", days, want)
	}
	n := strings.Count(got.fields["weeklyTests"], "unknown")
	if n != 4 {
		t.Errorf("%d tests kept the unknown field, want 4", n)
	}
}

// The example at newestChange, and a tempo put back to the stage's own,
// which takes it out of the file.
func TestNewestSettingWins(t *testing.T) {
	type tempos = map[string]float64
	known := fields{"voiceOff": false, "lang": "nb", "future": 1,
		"rhythmBpm": tempos{"A": 60, "B": 70}}.file(t)
	phone := device{file: fields{
		"voiceOff": false, "lang": "en", "future": 1,
		"rhythmBpm": tempos{"A": 60, "B": 70, "C": 90}}.file(t)}
	laptop := device{file: fields{
		"voiceOff": true, "lang": "nb", "future": 2,
		"rhythmBpm": tempos{"B": 75}}.file(t)}
	check := func(what string, got *progressFile,
		want map[string]string) {
		t.Helper()
		for name, value := range want {
			if got.fields[name] != value {
				t.Errorf("%s: %s is %s, want %s", what,
					name, got.fields[name], value)
			}
		}
	}

	// no setting was changed on both, so the order does not matter
	want := map[string]string{"voiceOff": "true", "lang": `"en"`,
		"future": "2", "rhythmBpm": `{"B":75,"C":90}`}
	check("the laptop last", merged(t, phone, laptop, known), want)
	check("the phone last", merged(t, laptop, phone, known), want)

	// both changed the language: the one sent last wins
	other := device{file: fields{"lang": "nn"}.file(t)}
	check("both changed it", merged(t, phone, other, known),
		map[string]string{"lang": `"nn"`})

	// a page that does not say what it knew only adds
	check("nothing known", merged(t, phone, laptop, nil),
		map[string]string{"voiceOff": "false", "lang": `"en"`,
			"future": "1", "rhythmBpm": `{"A":60,"B":70,"C":90}`})
}

// The example at device.unaware: 100 stars, a reset at noon and 3 stars;
// on the laptop, which has not heard of it, 2 more at one o'clock.
func TestResetIsRespected(t *testing.T) {
	noon := morning.Add(3 * time.Hour)
	soon, one := noon.Add(time.Minute), noon.Add(time.Hour)
	phone := device{file: fields{"stars": 3, "resetAt": noon,
		"xp":      3 * starred,
		"goalDay": fri, "goalDone": drill.HeadStart + 3}.file(t),
		bonus:   readLog(stars(soon, 3)),
		answers: readLog(rights(soon, 3))}
	laptop := device{file: fields{"stars": 102, "xp": 5000,
		"bestLevel": 9, "best": map[string]int{"a/0": 90},
		"scores": map[string]int{"spel": 900},
		"medals": map[string]int{"0/7": 3}, "voiceOff": true,
		"streakDays": 30, "streakLast": fri,
		"brokenDays": 9, "brokenLast": "2026-10-01",
		"goalDay": fri, "goalDone": 25,
		"weeklyTests": []any{map[string]any{"day": fri}}}.file(t),
		bonus:   readLog(stars(morning, 100) + stars(one, 2)),
		answers: readLog(rights(morning, 9) + rights(one, 2))}

	file := bothWays(t, phone, laptop)
	got := file.progress
	for name, c := range map[string]struct{ have, want int }{
		"stars":  {got.Stars, 5},
		"xp":     {got.XP, 5 * starred},
		"goal":   {got.GoalDone, drill.HeadStart + 5},
		"streak": {got.StreakDays, 1},
		"broken": {got.BrokenDays, 0},
		"level":  {got.BestLevel, 0},
		"best":   {len(got.Best), 0},
		"scores": {len(got.Scores), 0},
		"medals": {len(got.Medals), 0},
		"tests":  {len(got.WeeklyTests), 0},
	} {
		if c.have != c.want {
			t.Errorf("%s: %d, want %d", name, c.have, c.want)
		}
	}
	if !file.resetAt.Equal(noon) {
		t.Errorf("the mark is %v, want %v", file.resetAt, noon)
	}
	if !got.VoiceOff {
		t.Error("a setting is no progress, and should be kept")
	}
	// the laptop sends the same once more: nothing comes back
	after := device{file: file,
		bonus:   joinLogs(phone.bonus, laptop.bonus),
		answers: joinLogs(phone.answers, laptop.answers)}
	again := merged(t, after, laptop, nil)
	if !reflect.DeepEqual(again.fields, file.fields) {
		t.Errorf("again: %v\nwant %v", again.fields, file.fields)
	}
}

// A field added to drill.Progress falls under the rule for settings,
// where the server's may stand. That may be wrong for it, so it must be
// put here by hand, or get a rule of its own.
func TestEveryFieldHasARule(t *testing.T) {
	settings := map[string]bool{"voiceOff": true, "buzzOff": true,
		"remindOff": true, "keyNamesOff": true, "compareOff": true,
		"lang": true, "langAtStart": true}
	p := reflect.TypeFor[drill.Progress]()
	for i := range p.NumField() {
		tag, saved := p.Field(i).Tag.Lookup("json")
		name, _, _ := strings.Cut(tag, ",")
		if saved && !ruled[name] && !settings[name] {
			t.Errorf("%s is new: how is it merged?", name)
		}
	}
}

func TestDamagedProgress(t *testing.T) {
	for _, content := range []string{"", "null", "[]", `{"xp":`,
		`{"xp":"many"}`, `{"weeklyTests":3}`, `{"resetAt":"x"}`} {
		if _, err := readProgress(content); err == nil {
			t.Errorf("%q was read", content)
		}
	}
	if _, err := readProgress("{}"); err != nil {
		t.Error(err)
	}
}

// Of each step of a scale the one practised last, though it is lower.
func TestScaleStepsJoined(t *testing.T) {
	type records = map[string]int
	type times = map[string]int64
	phone := device{file: fields{
		"scaleSteps":   records{"0/0/u": 3, "0/1/u": 2, "0/2/u": 3},
		"scaleStepsAt": times{"0/0/u": 10, "0/1/u": 30}}.file(t)}
	laptop := device{file: fields{
		"scaleSteps":   records{"0/0/u": 1, "0/1/u": 3, "0/2/u": 2},
		"scaleStepsAt": times{"0/0/u": 20, "0/1/u": 20}}.file(t)}
	got := bothWays(t, phone, laptop)
	if s := got.fields["scaleSteps"]; s !=
		`{"0/0/u":1,"0/1/u":2,"0/2/u":3}` {
		t.Errorf("steps %s", s)
	}
	if s := got.fields["scaleStepsAt"]; s != `{"0/0/u":20,"0/1/u":30}` {
		t.Errorf("at %s", s)
	}
	again := bothWays(t, device{file: got}, laptop)
	if !reflect.DeepEqual(again.fields, got.fields) {
		t.Errorf("again: %v\nwant %v", again.fields, got.fields)
	}
}
