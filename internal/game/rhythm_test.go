package game

import "testing"

// A bar is always four beats, never begins with silence, and its
// strokes are those of its cells.
func TestMakeBar(t *testing.T) {
	for i := 0; i < 2000; i++ {
		st := rhythmStages[i%len(rhythmStages)]
		bar := makeBar(st.cells)
		beats := 0
		for _, c := range bar {
			beats += cells[c].beats
			if cells[c].triple != st.triple {
				t.Fatalf("%s: cell %d of the other meter",
					st.title, c)
			}
		}
		if beats != rhythmBeats {
			t.Fatalf("bar %v is %d beats", bar, beats)
		}
		if bar[0] == cellPause {
			t.Fatalf("bar %v begins with silence", bar)
		}
	}
	// a tie's second note and a rest are not struck
	got := barOnsets([]int{cellTieTaka, cellPause, cellTa})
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
		g := new(Game).wire()
		g.rhythm = rhythm{beat: 0.75, at: 10,
			onsets: [2][]float64{{0, 1, 1.5, 2}}}
		for _, b := range taps {
			g.rhythm.taps[handR] = append(g.rhythm.taps[handR],
				10+b*0.75)
		}
		g.rhythm.state = rhythmDone
		return g.rhythmRight()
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
		g := new(Game).wire()
		g.rhythm = rhythm{beat: 0.9, at: 10,
			onsets: [2][]float64{{0, 0.25, 0.5, 0.75, 1}}}
		for _, b := range taps {
			g.rhythm.taps[handR] = append(g.rhythm.taps[handR],
				10+b*0.9)
		}
		return g.rhythmRight()
	}
	if !judge(0, 0.34, 0.59, 0.84, 1.09) {
		t.Error("strokes a little late judged wrong")
	}
	if judge(0, 0.25, 0.63, 0.75, 1) {
		t.Error("a sixteenth half its length late judged right")
	}
}

// A last quarter still held is waited for till past its end, and is
// then wrong: it cannot be held without end (Sak 228).
func TestHeldLastNote(t *testing.T) {
	g := new(Game).wire()
	r := &g.rhythm
	r.beat, r.at = 1, 10
	r.bars[handR] = []int{cellTa, cellTa, cellTa, cellTa}
	r.setLines()
	for _, o := range r.onsets[handR] {
		r.taps[handR] = append(r.taps[handR], 10+o)
		r.lifts[handR] = append(r.lifts[handR], 10+o+0.9)
	}
	if w := r.wait(); w != 3.9 {
		t.Errorf("let go: judged after %v beats, want 3.9", w)
	}
	r.lifts[handR][3] = -1 // the last one is still down
	w := r.wait()
	if w < 4.4 {
		t.Fatalf("held: judged after %v beats, want 4.4", w)
	}
	r.lifts[handR][3] = 10 + w // let go as it is judged
	if g.rhythmRight() {
		t.Error("a last quarter held too long judged right")
	}
}

// A half note is held two beats; a quarter before a rest is let go
// after one. The same strokes in time are right or wrong by how long
// they are held.
func TestHoldRhythm(t *testing.T) {
	judge := func(bar []int, lift float64) bool {
		g := new(Game).wire()
		r := &g.rhythm
		r.beat, r.at = 1, 10
		r.bars[handR] = bar
		r.setLines()
		for i, o := range r.onsets[handR] {
			l := 0.9 // the other quarters are held their beat
			if i == 0 {
				l = lift
			}
			r.taps[handR] = append(r.taps[handR], 10+o)
			r.lifts[handR] = append(r.lifts[handR], 10+o+l)
		}
		return g.rhythmRight()
	}
	half := []int{cellTaa, cellTa, cellTa}
	if !judge(half, 1.9) || judge(half, 0.5) {
		t.Error("a half note must be held two beats")
	}
	rest := []int{cellTa, cellPause, cellTa, cellTa}
	if !judge(rest, 0.9) || judge(rest, 1.9) {
		t.Error("a quarter before a rest must be let go after one")
	}
	if judge(rest, 0.3) {
		t.Error("a quarter must be held at least 0.75 of a beat")
	}
}

// The click goes on whatever the question's state is: one a beat for
// half a minute, through a judged bar too.
func TestClickGoesOn(t *testing.T) {
	g := new(Game).wire()
	g.rhythm = rhythm{beat: 0.75}
	for f := 0; f < 30*60; f++ {
		if f == 600 {
			g.rhythm.state = rhythmDone
		}
		g.clickRhythm(float64(f) / 60)
	}
	if n := g.rhythm.clicks; n < 40 || n > 41 {
		t.Errorf("%d clicks in 30 s at 80 a minute, want 40", n)
	}
}

// Each hand's bar is four beats, and hands that go apart get lines
// that differ often enough to be found.
func TestMakeBars(t *testing.T) {
	for _, st := range rhythmStages {
		differ := false
		for i := 0; i < 200; i++ {
			bars := makeBars(st)
			for h, bar := range bars {
				if st.hands == handsOne && h == handL {
					continue
				}
				beats := 0
				for _, c := range bar {
					beats += cells[c].beats
				}
				if beats != rhythmBeats {
					t.Fatalf("%s: hand %d bar %v is %d beats",
						st.title, h, bar, beats)
				}
			}
			differ = differ || !sameBar(bars[handR], bars[handL])
		}
		if st.hands > handsSame && !differ {
			t.Errorf("%s: the hands never differ", st.title)
		}
	}
}

// Two against three is woven as saman, høgre, venstre, høgre; and two
// hands are judged each against its own line, from the first stroke.
func TestTwoHands(t *testing.T) {
	on := [2][]float64{barOnsets([]int{cellHemi}),
		barOnsets([]int{cellTri, cellTri})}
	who := ""
	for _, s := range weave(on) {
		who += s.who
	}
	if who != "SHVH" {
		t.Errorf("two against three woven as %s, want SHVH", who)
	}
	judge := func(r, l []float64) bool {
		g := new(Game).wire()
		g.rhythm = rhythm{beat: 1, at: 5, onsets: on,
			stage: rstage{hands: handsCross}}
		g.rhythm.taps = [2][]float64{r, l}
		return g.rhythmRight()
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
