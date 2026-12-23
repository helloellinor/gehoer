package game

// Two exercises have a page of their own beside the one all the others
// share: the whole and half steps (wholehalfsteps.go) and the key
// signatures (keysignatures.go). These checks pin what the two do today,
// so that they can be moved: which questions a lesson asks, what sounds,
// what counts as right, and what is saved.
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
)

// checker gathers what the checks that TestMain runs in one window find
// wrong. name is what is tried now, and stands first in each line.
type checker struct {
	tr    *tracer
	g     *Game
	name  string
	found []string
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
	c.keySigLessons()
	c.keySigFirst()
	c.keySigNames()
	c.keySigAnswers()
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
	c.g.keySig = keySigQuestion{} // as in a game just opened
	c.g.startKeySig(c.tr.program(id), n)
}

// queued are the tones waiting on one of the two pages: each pitch, and
// the seconds until it sounds.
func (c *checker) queued() (midis []int, waits []float64) {
	for _, t := range c.g.later {
		midis = append(midis, t.midi)
		waits = append(waits, round3(t.at-c.tr.now))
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
		if c.g.Screen != commons.ScreenStep || c.g.step.asked != 0 {
			c.wrongf("opens as %v, %+v", c.g.Screen, c.g.step)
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
		c.g.newStepQuestion()
		q := c.g.step
		midis, waits := c.queued()
		if !slices.Equal(waits, []float64{0.15, 0.65}) {
			c.wrongf("%v sound after %v s", midis, waits)
			return heard
		}
		up := midis[1] - midis[0]
		size := max(up, -up)
		if size != 1 && size != 2 || q.shown ||
			c.g.stepIsHalf() != (size == 1) || q.down != (up < 0) {
			c.wrongf("%v sound for %+v", midis, q)
		}
		if size == 1 {
			halves++
		}
		if up < 0 {
			downs++
		}
		clef := 0
		if q.bass {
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
		g := c.g
		g.step.d, g.step.down = a.d, true
		goal := g.Progress.GoalDone
		g.answerStep(a.said)
		g.answerStep(!a.said) // too late
		want := stepQuestion{d: a.d, down: true, shown: true,
			choseHalf: a.said, asked: 1, right: a.right}
		if g.step != want {
			c.wrongf("%+v, want %+v", g.step, want)
		}
		if got := g.Progress.GoalDone - goal; got != a.right {
			c.wrongf("counts %d to the day, want %d", got, a.right)
		}
		if midis, _ := c.queued(); !slices.Equal(midis, a.again) {
			c.wrongf("then sounds %v, want %v", midis, a.again)
		}
		isHalf := a.d == fromE
		if m := g.stepAnswerMood(isHalf); m != control.Right {
			c.wrongf("the true answer has mood %v", m)
		}
		if m := g.stepAnswerMood(!isHalf); m != a.other {
			c.wrongf("the other has mood %v, want %v", m, a.other)
		}
		c.tr.now += 0.3 // each tone sounds in its time
		if g.pumpLater(); len(g.later) != 1 {
			c.wrongf("%d tones wait after 0.3 s", len(g.later))
		}
		g.newStepQuestion()
		if q := g.step; q.shown || q.asked != 1 || q.right != a.right {
			c.wrongf("the next begins as %+v", q)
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
			shut := c.g.keySigMood(p) == control.Disabled
			if c.g.keySigIn(p) != in || shut == in {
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
		was := c.g.keySig
		c.g.playLater(60, 1)
		c.g.newKeySigQuestion()
		q := c.g.keySig
		if q.place == was.place || q.toSign == was.toSign ||
			q.shown || len(c.g.later) != 0 {
			c.wrongf("%+v after %+v, %d tones", q, was,
				len(c.g.later))
			return came
		}
		if q.minor {
			minors++
			came[1][q.place] = true
		} else {
			came[0][q.place] = true
		}
	}
	if !aboutHalf(minors, draws) {
		c.wrongf("%d minor of %d", minors, draws)
	}
	return came
}

// keySigFirst pins what looks like a fault: the very first question after
// the game is opened is never C or a. The key asked last is left out, and
// before there is one, it counts as C (place 0).
//
// To be decided apart: a change here is to be meant.
func (c *checker) keySigFirst() {
	came, ways := map[int]bool{}, map[bool]bool{}
	c.open(keySigsID, 0)
	for range 200 {
		c.g.keySig = keySigQuestion{}
		c.g.startKeySig(c.g.program, 0)
		came[c.g.keySig.place] = true
		ways[c.g.keySig.toSign] = true
	}
	got := slices.Sorted(maps.Keys(came))
	if !slices.Equal(got, []int{1, 11}) {
		c.wrongf("begins with %v; until now 1 and 11, never 0", got)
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
	q := &c.g.keySig
	for toSign, want := range map[bool][]string{
		true: signs, false: keys,
	} {
		q.toSign = toSign
		var got []string
		for _, b := range c.g.keySigSpots() {
			got = append(got, b.Label)
		}
		if !slices.Equal(got, want) {
			c.wrongf("the discs say %q, want %q", got, want)
		}
	}
	q.place = 9
	for minor, want := range map[bool]string{
		false: "Ess-dur", true: "c-moll",
	} {
		q.minor = minor
		if got := c.g.keySigName(); got != want {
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
		g := c.g
		g.keySig = keySigQuestion{place: asked}
		goal := g.Progress.GoalDone
		g.answerKeySig(a.place, a.minor)
		if got := g.Progress.GoalDone - goal; got != a.right {
			c.wrongf("counts %d to the day, want %d", got, a.right)
		}
		if !g.keySig.shown || len(g.later) != 8 {
			c.wrongf("shown %v, %d tones", g.keySig.shown,
				len(g.later))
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
			if m := g.keySigMood(i); m != want {
				c.wrongf("disc %d is %v, want %v", i, m, want)
			}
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
		c.g.keySig.place, c.g.keySig.minor = place, ring == 1
		c.g.playKeySigScale()
		c.g.playKeySigScale() // again: it begins anew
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
	place := g.keySig.place
	if !right {
		place = (place + 1) % 12
	}
	if id == stepsID {
		g.answerStep(g.stepIsHalf() == right)
	} else {
		g.answerKeySig(place, false)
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
