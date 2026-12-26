package main

// What the answers tell of hearing, for one player or for all together.
//
// Every number here is counted from svar.jsonl and bonus.jsonl
// (answers.go) each time a page is asked for; nothing is kept. They tell
// what was answered, and never why: a slip of the finger, a guess and a
// real mix-up look the same. Nor do they tell what was easy, for the
// game chooses what to ask, and asks more for what goes wrong.
//
// Since 2026-12-23 (commit 799702f) a question of Spel whose time ran out
// is an answer too, a wrong one with nothing chosen. Before that it was not
// in the log at all. So from the first version published after it there are
// more answers, and a smaller share of them right, in Spel and in all that
// has Spel in it, though nobody hears worse.

import (
	"cmp"
	"maps"
	"slices"
	"time"

	"gehoer/internal/drill"
)

// analysis is all that is counted from the logs.
type analysis struct {
	Player      string // "" for all
	Answers     int
	First, Last time.Time
	Kinds       []*kindStats // only those that were asked for
	Registers   []row        // for intervals only
	Replays     []row        // by times played again: 0, 1, 2+
	Sources     []row        // where in the game
	Devices     []row
	Days        []dayShare // those with an answer, the oldest first
	InUTC       int        // answers whose day is that of UTC
	Tones       []*toneStats
	ToneShare   share // tone names given right, late ones too
	Suggestions suggestions
	Unread      int // lines of the logs that are not counted (parseLog)
}

// Period is from the first answer to the last, in words.
func (a *analysis) Period() string {
	if a.First.IsZero() {
		return ""
	}
	return a.First.Format("2.1.") + "–" + a.Last.Format("2.1.2006")
}

// dayShare is one day's answers.
type dayShare struct {
	Date  string // by the player's clock, where it is known
	Gap   int    // days with no answer since the one before
	Share share
}

// kindStats is all about one kind of question (intervals, chords …).
type kindStats struct {
	Name   string
	Share  share
	Shapes []*shapeStats // by the shape's number, unasked ones too
	// Matrix is the grid of mix-ups, [heard][answered], for the
	// intervals. nil when none of them was mixed up, and for the other
	// kinds, which have MixUps shown instead.
	Matrix [][]int
	Header []gridName // of the grid, both ways
	MixUps []mixUp    // the most common, at most mixUpsKept

	wrong map[confusion]int // every wrong answer
}

// gridName is an interval at the edge of the grid: v6, vesle sekst.
type gridName struct{ Short, Name string }

// shapeStats is what is known of one shape (vesle sekst, say).
type shapeStats struct {
	Name   string
	Share  share
	Styles [len(styleNames)]share
	// Thinking is the median time from the tones to the answer, in
	// milliseconds, right and wrong ones alike.
	Thinking int

	times []int
}

// confusion is one shape taken for another, by their numbers.
type confusion struct{ heard, answered int }

// mixUp is the same by name, and how many times it happened.
type mixUp struct {
	Heard, Answered string
	Times           int
}

// mixUpsKept is how many mix-ups of a kind are shown.
const mixUpsKept = 8

// longestThinking, in milliseconds: one who takes longer has gone to
// make coffee, and the time is not counted. The answer is.
const longestThinking = 60000

// analyse counts all from the logs. player is the one they belong to, ""
// for all.
func analyse(player string, l logs) *analysis {
	t := newTally()
	for _, list := range l.answers {
		for _, a := range list {
			t.add(a)
		}
	}
	out := &analysis{
		Player:    player,
		Answers:   t.answers,
		InUTC:     t.inUTC,
		First:     t.first,
		Last:      t.last,
		Kinds:     t.kindList(),
		Registers: t.registers.rows("djupt", "lågt", "midt", "høgt"),
		Replays:   t.replays.rows("0", "1", "2+"),
		Sources:   t.sources.rows(append(sources, other)...),
		Devices:   t.devices.rows(devices...),
	}
	for _, lines := range l.unread {
		out.Unread += lines
	}
	before := ""
	for _, d := range t.days.rows() { // the alphabet is the calendar
		out.Days = append(out.Days, dayShare{Date: d.Name,
			Gap: daysBetween(before, d.Name), Share: d.Share})
		before = d.Name
	}
	out.Tones, out.ToneShare = countTones(l.tones)
	out.Suggestions = suggest(t.kinds[kindInterval], out.Tones,
		l.answers)
	return out
}

// sources are what the page calls the places in the game, in the order
// they are shown. Any name the game does not write is counted as «anna»,
// so that no one can fill the page with rows of their own making.
var sources = []string{"leksjon", "spel", "fri", "repetisjon",
	"vekeprøve"}

const other = "anna"

// sourceName is one of them, by the name in the log.
func sourceName(name string) string {
	if name == "weeklyTest" {
		return "vekeprøve"
	}
	if slices.Contains(sources, name) {
		return name
	}
	return other
}

// tally is the counting while it goes on, answer by answer.
type tally struct {
	answers     int
	inUTC       int
	first, last time.Time
	kinds       [kindDegree + 1]*kindStats

	registers, replays, sources, devices, days shares
}

func newTally() *tally {
	t := &tally{registers: shares{}, replays: shares{},
		sources: shares{}, devices: shares{}, days: shares{}}
	for kind := range t.kinds {
		t.kinds[kind] = &kindStats{Name: kindNames[kind],
			wrong: map[confusion]int{}}
	}
	return t
}

// add counts one answer everywhere it belongs. It must be a sound one
// (answer.sound), for its numbers are used as places in lists.
func (t *tally) add(a answer) {
	right := a.right()
	t.answers++
	if t.first.IsZero() || a.Time.Before(t.first) {
		t.first = a.Time
	}
	if a.Time.After(t.last) {
		t.last = a.Time
	}
	t.kinds[a.Kind].add(a)

	if a.Kind == kindInterval {
		t.registers.add(register(a.Root), right)
	}
	t.replays.add(replayed(a.Replays), right)
	if a.Source != "" {
		t.sources.add(sourceName(a.Source), right)
	}
	if name := deviceName(a); name != "" {
		t.devices.add(name, right)
	}
	t.days.add(a.date(), right)
	if inUTC(a.Time) {
		t.inUTC++
	}
}

// replayed is the times an answer's tones were played again, in three
// groups.
func replayed(times int) string {
	switch {
	case times == 1:
		return "1"
	case times > 1:
		return "2+"
	}
	return "0"
}

// add counts one answer of this kind.
func (k *kindStats) add(a answer) {
	right := a.right()
	k.Share.add(right)

	for len(k.Shapes) <= a.Shape {
		k.Shapes = append(k.Shapes,
			&shapeStats{Name: shapeName(a.Kind, len(k.Shapes))})
	}
	s := k.Shapes[a.Shape]
	s.Share.add(right)
	s.Styles[a.Style].add(right)
	if a.Millis > 0 && a.Millis < longestThinking {
		s.times = append(s.times, a.Millis)
	}

	if !right && a.Chosen >= 0 {
		k.wrong[confusion{a.Shape, a.Chosen}]++
	}
}

// kindList is the kinds that were asked for, with what can only be
// found when all is counted.
func (t *tally) kindList() []*kindStats {
	var out []*kindStats
	for kind, k := range t.kinds {
		if k.Share.All == 0 {
			continue
		}
		for _, s := range k.Shapes {
			s.Thinking = median(s.times)
		}
		k.MixUps = commonMixUps(kind, k.wrong)
		if kind == kindInterval {
			k.Matrix, k.Header = grid(k.wrong)
		}
		out = append(out, k)
	}
	return out
}

// commonMixUps names the wrong answers that were given most. They are
// counts alone: a shape asked for often has more of them than one asked
// for once, also when it is heard better. Those given equally often come
// in the game's own order of the shapes, so the same ones are always
// kept.
func commonMixUps(kind int, wrong map[confusion]int) []mixUp {
	pairs := slices.SortedFunc(maps.Keys(wrong),
		func(a, b confusion) int {
			return cmp.Or(cmp.Compare(wrong[b], wrong[a]),
				cmp.Compare(a.heard, b.heard),
				cmp.Compare(a.answered, b.answered))
		})
	var out []mixUp
	for _, c := range pairs[:min(len(pairs), mixUpsKept)] {
		out = append(out, mixUp{
			Heard:    shapeName(kind, c.heard),
			Answered: shapeName(kind, c.answered),
			Times:    wrong[c],
		})
	}
	return out
}

// grid lays the wrong answers out with what was heard down the side and
// what was answered along the top, and gives the intervals in it. The
// twelve told apart by ear are always there. The others, augmented and
// diminished, are only there when they are mixed up, for with all of them
// the grid would be mostly empty. It is nil when there is nothing to lay
// out.
func grid(wrong map[confusion]int) ([][]int, []gridName) {
	if len(wrong) == 0 {
		return nil, nil
	}
	mixedUp := map[int]bool{}
	for c := range wrong {
		mixedUp[c.heard], mixedUp[c.answered] = true, true
	}
	var shapes []int
	var names []gridName
	for shape, name := range intervalNames {
		if shape < drill.Heard || mixedUp[shape] {
			shapes = append(shapes, shape)
			names = append(names,
				gridName{intervalShort[shape], name})
		}
	}
	var out [][]int
	for _, heard := range shapes {
		var line []int
		for _, answered := range shapes {
			line = append(line, wrong[confusion{heard, answered}])
		}
		out = append(out, line)
	}
	return out, names
}
