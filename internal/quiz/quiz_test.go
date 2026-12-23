package quiz

import (
	"strings"
	"testing"

	"gehoer/internal/drill"
)

// The traits of every kind, as the game had them in its own branches
// before they were gathered here.
func TestTraits(t *testing.T) {
	const circle, read, silent = true, true, true
	interval := Traits{ToneGap: 0.55, RootSpan: 7, NoteGap: 130,
		WordTone: true, KeyNames: true}
	silentInterval := interval
	silentInterval.Silent = true
	chord := Traits{ToneGap: 0.36, RootSpan: 6, NoteGap: 92,
		KeyNames: true}
	scale := Traits{ToneGap: 0.3, RootSpan: 5, NoteGap: 64,
		KeyNames: true}
	degree := Traits{ToneGap: 0.55, RootSpan: 1, NoteGap: 130,
		LowBass: true, WayHome: true}
	heard := Traits{ToneGap: 0.55, RootSpan: 1, NoteGap: 130,
		LowBass: true, Signature: true, Board: Circle}
	signature := heard
	signature.SignatureAsked = true

	var s Set // one for all: nothing is left from the kind before
	for _, c := range []struct {
		name                 string
		kind                 drill.Kind
		circle, read, silent bool
		want                 Traits
	}{
		{"silent interval", drill.KindInterval, false, false, silent,
			silentInterval},
		{"interval", drill.KindInterval, false, false, false,
			interval},
		{"chord", drill.KindChord, false, false, false, chord},
		{"scale", drill.KindScale, false, false, false, scale},
		{"circle, read", drill.KindDegree, circle, read, false,
			signature},
		{"circle", drill.KindDegree, circle, false, false, heard},
		{"degree", drill.KindDegree, false, false, false, degree},
		// what does not go with the kind is passed over
		{"scale on the circle", drill.KindScale, circle, read, false,
			scale},
		{"degree, read", drill.KindDegree, false, read, false,
			degree},
	} {
		got := s.For(c.kind, c.circle, c.read, c.silent).Traits()
		if got != c.want {
			t.Errorf("%s:\n got %+v\nwant %+v", c.name, got, c.want)
		}
	}
}

// Choosing a kind makes nothing for the garbage collector to clear away.
func TestForAllocatesNothing(t *testing.T) {
	s := new(Set)
	var sum float64
	n := testing.AllocsPerRun(100, func() {
		for k := drill.KindInterval; k <= drill.KindDegree; k++ {
			sum += s.For(k, true, true, true).Traits().ToneGap
		}
	})
	if n != 0 || sum == 0 {
		t.Errorf("%v allocations, want none", n)
	}
}

// Asking for rhythm stops with a reason: it has a screen of its own.
func TestForRhythm(t *testing.T) {
	defer func() {
		why, _ := recover().(string)
		if !strings.Contains(why, "rhythm") {
			t.Errorf("stopped with %q, want a word on rhythm", why)
		}
	}()
	new(Set).For(drill.KindRhythm, false, false, false)
}
