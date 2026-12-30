package game

// Two exercises have a page of their own beside the one all the others
// share: the whole and half steps (internal/ladder) and the key
// signatures (internal/signature). These checks hold what the two do:
// which questions a lesson asks, what sounds, what counts as right, and
// what is saved.
//
// The questions are drawn by chance. The chance is seeded, so a run is
// like the one before it, and what is wanted holds for any seed: whether
// a thing ever comes, and roughly how often. So a move that draws in
// another order does not fail here.
//
// They need a window and the sound, so TestMain makes them. The taps and
// keys themselves are not tried: no test here can press a button.

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/ladder"
	"gehoer/internal/signature"
)

// checker gathers what the checks that TestMain runs in one window find
// wrong. name is what is tried now, and stands first in each line.
type checker struct {
	tr    *tracer
	g     *Game
	name  string
	found []string
	// rules looks at each frame of the rounds, where it is set
	rules *threeRules
}

// wrongf notes a fault in what is tried now.
func (c *checker) wrongf(format string, args ...any) {
	c.found = append(c.found, c.name+": "+fmt.Sprintf(format, args...))
}

// ownPagesMade is what TestMain found wrong with the two pages.
var ownPagesMade []string

// makeOwnPages runs the checks of both pages in one window.
func makeOwnPages() []string {
	tr, done, fault := openTracer()
	defer done()
	if fault != "" {
		return []string{fault}
	}
	c := &checker{tr: tr, g: tr.g}
	c.stepLessons()
	c.stepAnswers()
	c.stepAway()
	c.keySigLessons()
	c.keySigFirst()
	c.keySigNames()
	c.keySigAnswers()
	c.keySigOnce()
	c.keySigAway()
	c.keySigScales()
	c.ownPagesSave()
	return c.found
}

// The two pages do as the checks say.
func TestOwnPages(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the pages need a window: " + windowSkip)
	}
	for _, w := range ownPagesMade {
		t.Error(w)
	}
}

// The two programs' names.
const (
	stepsID   = "tonestige"
	keySigsID = "forteikn"
)

// open starts lesson n of one of the two, with nothing saved.
func (c *checker) open(id string, n int) {
	c.name = fmt.Sprintf("%s, lesson %d", id, n+1)
	c.tr.name = c.name
	c.tr.fresh()
	if id == stepsID {
		c.g.startStep(c.tr.program(id), n)
		return
	}
	// as in a game just opened
	c.g.signaturePage.Question = signature.Question{}
	c.g.startKeySig(c.tr.program(id), n)
}

// queued are the tones waiting on one of the two pages: each pitch, and
// the seconds until it sounds.
func (c *checker) queued() (midis []int, waits []float64) {
	for _, t := range c.g.Timeline.Events {
		midis = append(midis, t.Midi)
		waits = append(waits, round3(t.At-c.tr.now))
	}
	return midis, waits
}

// aboutHalf reports whether n of all is near enough one half, by far
// more than chance ever strays in the many draws made here.
func aboutHalf(n, all int) bool {
	return math.Abs(float64(n)/float64(all)-0.5) < 0.1
}

// whiteKeys are the white keys from one pitch to another, both with.
func whiteKeys(from, to int) (keys []int) {
	for m := from; m <= to; m++ {
		if slices.Contains(drill.MajorSemis[:], m%12) {
			keys = append(keys, m)
		}
	}
	return keys
}

// stepLessons: lesson 1 is in the G clef, 2 in the F clef and 3 in
// either. Every pair of neighbours within two ledger lines comes.
func (c *checker) stepLessons() {
	inG, inF := whiteKeys(57, 84), whiteKeys(36, 64) // A3–C6, C2–E4
	for n, want := range [][2][]int{
		{inG, nil}, {nil, inF}, {inG, inF},
	} {
		c.open(stepsID, n)
		q := c.g.ladderPage.Question
		if c.g.Screen != commons.ScreenStep || q.Asked != 0 {
			c.wrongf("opens as %v, %+v", c.g.Screen, q)
		}
		got := c.stepDraws()
		for clef, keys := range want {
			heard := slices.Sorted(maps.Keys(got[clef]))
			if !slices.Equal(heard, keys) {
				c.wrongf("clef %d has %v, want %v", clef, heard,
					keys)
			}
		}
	}
}

// stepDraws asks many questions and gives the tones heard, in the G clef
// and in the F clef. Half and whole steps are to come equally often,
// though there are more whole ones, and up as often as down.
func (c *checker) stepDraws() (heard [2]map[int]bool) {
	const draws = 1000
	heard = [2]map[int]bool{{}, {}}
	halves, downs := 0, 0
	for range draws {
		c.g.ladderPage.Ask()
		q := c.g.ladderPage.Question
		midis, waits := c.queued()
		if !slices.Equal(waits, []float64{0.15, 0.65}) {
			c.wrongf("%v sound after %v s", midis, waits)
			return heard
		}
		up := midis[1] - midis[0]
		size := max(up, -up)
		if size != 1 && size != 2 || q.Shown ||
			q.IsHalf() != (size == 1) || q.Down != (up < 0) {
			c.wrongf("%v sound for %+v", midis, q)
		}
		if size == 1 {
			halves++
		}
		if up < 0 {
			downs++
		}
		clef := 0
		if q.Bass {
			clef = 1
		}
		heard[clef][midis[0]], heard[clef][midis[1]] = true, true
	}
	if !aboutHalf(halves, draws) || !aboutHalf(downs, draws) {
		c.wrongf("%d halves, %d down of %d", halves, downs, draws)
	}
	return heard
}

// stepAnswers: a right answer counts, a wrong one does not; either way
// the pair sounds again, and only the first answer is taken.
func (c *checker) stepAnswers() {
	// C to D is a whole step, E to F a half
	const fromC, fromE = 28, 30
	whole, half := []int{62, 60}, []int{65, 64} // both down
	for _, a := range []struct {
		d     int
		said  bool // that it is a half step
		right int
		again []int
		other control.Mood // of the answer that is not true
	}{
		{fromC, false, 1, whole, control.Neutral},
		{fromC, true, 0, whole, control.Wrong},
		{fromE, true, 1, half, control.Neutral},
		{fromE, false, 0, half, control.Wrong},
	} {
		c.open(stepsID, 0)
		c.name = fmt.Sprintf("step from %d, half %v", a.d, a.said)
		g, p := c.g, &c.g.ladderPage
		p.Question.Low, p.Question.Down = a.d, true
		goal := g.Progress.GoalDone
		p.Answer(a.said)
		p.Answer(!a.said) // too late
		want := ladder.Question{Low: a.d, Down: true, Shown: true,
			SaidHalf: a.said, Asked: 1, Right: a.right}
		if p.Question != want {
			c.wrongf("%+v, want %+v", p.Question, want)
		}
		if got := g.Progress.GoalDone - goal; got != a.right {
			c.wrongf("counts %d to the day, want %d", got, a.right)
		}
		if midis, _ := c.queued(); !slices.Equal(midis, a.again) {
			c.wrongf("then sounds %v, want %v", midis, a.again)
		}
		isHalf := a.d == fromE
		if m := p.Mood(isHalf); m != control.Right {
			c.wrongf("the true answer has mood %v", m)
		}
		if m := p.Mood(!isHalf); m != a.other {
			c.wrongf("the other has mood %v, want %v", m, a.other)
		}
		c.tr.now += 0.3 // each tone sounds in its time
		if g.PumpLater(); len(g.Timeline.Events) != 1 {
			c.wrongf("%d tones wait after 0.3 s",
				len(g.Timeline.Events))
		}
		p.Ask()
		q := p.Question
		if q.Shown || q.Asked != 1 || q.Right != a.right {
			c.wrongf("the next begins as %+v", q)
		}
	}
}

// away leaves the game without a frame for a minute, as when the player is
// in another app, and gives what waits to sound on the first frame back.
func (c *checker) away() (midis []int, waits []float64) {
	c.g.frameAt = c.tr.now // the last frame before
	c.tr.now += 60
	c.g.comeBack()
	return c.queued()
}

// stepAway: a pair broken off is asked again from its start, the same
// one, and counts nothing. One heard to its end is not, and nor is what
// sounds after an answer.
func (c *checker) stepAway() {
	c.open(stepsID, 0)
	g, p := c.g, &c.g.ladderPage
	for _, a := range []struct {
		name     string
		answered bool
		after    float64 // seconds from the pair is queued
		again    bool
	}{
		{"before the first tone", false, 0.1, true},
		{"between the two", false, 0.3, true},
		{"when both are heard", false, 1, false},
		{"answered, between the two", true, 0.3, false},
	} {
		c.name = "step, away " + a.name
		p.Ask()
		if a.answered {
			p.Answer(true)
		}
		want, _ := c.queued()
		c.tr.now += a.after
		g.PumpLater()
		was := p.Question
		midis, waits := c.away()
		if p.Question != was {
			c.wrongf("%+v, was %+v", p.Question, was)
		}
		if !a.again {
			if len(midis) != 0 {
				c.wrongf("%v sound, want none", midis)
			}
			continue
		}
		if !slices.Equal(midis, want) ||
			!slices.Equal(waits, []float64{0.15, 0.65}) {
			c.wrongf("%v sound after %v s, want %v", midis, waits,
				want)
		}
	}
}

// keySigLessons: each lesson has its keys, in major and minor alike.
func (c *checker) keySigLessons() {
	for n, want := range [][]int{ // places on the circle, C is 0
		{0, 1, 11},
		{0, 1, 2, 3, 9, 10, 11},
		{0, 1, 2, 3, 4, 5, 7, 8, 9, 10, 11},
		{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11},
	} {
		c.open(keySigsID, n)
		if c.g.Screen != commons.ScreenKeySig {
			c.wrongf("opens as %v", c.g.Screen)
		}
		for ring, came := range c.keySigDraws() {
			got := slices.Sorted(maps.Keys(came))
			if !slices.Equal(got, want) {
				c.wrongf("ring %d has %v, want %v", ring, got,
					want)
			}
		}
		for p := range 12 {
			in := slices.Contains(want, p)
			page := &c.g.signaturePage
			shut := page.Mood(p) == control.Disabled
			if page.Holds(p) != in || shut == in {
				c.wrongf("place %d: want in %v, shut is %v", p,
					in, shut)
			}
		}
	}
}

// keySigDraws asks many questions and gives the places that came, in
// major and in minor. The question turns each time, no place comes twice
// in a row, and the tones of the last answer are let go.
func (c *checker) keySigDraws() (came [2]map[int]bool) {
	const draws = 1200
	came = [2]map[int]bool{{}, {}}
	minors := 0
	for range draws {
		was := c.g.signaturePage.Question
		c.g.PlayLater(60, 1)
		c.g.signaturePage.Ask()
		q := c.g.signaturePage.Question
		if q.Place == was.Place || q.ToSign == was.ToSign ||
			q.Shown || len(c.g.Timeline.Events) != 0 {
			c.wrongf("%+v after %+v, %d tones", q, was,
				len(c.g.Timeline.Events))
			return came
		}
		if q.Minor {
			minors++
			came[1][q.Place] = true
		} else {
			came[0][q.Place] = true
		}
	}
	if !aboutHalf(minors, draws) {
		c.wrongf("%d minor of %d", minors, draws)
	}
	return came
}

// keySigFirst: the very first question after the game is opened may be any
// key of the lesson, C and a too, and goes either way. The key asked last
// is left out, but before there is one, none is.
func (c *checker) keySigFirst() {
	came, ways := map[int]bool{}, map[bool]bool{}
	c.open(keySigsID, 0)
	q := &c.g.signaturePage.Question
	for range 200 {
		*q = signature.Question{}
		c.g.startKeySig(c.g.program, 0)
		came[q.Place] = true
		ways[q.ToSign] = true
	}
	got := slices.Sorted(maps.Keys(came))
	if !slices.Equal(got, []int{0, 1, 11}) {
		c.wrongf("begins with %v, want 0, 1 and 11", got)
	}
	if len(ways) != 2 {
		c.wrongf("begins one way only")
	}
}

// keySigNames: what the discs say, and the name of a key.
func (c *checker) keySigNames() {
	c.open(keySigsID, 3)
	signs := []string{"ingen", "1 kryss", "2 kryss", "3 kryss",
		"4 kryss", "5 kryss", "6 kryss", "5 b", "4 b", "3 b", "2 b",
		"1 b"}
	keys := []string{"C", "G", "D", "A", "E", "H", "Fiss", "Dess",
		"Ass", "Ess", "B", "F",
		"a", "e", "h", "fiss", "ciss", "giss", "ess", "b", "f", "c",
		"g", "d"}
	page := &c.g.signaturePage
	q := &page.Question
	for toSign, want := range map[bool][]string{
		true: signs, false: keys,
	} {
		q.ToSign = toSign
		var got []string
		for _, b := range page.Discs() {
			got = append(got, b.Label)
		}
		if !slices.Equal(got, want) {
			c.wrongf("the discs say %q, want %q", got, want)
		}
	}
	q.Place = 9
	for minor, want := range map[bool]string{
		false: "Ess-dur", true: "c-moll",
	} {
		q.Minor = minor
		if got := page.KeyName(); got != want {
			c.wrongf("the key is %q, want %q", got, want)
		}
	}
}

// keySigAnswers: the place is what is right or wrong, so a key's relative
// counts as the key, and the two are lit together.
func (c *checker) keySigAnswers() {
	const asked = 2 // D major, which shares its signs with b minor
	for _, a := range []struct {
		name  string
		place int
		minor bool
		right int
		wrong int // the disc lit as wrong, -1 for none
	}{
		{"the key", asked, false, 1, -1},
		{"its relative", asked, true, 1, -1},
		{"another key", 3, false, 0, 3},
		{"another minor key", 3, true, 0, 15},
	} {
		c.open(keySigsID, 1)
		c.name = "signature answered by " + a.name
		g, page := c.g, &c.g.signaturePage
		page.Question = signature.Question{Place: asked}
		goal := g.Progress.GoalDone
		page.Answer(a.place, a.minor)
		if got := g.Progress.GoalDone - goal; got != a.right {
			c.wrongf("counts %d to the day, want %d", got, a.right)
		}
		if !page.Question.Shown || len(g.Timeline.Events) != 8 {
			c.wrongf("shown %v, %d tones", page.Question.Shown,
				len(g.Timeline.Events))
		}
		for i := range 24 { // both rings
			want := control.Neutral
			p := i % 12
			switch {
			case p >= 4 && p <= 8: // not in the lesson
				want = control.Disabled
			case p == asked:
				want = control.Right
			case i == a.wrong:
				want = control.Wrong
			}
			if m := page.Mood(i); m != want {
				c.wrongf("disc %d is %v, want %v", i, m, want)
			}
		}
	}
}

// keySigOnce: a question is answered once. A second answer, right or
// wrong, counts nothing, moves nothing and does not begin the scale anew.
func (c *checker) keySigOnce() {
	c.open(keySigsID, 1)
	c.name = "signature answered twice"
	g, page := c.g, &c.g.signaturePage
	page.Question = signature.Question{Place: 2}
	goal := g.Progress.GoalDone
	page.Answer(3, false) // wrong
	c.tr.now += 0.3
	g.PumpLater() // the first tone of the scale has sounded
	first, _ := c.queued()
	for _, place := range []int{2, 4} {
		was := page.Question
		page.Answer(place, true)
		if page.Question != was {
			c.wrongf("%+v, was %+v", page.Question, was)
		}
	}
	if got := g.Progress.GoalDone - goal; got != 0 {
		c.wrongf("counts %d to the day, want 0", got)
	}
	if then, _ := c.queued(); len(first) != 7 ||
		!slices.Equal(then, first) {
		c.wrongf("%v wait, then %v, want the same 7", first, then)
	}
}

// keySigAway: a question here is read, and only the scale after the answer
// sounds. So one broken off is left out, as the difference after a wrong
// answer is, and the answer stands; an open question waits as it was.
func (c *checker) keySigAway() {
	c.open(keySigsID, 1)
	g, page := c.g, &c.g.signaturePage
	for _, answered := range []bool{false, true} {
		c.name = fmt.Sprintf("signature, away, answered %v", answered)
		page.Ask()
		if answered {
			page.Answer(page.Question.Place, false)
			c.tr.now += 0.3
			g.PumpLater() // the first of its eight tones
			if len(g.Timeline.Events) != 7 {
				c.wrongf("%d tones wait, want 7",
					len(g.Timeline.Events))
			}
		}
		was := page.Question
		if midis, _ := c.away(); len(midis) != 0 {
			c.wrongf("%v sound, want none", midis)
		}
		if page.Question != was {
			c.wrongf("%+v, was %+v", page.Question, was)
		}
	}
}

// keySigScales: the scale of every key, from which tone and how fast.
func (c *checker) keySigScales() {
	c.open(keySigsID, 3)
	tonics := [2][12]int{ // round the circle from C, and from a
		{60, 55, 62, 57, 64, 59, 66, 61, 56, 63, 58, 65},
		{57, 64, 59, 66, 61, 56, 63, 58, 65, 60, 55, 62},
	}
	steps := [2][]int{
		{0, 2, 4, 5, 7, 9, 11, 12},
		{0, 2, 3, 5, 7, 8, 10, 12}, // the natural minor
	}
	times := []float64{0.15, 0.45, 0.75, 1.05, 1.35, 1.65, 1.95, 2.25}
	for i := range 24 {
		ring, place := i/12, i%12
		page := &c.g.signaturePage
		page.Question.Place, page.Question.Minor = place, ring == 1
		page.PlayScale()
		page.PlayScale() // again: it begins anew
		var want []int
		for _, s := range steps[ring] {
			want = append(want, tonics[ring][place]+s)
		}
		midis, waits := c.queued()
		if !slices.Equal(midis, want) || !slices.Equal(waits, times) {
			c.wrongf("disc %d plays %v after %v, want %v", i, midis,
				waits, want)
		}
	}
}

// ownPagesSave: a right answer counts to the day, and nothing else is
// saved: no line in the log of answers, no card, no result.
func (c *checker) ownPagesSave() {
	day := []string{"goalDone"}
	first := []string{"goalDone", "streakDays", "streakLast"}
	for _, id := range []string{stepsID, keySigsID} {
		c.saves(id, false, true, nil)
		c.saves(id, true, false, day)
		c.saves(id, true, true, first)
	}
}

// saves answers once, and wants just these fields of the progress
// changed in the file. first: nothing was answered right that day.
func (c *checker) saves(id string, right, first bool, want []string) {
	c.open(id, 0)
	c.name = fmt.Sprintf("%s, right %v, first %v", id, right, first)
	g := c.g
	if first {
		g.Progress.StreakLast = ""
	}
	g.Progress.Save()
	dir := filepath.Dir(g.Cards.LogPath)
	before := savedProgress(dir)
	place := g.signaturePage.Question.Place
	if !right {
		place = (place + 1) % 12
	}
	if id == stepsID {
		p := &g.ladderPage
		p.Answer(p.Question.IsHalf() == right)
	} else {
		g.signaturePage.Answer(place, false)
	}
	after := savedProgress(dir)
	var changed []string
	for k, v := range after {
		if !reflect.DeepEqual(v, before[k]) {
			changed = append(changed, k)
		}
	}
	slices.Sort(changed)
	if len(after) < len(before) || !slices.Equal(changed, want) {
		c.wrongf("changes %v, want %v", changed, want)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 {
		c.wrongf("saves the files %v (%v)", files, err)
	}
	if len(g.Cards.Cards) != 0 || len(g.results) != 0 {
		c.wrongf("makes %d cards and %d results",
			len(g.Cards.Cards), len(g.results))
	}
}

// savedProgress is what stands in the player's progress, saved in dir.
func savedProgress(dir string) map[string]any {
	saved := map[string]any{}
	data, err := os.ReadFile(filepath.Join(dir, "framgang.json"))
	if err == nil {
		err = json.Unmarshal(data, &saved)
	}
	if err != nil {
		return map[string]any{"unreadable": err.Error()}
	}
	return saved
}
