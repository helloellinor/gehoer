package game

import "testing"

// A bar is always four beats, never begins with silence, and its
// strokes are those of its cells.
func TestMakeBar(t *testing.T) {
	for i := 0; i < 500; i++ {
		bar := makeBar(all(4))
		beats := 0
		for _, c := range bar {
			beats += cellBeats(c)
		}
		if beats != rhythmBeats {
			t.Fatalf("bar %v is %d beats", bar, beats)
		}
		if bar[0] == cellPause {
			t.Fatalf("bar %v begins with silence", bar)
		}
	}
	got := barOnsets([]int{cellTa, cellTaka, cellTaa})
	want := []float64{0, 1, 1.5, 2}
	if len(got) != len(want) {
		t.Fatalf("onsets %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("onsets %v, want %v", got, want)
		}
	}
}

// Strokes are judged from the first one on: in time is right, one
// out of time or one too few is wrong.
func TestJudgeRhythm(t *testing.T) {
	judge := func(taps ...float64) bool {
		g := &Game{}
		g.rhythm = rhythm{beat: 0.75,
			onsets: []float64{0, 1, 1.5, 2}}
		for _, b := range taps {
			g.rhythm.taps = append(g.rhythm.taps, 10+b*0.75)
		}
		g.rhythm.state = rhythmDone
		return g.rhythmRight()
	}
	if !judge(0, 1.1, 1.45, 2.15) {
		t.Error("strokes in time judged wrong")
	}
	if judge(0, 1, 1.8, 2) {
		t.Error("a stroke out of time judged right")
	}
	if judge(0, 1, 2) {
		t.Error("a stroke too few judged right")
	}
}
