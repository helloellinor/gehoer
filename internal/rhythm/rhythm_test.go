package rhythm

import (
	"slices"
	"testing"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
)

// newPage is a rhythm page on an empty shared state, with no frame
// and no sounds: enough to run and judge a round in a test.
func newPage() *Page {
	return &Page{State: &commons.State{}, Frame: &tracer{}}
}

// A bar is always four beats, never begins with silence, and its
// strokes are those of its cells.
func TestMakeBar(t *testing.T) {
	for i := 0; i < 2000; i++ {
		st := drill.RhythmStages[i%len(drill.RhythmStages)]
		bar := drill.MakeBar(st.Cells)
		beats := 0
		for _, c := range bar {
			beats += drill.Cells[c].Beats
			if drill.Cells[c].Triple != st.Meter.Compound() {
				t.Fatalf("%s: cell %d of the other meter",
					st.Title, c)
			}
		}
		if beats != drill.RhythmBeats {
			t.Fatalf("bar %v is %d beats", bar, beats)
		}
		if bar[0] == drill.CellPause {
			t.Fatalf("bar %v begins with silence", bar)
		}
	}
	// a tie's second note and a rest are not struck
	got := drill.BarOnsets([]int{drill.CellTieTaka, drill.CellPause,
		drill.CellTa})
	want := []float64{0, 0.5, 1.5, 3}
	if len(got) != len(want) {
		t.Fatalf("onsets %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("onsets %v, want %v", got, want)
		}
	}
}

// Strokes are judged on the click (a bar line at 10 s): in time is
// right, one out of time or one too few is wrong, and so is a bar
// begun late (Sak 231).
func TestJudgeRhythm(t *testing.T) {
	judge := func(taps ...float64) bool {
		p := newPage()
		p.round = round{beat: 0.75, at: 10,
			onsets: [2][]float64{{0, 1, 1.5, 2}}}
		for _, b := range taps {
			p.round.taps[drill.HandR] = append(p.round.taps[drill.HandR],
				10+b*0.75)
		}
		p.round.state = rhythmDone
		return p.rhythmRight()
	}
	if !judge(0, 1.1, 1.45, 2.1) {
		t.Error("strokes in time judged wrong")
	}
	if judge(0, 1, 1.8, 2) {
		t.Error("a stroke out of time judged right")
	}
	if judge(0, 1, 2) {
		t.Error("a stroke too few judged right")
	}
	if judge(0.3, 1.3, 1.8, 2.3) {
		t.Error("a bar begun late judged right")
	}
}

// Sixteenths a little off the click are right; one sixteenth half
// its length out is wrong.
func TestJudgeSixteenths(t *testing.T) {
	judge := func(taps ...float64) bool {
		p := newPage()
		p.round = round{beat: 0.9, at: 10,
			onsets: [2][]float64{{0, 0.25, 0.5, 0.75, 1}}}
		for _, b := range taps {
			p.round.taps[drill.HandR] = append(p.round.taps[drill.HandR],
				10+b*0.9)
		}
		return p.rhythmRight()
	}
	if !judge(0, 0.34, 0.59, 0.84, 1.09) {
		t.Error("strokes a little late judged wrong")
	}
	if judge(0, 0.25, 0.63, 0.75, 1) {
		t.Error("a sixteenth half its length late judged right")
	}
}

// A last half note still held is waited for till past its end, and is
// then wrong: it cannot be held without end (Sak 228). A last quarter
// is a tap, and not waited for.
func TestHeldLastNote(t *testing.T) {
	p := newPage()
	r := &p.round
	r.beat, r.at = 1, 10
	r.bars[drill.HandR] = []int{drill.CellTa, drill.CellTa,
		drill.CellTaa}
	r.setLines()
	for i, o := range r.onsets[drill.HandR] {
		r.taps[drill.HandR] = append(r.taps[drill.HandR], 10+o)
		r.lifts[drill.HandR] = append(r.lifts[drill.HandR],
			10+o+r.durs[drill.HandR][i]-0.1)
	}
	end := 2 + 2 + holdTolerance // the half note's end, and the margin
	w := r.wait()
	if w <= end {
		t.Fatalf("judged after %v beats, want past %v", w, end)
	}
	if !p.rhythmRight() {
		t.Error("a bar held its lengths judged wrong")
	}
	r.lifts[drill.HandR][2] = 10 + w // still down as it is judged
	if p.rhythmRight() {
		t.Error("a last half note held too long judged right")
	}
	r.bars[drill.HandR] = []int{drill.CellTa, drill.CellTa,
		drill.CellTa, drill.CellTa}
	r.setLines()
	if w := r.wait(); w != 3.9 {
		t.Errorf("last quarter: judged after %v beats, want 3.9", w)
	}
}

// A half note is held two beats, give or take half a beat; a quarter
// or an eighth is a tap, however long it is held (heldBeats).
func TestHoldRhythm(t *testing.T) {
	judge := func(bar []int, lift float64) bool {
		p := newPage()
		r := &p.round
		r.beat, r.at = 1, 10
		r.bars[drill.HandR] = bar
		r.setLines()
		for i, o := range r.onsets[drill.HandR] {
			l := 0.2 // the others a short tap
			if i == 0 {
				l = lift
			}
			r.taps[drill.HandR] = append(r.taps[drill.HandR], 10+o)
			r.lifts[drill.HandR] = append(r.lifts[drill.HandR],
				10+o+l)
		}
		return p.rhythmRight()
	}
	half := []int{drill.CellTaa, drill.CellTa, drill.CellTa}
	if !judge(half, 1.9) || !judge(half, 1.6) {
		t.Error("a half note held near two beats judged wrong")
	}
	if judge(half, 1.2) || judge(half, 2.8) {
		t.Error("a half note held far from two beats judged right")
	}
	rest := []int{drill.CellTa, drill.CellPause, drill.CellTa, drill.CellTa}
	if !judge(rest, 0.1) || !judge(rest, 1.9) {
		t.Error("a quarter is a tap, however long it is held")
	}
}

// The click goes on whatever the question's state is: one a beat for
// half a minute, through a judged bar too.
func TestClickGoesOn(t *testing.T) {
	p := newPage()
	p.round = round{beat: 0.75}
	for f := 0; f < 30*60; f++ {
		if f == 600 {
			p.round.state = rhythmDone
		}
		p.clickRhythm(float64(f) / 60)
	}
	if n := p.round.clicks; n < 40 || n > 41 {
		t.Errorf("%d clicks in 30 s at 80 a minute, want 40", n)
	}
}

// Each hand's bar is four beats, and hands that go apart get lines
// that differ often enough to be found.
func TestMakeBars(t *testing.T) {
	for _, st := range drill.RhythmStages {
		differ := false
		for i := 0; i < 200; i++ {
			bars := drill.MakeBars(st)
			for h, bar := range bars {
				if st.Hands == drill.HandsOne && h == drill.HandL {
					continue
				}
				beats := 0
				for _, c := range bar {
					beats += drill.Cells[c].Beats
				}
				if beats != drill.RhythmBeats {
					t.Fatalf("%s: hand %d bar %v is %d beats",
						st.Title, h, bar, beats)
				}
			}
			r, l := bars[drill.HandR], bars[drill.HandL]
			differ = differ || !drill.SameBar(r, l)
		}
		if st.Hands > drill.HandsSame && !differ {
			t.Errorf("%s: the hands never differ", st.Title)
		}
	}
}

// Two against three is woven as saman, høgre, venstre, høgre; and two
// hands are judged each against its own line, from the first stroke.
func TestTwoHands(t *testing.T) {
	on := [2][]float64{drill.BarOnsets([]int{drill.CellHemi}),
		drill.BarOnsets([]int{drill.CellDotted, drill.CellDotted})}
	who := ""
	for _, s := range drill.Weave(on) {
		who += s.Who
	}
	if who != "SHVH" {
		t.Errorf("two against three woven as %s, want SHVH", who)
	}
	judge := func(r, l []float64) bool {
		p := newPage()
		p.round = round{beat: 1, at: 5, onsets: on,
			stage: drill.RhythmStage{Hands: drill.HandsCross}}
		p.round.taps = [2][]float64{r, l}
		return p.rhythmRight()
	}
	if !judge([]float64{5.02, 5.7, 6.3}, []float64{5, 6.05}) {
		t.Error("two hands in time judged wrong")
	}
	if judge([]float64{5, 6, 6.3}, []float64{5, 6}) {
		t.Error("three struck as the two judged right")
	}
	if judge([]float64{5, 5.67, 6.33}, []float64{5}) {
		t.Error("a hand with a stroke too few judged right")
	}
}

// A rhythm card's id is read back as it was, one hand or two, and
// names its stage, task and cells by name.
func TestRhythmCard(t *testing.T) {
	for _, c := range []drill.RhythmCard{
		{Stage: 0, Task: drill.TaskEcho, Bars: [2][]int{{drill.CellTa,
			drill.CellTaka, drill.CellTaa}}},
		{Stage: 9, Task: drill.TaskRead, Bars: [2][]int{
			{drill.CellTaka, drill.CellTa, drill.CellTaa},
			{drill.CellTa, drill.CellTa, drill.CellTa,
				drill.CellTa}}},
	} {
		id := drill.RhythmCardID(c)
		got, ok := drill.ParseRhythmCard(id)
		r, l := drill.HandR, drill.HandL
		if !ok || got.Stage != c.Stage || got.Task != c.Task ||
			!drill.Usable(id) ||
			!drill.SameBar(got.Bars[r], c.Bars[r]) ||
			!drill.SameBar(got.Bars[l], c.Bars[l]) {
			t.Fatalf("%q read as %v %v", id, got, ok)
		}
	}
	id := drill.RhythmCardID(drill.RhythmCard{Stage: 0,
		Task: drill.TaskEcho, Bars: [2][]int{{drill.CellTa,
			drill.CellTaka, drill.CellTaa}}})
	if want := "r/halves/echo/quarter.two-eighths.half"; id != want {
		t.Fatalf("id %q, want %q", id, want)
	}
	for _, bad := range []string{"r/0/0.1.1", "r/halves/0.1",
		"r/nowhere/echo/quarter", "r/halves/hum/quarter",
		"r/halves/echo/quarter.crotchet", "r/halves/echo"} {
		if _, ok := drill.ParseRhythmCard(bad); ok {
			t.Errorf("%q was read as a rhythm card", bad)
		}
	}
}

// Stage and cell names are each one of a kind: they are the keys.
func TestRhythmIDs(t *testing.T) {
	seen := map[string]bool{}
	for _, st := range drill.RhythmStages {
		if st.ID == "" || seen[st.ID] {
			t.Errorf("stage %q: no name, or one twice", st.ID)
		}
		seen[st.ID] = true
	}
	seen = map[string]bool{}
	for _, c := range drill.Cells {
		if c.ID == "" || seen[c.ID] {
			t.Errorf("cell %q: no name, or one twice", c.ID)
		}
		seen[c.ID] = true
	}
}

// A meter's beats: 4/4 has four, 6/8 two of a dotted quarter.
func TestMeter(t *testing.T) {
	for _, w := range []struct {
		top, bottom, beats int
		compound           bool
	}{
		{4, 4, 4, false}, {3, 4, 3, false}, {6, 8, 2, true},
		{12, 8, 4, true}, {3, 8, 1, true},
	} {
		m := drill.Meter{Top: w.top, Bottom: w.bottom}
		if m.Beats() != w.beats || m.Compound() != w.compound {
			t.Errorf("%v: %d beats, compound %v", m, m.Beats(),
				m.Compound())
		}
	}
}

// AlterBar swaps one cell for one as long that sounds otherwise, and
// never makes the first a rest; with nothing to swap, it says so.
func TestAlterBar(t *testing.T) {
	for i := 0; i < 2000; i++ {
		st := drill.RhythmStages[i%len(drill.RhythmStages)]
		bar := drill.MakeBar(st.Cells)
		played, n := drill.AlterBar(bar, st.Cells)
		if n < 0 {
			if !drill.SameBar(played, bar) {
				t.Fatalf("%v: none changed, yet %v", bar,
					played)
			}
			continue
		}
		if len(played) != len(bar) || played[0] == drill.CellPause {
			t.Fatalf("%v played as %v", bar, played)
		}
		for j := range bar {
			if (j == n) == (played[j] == bar[j]) {
				t.Fatalf("%v played as %v, changed %d", bar,
					played, n)
			}
		}
		was, is := bar[n:n+1], played[n:n+1]
		heard := drill.BarOnsets(is)
		if drill.Cells[was[0]].Beats != drill.Cells[is[0]].Beats ||
			slices.Equal(drill.BarOnsets(was), heard) {
			t.Fatalf("%v: cell %d swapped for one alike", bar, n)
		}
	}
	ta := drill.CellTa
	one := []int{ta, ta, ta, ta}
	if _, n := drill.AlterBar(one, []int{ta}); n >= 0 {
		t.Fatal("a cell was swapped for itself")
	}
}

// Every bar shown has a time signature, free practice's too: with none, a
// bar line was to be drawn every 0 beats, and the game hung.
func TestEveryStageHasAMeter(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the cards' own file
	tr := newTracer(t)
	tr.begin("free practice")
	tr.p.Start(-1, 0, false)
	stages := append([]drill.RhythmStage{tr.p.round.stage},
		drill.RhythmStages...)
	for _, s := range stages {
		if s.Meter.Beats() < 1 {
			t.Errorf("%q has no time signature", s.Title)
		}
	}
}
