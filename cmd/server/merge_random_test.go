package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"

	"gehoer/internal/drill"
)

// What must hold for any two or three devices, tried on many made-up
// players. Each has played for some days on one device; then three
// devices have the same, and are played on apart. The days, the streak
// and the goal go by the game's own code (drill.Progress), so that the
// documents are such as the game writes.

// player is one device in the hands of a made-up player.
type player struct {
	r        *rand.Rand
	progress drill.Progress
	resetAt  time.Time
	cards    cards
	answers  []string
	bonus    []string
	settings map[string]any
	name     string    // its part of the points, "" for an old page
	old      bool      // goes by UTC, wherever the player is
	last     time.Time // last played, on the player's clock
}

func newPlayer(r *rand.Rand) *player {
	p := &player{r: r}
	p.clear()
	p.settings = map[string]any{"voiceOff": false, "lang": "nb",
		"future": 0}
	return p
}

func (p *player) clear() {
	p.progress = drill.Progress{Best: map[string]int{},
		Scores: map[string]int{}, ScoreScale: 2,
		Medals: map[string]int{}}
	p.cards = cards{}
	p.answers, p.bonus = nil, nil
}

// reset is what a reset in the game would have to do: empty it all, and
// write when.
func (p *player) reset(at time.Time) {
	p.clear()
	p.resetAt = at
}

// copy is the same player's next device, in step with this one.
func (p *player) copy() *player {
	c := *p
	c.progress.Best = maps.Clone(p.progress.Best)
	c.progress.Scores = maps.Clone(p.progress.Scores)
	c.progress.Medals = maps.Clone(p.progress.Medals)
	c.progress.ScaleSteps = maps.Clone(p.progress.ScaleSteps)
	c.progress.ScaleStepsAt = maps.Clone(p.progress.ScaleStepsAt)
	c.progress.WeeklyTests = slices.Clone(p.progress.WeeklyTests)
	c.cards = maps.Clone(p.cards)
	c.answers, c.bonus = slices.Clone(p.answers), slices.Clone(p.bonus)
	c.settings = maps.Clone(p.settings)
	return &c
}

// play plays some answers from at on, the first of them right, where the
// clock is at's. repair lets a broken streak be made good by playing
// much (CatchUpDays).
func (p *player) play(at time.Time, repair bool) {
	now, offset := drill.Now, drill.UTCOffset
	defer func() { drill.Now, drill.UTCOffset = now, offset }()
	place := at.Location()
	if p.old {
		at = at.UTC()
	}
	scheduler := fsrs.NewFSRS(fsrs.DefaultParam())
	g := &p.progress
	for i := range 1 + p.r.IntN(6) {
		at = at.Add(time.Duration(1 + p.r.IntN(9e10)))
		p.last = at.In(place)
		setClock(at, at.Location())
		g.RollDay()
		shape, chosen := p.r.IntN(12), p.r.IntN(12)
		if i == 0 || p.r.IntN(3) > 0 {
			chosen = shape
		}
		p.answers = append(p.answers, answerLine(at, shape, chosen))
		id := fmt.Sprintf("0/%d/0", shape)
		info, err := scheduler.Next(p.cards[id], at, fsrs.Good)
		if err != nil {
			panic(err)
		}
		p.cards[id] = info.Card
		if chosen != shape {
			continue
		}
		g.RightAt(at)
		g.XP += pointsPerRight + p.r.IntN(200)
		g.GoalDone++
		if !g.PlayedToday() {
			g.StreakDays++
			g.StreakLast = drill.Today()
		}
		if repair && g.RepairGoal(1) > 0 {
			g.Repair()
		}
		if p.r.IntN(3) == 0 {
			g.AddStar()
			p.bonus = append(p.bonus, starLine(at))
		}
	}
	key := string(rune('a' + p.r.IntN(4)))
	g.Record(key, 0, p.r.IntN(101))
	g.RecordScore(key, p.r.IntN(2000))
	g.Medals[key] = max(g.Medals[key], p.r.IntN(4))
	g.GradeStep(drill.ScaleStep{Lower: p.r.IntN(3)}, p.r.IntN(3) > 0)
	g.BestLevel = max(g.BestLevel, p.r.IntN(9))
	if p.r.IntN(5) == 0 {
		g.RecordWeeklyTest([]drill.WeeklyTestAnswer{
			{Asked: p.r.IntN(12), Chosen: p.r.IntN(12)}})
	}
}

func (p *player) progressFile(t *testing.T) string {
	t.Helper()
	data, err := json.Marshal(&p.progress)
	if err != nil {
		t.Fatal(err)
	}
	var file map[string]any
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	maps.Copy(file, p.settings)
	if !p.resetAt.IsZero() {
		file["resetAt"] = p.resetAt
	}
	data, err = json.MarshalIndent(file, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func (p *player) document(t *testing.T) []byte {
	t.Helper()
	files := map[string]string{
		answersKey:  file(p.answers...),
		bonusKey:    file(p.bonus...),
		cardsKey:    cardsFile(t, p.cards),
		progressKey: p.progressFile(t),
	}
	if p.name != "" {
		files[earnedKey] = asJSON(t,
			drill.Earned{}.Settle(&p.progress, p.name))
	}
	return doc(t, "Ola", files)
}

// life is when and where a made-up player plays.
type life struct {
	r       *rand.Rand
	at      time.Time // on the clock of the place
	places  []*time.Location
	travels bool
}

// newLife begins in one of several zones, some days before the clocks
// are moved, in spring or autumn, or in December.
func newLife(t *testing.T, r *rand.Rand, travels bool) *life {
	t.Helper()
	l := &life{r: r, travels: travels}
	for _, name := range []string{oslo, newYork, auckland, kolkata} {
		l.places = append(l.places, zone(t, name))
	}
	starts := []time.Time{morning,
		time.Date(2026, 3, 24, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)}
	y, m, d := starts[r.IntN(len(starts))].Date()
	hour, minute := l.clock()
	l.at = time.Date(y, m, d, hour, minute, 0, 0,
		l.places[r.IntN(len(l.places))])
	return l
}

// clock is a time of day: just past midnight, morning or evening.
func (l *life) clock() (hour, minute int) {
	c := [][2]int{{0, 10}, {0, 50}, {8, 0}, {20, 0}}[l.r.IntN(4)]
	return c[0], c[1]
}

// next is most often the next date, now and then the one after, and now
// and then in another place.
func (l *life) next() {
	place := l.at.Location()
	if l.travels && l.r.IntN(4) == 0 {
		place = l.places[l.r.IntN(len(l.places))]
	}
	y, m, d := l.at.Date()
	hour, minute := l.clock()
	at := time.Date(y, m, d+1+l.r.IntN(5)/3, hour, minute, 0, 0, place)
	for !at.After(l.at.Add(3 * time.Hour)) { // all three have played
		at = at.AddDate(0, 0, 1)
	}
	l.at = at
}

// atHome is whether the player of this seed stays in one place, with
// new games alone. The others travel, and some of their games are old.
func atHome(seed uint64) bool { return seed%3 == 0 }

// apart makes a player's three devices, played on apart for some days,
// each with one setting changed, and what they last knew in common.
func apart(t *testing.T, seed uint64,
	repair bool) ([]*player, *lastSync) {
	r := rand.New(rand.NewPCG(seed, 1))
	first := newPlayer(r)
	life := newLife(t, r, !atHome(seed))
	first.last = life.at
	first.old = !atHome(seed) && r.IntN(2) == 0
	for range r.IntN(8) {
		first.play(life.at, repair)
		life.next()
	}
	known := &lastSync{name: "Ola", progress: first.progressFile(t)}
	devices := []*player{first.copy(), first.copy(), first.copy()}
	for _, p := range devices {
		// an old game may be made new, and never the other way
		p.old = first.old && r.IntN(2) == 0
	}
	for range r.IntN(10) {
		for i, p := range devices {
			if r.IntN(2) == 0 {
				after := time.Duration(i) * 20 * time.Minute
				p.play(life.at.Add(after), repair)
			}
		}
		life.next()
	}
	devices[0].settings["voiceOff"] = true
	devices[1].settings["lang"] = "en"
	devices[2].settings["future"] = 7
	return devices, known
}

// seeds is how many players are made. 1500 passed when the clocks and
// journeys were added; fewer are enough to tell when a rule is broken,
// and quicker. One that is rare may need the 1500: try it by hand when
// the rules for the streak are changed.
const seeds = 50

// Two devices: either order gives the same, merging again changes
// nothing, no answer is lost, and no count is below what either had.
func TestTwoDevices(t *testing.T) {
	for seed := range uint64(seeds) {
		devices, known := apart(t, seed, true)
		checkTwo(t, seed, devices[0], devices[1], known)
	}
}

func checkTwo(t *testing.T, seed uint64, a, b *player,
	known *lastSync) {
	t.Helper()
	da, db := a.document(t), b.document(t)
	got := merge(t, da, db, known)
	same(t, seed, "b with a", merge(t, db, da, known), got)
	same(t, seed, "a again", merge(t, got, da, known), got)
	same(t, seed, "b again", merge(t, got, db, known), got)
	same(t, seed, "with itself", merge(t, got, got, nil), got)

	files := filesOf(t, got)
	sameLines(t, seed, files[answersKey], a.answers, b.answers)
	sameLines(t, seed, files[bonusKey], a.bonus, b.bonus)

	checkStreak(t, seed, got, a, b)
	m := gameProgress(t, files)
	for _, p := range []*player{a, b} {
		g := &p.progress
		atLeast := func(what string, have, had int) {
			if have < had {
				t.Errorf("seed %d: %s %d, a device had %d",
					seed, what, have, had)
			}
		}
		atLeast("stars", m.Stars, g.Stars)
		atLeast("XP", m.XP, g.XP)
		atLeast("level", m.BestLevel, g.BestLevel)
		atLeast("tests", len(m.WeeklyTests), len(g.WeeklyTests))
		if m.GoalDay == g.GoalDay {
			atLeast("goal", m.GoalDone, g.GoalDone)
		}
		if m.StreakLast < g.StreakLast {
			t.Errorf("seed %d: the last day is lost", seed)
		}
		if m.StreakLast == g.StreakLast && m.StreakDays > 0 {
			atLeast("streak", m.StreakDays, g.StreakDays)
		}
		for _, r := range [][2]map[string]int{{m.Best, g.Best},
			{m.Scores, g.Scores}, {m.Medals, g.Medals}} {
			for key, had := range r[1] {
				atLeast("record "+key, r[0][key], had)
			}
		}
	}
}

func same(t *testing.T, seed uint64, what string, got, want []byte) {
	t.Helper()
	if string(got) != string(want) {
		t.Errorf("seed %d: %s gives\n%s\nwant\n%s",
			seed, what, got, want)
	}
}

// sameLines tells when a log does not have the devices' lines, each
// once, and no other.
func sameLines(t *testing.T, seed uint64, log string,
	devices ...[]string) {
	t.Helper()
	want := slices.Concat(devices...)
	slices.Sort(want)
	want = slices.Compact(want)
	have := strings.Split(strings.TrimSuffix(log, "\n"), "\n")
	if log == "" {
		have = nil
	}
	slices.Sort(have)
	if !slices.Equal(have, want) {
		t.Errorf("seed %d: %d lines, want %d",
			seed, len(have), len(want))
	}
}

// gameProgress is the progress as the game would read it.
func gameProgress(t *testing.T, files map[string]string) *drill.Progress {
	t.Helper()
	p := &drill.Progress{}
	err := json.Unmarshal([]byte(files[progressKey]), p)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Three devices, in each of the six orders. No streak is repaired here:
// see the last paragraph at the top of mergestreak.go.
func TestThreeDevices(t *testing.T) {
	for seed := range uint64(seeds) {
		devices, known := apart(t, seed, false)
		if gameProgress(t, map[string]string{
			progressKey: known.progress}).XP == 0 {
			// with nothing in common, and no names, nobody can tell
			// that it is so (apartOrKnown)
			for i, p := range devices {
				p.name = fmt.Sprint("device ", i)
			}
		}
		got := sameInAnyOrder(t, seed, devices, known)
		checkStreak(t, seed, got, devices...)
		if atHome(seed) {
			checkExact(t, seed, got)
		}
	}
}

func sameInAnyOrder(t *testing.T, seed uint64, devices []*player,
	known *lastSync) []byte {
	t.Helper()
	var d [3][]byte
	for i, p := range devices {
		d[i] = p.document(t)
	}
	var first []byte
	for _, o := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2},
		{1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
		two := merge(t, d[o[0]], d[o[1]], known)
		got := merge(t, two, d[o[2]], known)
		if first == nil {
			first = got
		}
		same(t, seed, fmt.Sprint("order ", o), got, first)
	}
	// each device's own change of a setting is there
	var s struct {
		VoiceOff bool
		Lang     string
		Future   int
	}
	err := json.Unmarshal([]byte(filesOf(t, first)[progressKey]), &s)
	if err != nil || !s.VoiceOff || s.Lang != "en" || s.Future != 7 {
		t.Errorf("seed %d: settings %+v (%v)", seed, s, err)
	}
	return first
}

// A reset on one device, or on two at different times: only what was
// played after the last reset is left, in any order.
func TestResetAmongThree(t *testing.T) {
	for seed := range uint64(seeds) {
		devices, known := apart(t, seed, false)
		at := morning.AddDate(0, 1, 0)
		if seed%2 == 0 {
			devices[1].reset(at)
			devices[1].play(at.Add(time.Minute), false)
		}
		at = at.Add(time.Hour)
		devices[0].reset(at)
		var after []string
		for i, p := range devices {
			n := len(p.answers)
			hours := time.Duration(i+1) * time.Hour
			p.play(at.Add(hours), false)
			after = append(after, p.answers[n:]...)
		}
		files := filesOf(t, sameInAnyOrder(t, seed, devices, known))
		sameLines(t, seed, files[answersKey], after)
		kept, err := readCards(files[cardsKey])
		if err != nil || len(kept.cards) == 0 {
			t.Errorf("seed %d: no cards (%v)", seed, err)
		}
		for id, c := range kept.cards {
			if !c.LastReview.After(at) {
				t.Errorf("seed %d: card %s is from before "+
					"the reset", seed, id)
			}
		}
		m := gameProgress(t, files)
		n := strings.Count(files[bonusKey], "\n")
		if m.Stars != n {
			t.Errorf("seed %d: %d stars, want %d",
				seed, m.Stars, n)
		}
		if m.StreakDays != 1 || m.BrokenDays != 0 {
			t.Errorf("seed %d: streak %d, broken %d; want 1, 0",
				seed, m.StreakDays, m.BrokenDays)
		}
	}
}

// FuzzMerge tries files that no game would write: nothing may crash the
// server, and what was merged, merged again, is the same.
func FuzzMerge(f *testing.F) {
	whole := wholeFiles()
	f.Add(whole[answersKey], whole[progressKey], whole[cardsKey],
		"", "{}", "{}")
	f.Add("x\n"+whole[answersKey], `{"streakDays":3,"streakLast":"`+
		fri+`","resetAt":"2026-12-18T09:00:01Z"}`, `{"cards":null}`,
		whole[answersKey]+"y", `{"weeklyTests":[{"day":"x"}]}`, "")
	f.Fuzz(func(t *testing.T, log1, progress1, cards1,
		log2, progress2, cards2 string) {
		a := doc(t, "", map[string]string{answersKey: log1,
			progressKey: progress1, cardsKey: cards1})
		b := doc(t, "", map[string]string{answersKey: log2,
			progressKey: progress2, cardsKey: cards2})
		got, err := mergeDocuments(a, b, nil, "")
		if err != nil {
			return // it says so, and nothing is written
		}
		again, err := mergeDocuments(got, b, nil, "")
		if err != nil || string(again) != string(got) {
			t.Errorf("again: %s (%v)\nwant %s", again, err, got)
		}
	})
}
