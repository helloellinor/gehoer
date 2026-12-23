package quiz

import (
	"strings"
	"testing"

	"gehoer/internal/drill"
)

// The traits of every kind, as the game had them in its own branches
// before they were gathered here.
func TestTraits(t *testing.T) {
	interval := Traits{ToneGap: 0.55, RootSpan: 7, NoteGap: 130,
		WordTone: true, Sizes: true, KeyNames: true}
	silentInterval := interval
	silentInterval.Silent = true
	chord := Traits{ToneGap: 0.36, RootSpan: 6, NoteGap: 92,
		KeyNames: true}
	scale := Traits{ToneGap: 0.3, RootSpan: 5, NoteGap: 64,
		KeyNames: true}
	degree := Traits{ToneGap: 0.55, RootSpan: 1, NoteGap: 130,
		NoteNames: true, PianoAnswers: true, LowBass: true,
		WayHome: true}
	heard := Traits{ToneGap: 0.55, RootSpan: 1, NoteGap: 130,
		NoteNames: true, PianoAnswers: true, LowBass: true,
		Signature: true, Board: Circle}
	signature := heard
	signature.SignatureRead = true

	var s Set // one for all: nothing is left from the kind before
	for _, c := range []struct {
		name  string
		asked Asked
		want  Traits
	}{
		{"silent interval", Asked{Kind: drill.KindInterval,
			Silent: true}, silentInterval},
		{"interval", Asked{Kind: drill.KindInterval}, interval},
		{"chord", Asked{Kind: drill.KindChord}, chord},
		{"scale", Asked{Kind: drill.KindScale}, scale},
		{"circle, read", Asked{Kind: drill.KindDegree, Circle: true,
			SignatureRead: true}, signature},
		{"circle", Asked{Kind: drill.KindDegree, Circle: true},
			heard},
		{"degree", Asked{Kind: drill.KindDegree}, degree},
		// what does not go with the kind is passed over
		{"scale on the circle", Asked{Kind: drill.KindScale,
			Circle: true, SignatureRead: true}, scale},
		{"degree, read", Asked{Kind: drill.KindDegree,
			SignatureRead: true}, degree},
	} {
		got := s.For(c.asked).Traits()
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
			a := Asked{Kind: k, Circle: true, SignatureRead: true,
				Silent: true}
			sum += s.For(a).Traits().ToneGap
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
	new(Set).For(Asked{Kind: drill.KindRhythm})
}
