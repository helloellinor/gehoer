package rhythm

import (
	"math"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/look"
)

// A stage goes at its own tempo until the player sets another; a
// tempo set is kept for its stage only, within the range, and setting
// the stage's own again leaves no choice kept.
func TestRhythmTempo(t *testing.T) {
	p := newPage()
	p.Progress = &drill.Progress{} // no path: nothing is written
	st, other := drill.RhythmStages[0], drill.RhythmStages[1]
	p.round = round{stage: st, tempoKey: st.Title, beat: 60 / st.Bpm,
		state: rhythmDone}
	r := &p.round
	if bpm := p.rhythmBpm(*r); bpm != st.Bpm {
		t.Fatalf("at first %v a minute, want the stage's %v", bpm,
			st.Bpm)
	}

	p.setTempo(st.Bpm - 8)
	if bpm := p.rhythmBpm(*r); bpm != st.Bpm-8 {
		t.Errorf("set to %v, kept %v", st.Bpm-8, bpm)
	}
	o := round{stage: other, tempoKey: other.Title}
	if bpm := p.rhythmBpm(o); bpm != other.Bpm {
		t.Errorf("another stage goes at %v, want its own %v", bpm,
			other.Bpm)
	}

	// answered: the bar stands in its tempo till the next one begins,
	// and the click goes on from the same next beat
	if r.beat != 60/st.Bpm {
		t.Errorf("an answered bar changed tempo")
	}
	seconds := look.Seconds
	defer func() { look.Seconds = seconds }()
	r.origin, r.first = 10, 10
	next := r.origin + 7*r.beat
	look.Seconds = func() float64 { return next - 0.1 }
	p.takeTempo()
	if r.beat != 60/(st.Bpm-8) || r.origin != next || r.clicks != 0 {
		t.Errorf("taken: beat %v, origin %v (want %v), clicks %d",
			r.beat, r.origin, next, r.clicks)
	}

	p.setTempo(1)
	if bpm := p.rhythmBpm(*r); bpm != drill.RhythmBpmMin {
		t.Errorf("set to 1, kept %v, want %v", bpm,
			drill.RhythmBpmMin)
	}
	p.setTempo(st.Bpm)
	if _, kept := p.Progress.RhythmBpm[st.Title]; kept {
		t.Errorf("the stage's own tempo kept as a choice")
	}
}

// At a tempo the player chose, a stroke may be as many milliseconds
// off as at the stage's own: no more when slowed down, no less when
// sped up (until strokes come close, where 0.4 of the way between
// them is the limit, in beats).
func TestTempoTolerance(t *testing.T) {
	st := drill.RhythmStages[0] // 80 a minute
	quarters := []float64{0, 1, 2, 3}
	ms := func(bpm float64) float64 {
		r := round{stage: st, beat: 60 / bpm}
		tol := rhythmTolerance(quarters, r.tempoScale())
		return tol * r.beat * 1000
	}
	own := ms(st.Bpm)
	if math.Abs(own-90) > 1e-9 {
		t.Fatalf("at its own tempo %.1f ms, want 90", own)
	}
	for _, bpm := range []float64{40, 60, 100, 120} {
		if got := ms(bpm); math.Abs(got-own) > 1e-9 {
			t.Errorf("at %v a minute %.1f ms, want %.1f", bpm,
				got, own)
		}
	}
}
