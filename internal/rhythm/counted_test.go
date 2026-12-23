package rhythm

import (
	"math"
	"slices"
	"testing"

	"gehoer/internal/drill"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Each rhythm answered counts towards the day once, right or wrong. One
// heard again, one only listened to and one left unanswered do not.
func TestCounted(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the cards' own file
	tr := newTracer(t)
	check := func(what string, want ...bool) {
		t.Helper()
		if !slices.Equal(tr.counted, want) {
			t.Errorf("%s: counted %v, want %v", what, tr.counted,
				want)
		}
		tr.counted = nil
	}

	tr.begin("a lesson")
	tr.stage("halves", drill.StepHear, false)
	tr.strike(0.02, 0, false)
	check("a bar in time", true)
	again, _, _, _ := tr.parts()
	tr.tap(again)
	tr.state(rhythmDone)
	check("heard again")
	tr.key(rl.KeyEnter)
	tr.strike(0.02, 1, false)
	check("a stroke too few", false)

	tr.begin("listening")
	tr.stage("halves", drill.StepHear, true)
	tr.state(rhythmDone)
	tr.key(rl.KeyEnter)
	check("listened to")

	tr.begin("left unanswered")
	tr.stage("halves", drill.StepHear, false)
	tr.state(rhythmWaits)
	tr.at(tr.now + 5)
	tr.back = true
	tr.frame()
	check("left unanswered")

	tr.begin("a card")
	c := drill.RhythmCard{Task: drill.TaskEcho, Bars: [2][]int{
		{drill.CellTa, drill.CellTaka, drill.CellTa, drill.CellTa}}}
	tr.p.AskCard(drill.RhythmCardID(c), c)
	tr.strike(0.02, 0, false)
	check("a card", true)
	tr.key(rl.KeyEnter) // on to the next: the game counts its board
	check("the card, left behind")
}

// What the game says and shows of an answer, as that the day's goal is
// reached, is over before the next bar begins. The click goes on through
// it, and the bar begins on one of its beats.
func TestCheerFirst(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	tr := newTracer(t)
	tr.begin("the goal is reached")
	tr.stage("halves", drill.StepRead, false)
	tr.strike(0.02, 0, false)
	r := &tr.p.round
	was := r.origin
	tr.cheers = tr.now + 2
	tr.key(rl.KeyEnter)
	if r.at < tr.cheers || r.at > tr.cheers+r.beat {
		t.Errorf("the bar begins at %.2f, want the first beat from "+
			"%.2f", r.at, tr.cheers)
	}
	beats := (r.at - was) / r.beat
	if math.Abs(beats-math.Round(beats)) > 1e-6 {
		t.Errorf("the bar begins %.3f beats from the first click",
			beats)
	}
	if next := r.origin + float64(r.clicks)*r.beat; next <= tr.now ||
		next > tr.now+r.beat {
		t.Errorf("the next click at %.2f, and it is %.2f", next,
			tr.now)
	}
}
