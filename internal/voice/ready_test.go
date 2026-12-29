package voice

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/sound"
)

// What Ready was asked for is what is said, the very way it chose, in each
// language; and what is said without it is told of.
func TestReadyIsWhatIsSaid(t *testing.T) {
	t.Chdir("../..") // the recordings lie at the project's root
	var unready []string
	Unready = func(p string) { unready = append(unready, p) }
	defer func() { Unready = nil; sound.KeepOnly(nil) }()
	texts := []string{"Nivå-ord", "komma Bra!", "Kombo broten", "stor ters"}
	for _, l := range localization.Languages {
		v := Voice{}
		for range 30 {
			v.Ready(l, false, nil, texts)
			for _, text := range texts {
				v.Speak(l, false, nil, text, Style{})
			}
			v.Hush()
		}
		if len(unready) > 0 {
			t.Errorf("%s: not ready: %q", l.Name, unready)
		}
		unready = nil
		v.Speak(l, false, nil, "Feil!", Style{})
		if len(unready) != 1 {
			t.Errorf("%s: told of %q", l.Name, unready)
		}
		unready = nil
	}
}

// With Ready too, each line goes through all its ways before one is said
// again.
func TestReadyGoesRoundAllWays(t *testing.T) {
	t.Chdir("../..")
	defer sound.KeepOnly(nil)
	v := Voice{}
	l := localization.Nynorsk
	n := len(SpokenOf("Nivå-ord", nil))
	for range 4 * n {
		// asked for at every question, said only now and then
		v.Ready(l, false, nil, []string{"Nivå-ord"})
		v.Ready(l, false, nil, []string{"Nivå-ord", "Ny dag"})
		v.Speak(l, false, nil, "Nivå-ord", Style{})
	}
	for turn := range slices.Chunk(v.said["Nivå-ord"], n) {
		if slices.Sort(turn); len(slices.Compact(turn)) != n {
			t.Errorf("a turn had only %v", turn)
		}
	}
}

// The lines said are let go of again, but none that waits or sounds.
func TestSaidLinesLetGo(t *testing.T) {
	t.Chdir("../..")
	defer func(old func() float64) { look.Seconds = old }(look.Seconds)
	now := 100.0
	look.Seconds = func() float64 { return now }
	v := Voice{}
	l := localization.English
	for _, text := range Texts(l, nil, nil) {
		if strings.HasPrefix(text, "rim ") {
			continue
		}
		v.Speak(l, false, nil, text, Style{})
	}
	waiting := len(v.queue)
	if len(v.sounds) < 100 || waiting < 100 {
		t.Fatal("too few lines to tell:", len(v.sounds), waiting)
	}
	for v.Busy(now) {
		v.Update(now, func(string, Style, float64, float64) {})
		for _, ln := range v.queue {
			if ln.sound != nil && !slices.ContainsFunc(v.used,
				func(p string) bool { return v.sounds[p] == ln.sound }) {
				t.Fatalf("%q let go of before it was said", ln.show)
			}
		}
		now += 0.2
	}
	for range 1000 { // one a frame
		v.Update(now, nil)
	}
	if len(v.sounds) > keepSaid || len(v.used) != len(v.sounds) {
		t.Errorf("%d are kept, %d in order; want %d at most",
			len(v.sounds), len(v.used), keepSaid)
	}
}

// A line with no way to be said, a rhyme for an interval that has none, is
// silent and shows nothing. What was to happen with it still does.
func TestNoWayToSayIt(t *testing.T) {
	const text = "rim prim"
	if ways := SpokenOf(text, nil); len(ways) > 0 {
		t.Fatalf("%q can be said: %q", text, ways)
	}
	for _, off := range []bool{false, true} {
		for _, at := range []float64{0, 1} { // in turn, and at a moment
			v, begun := Voice{}, 0
			l := localization.Nynorsk
			v.LookUp(l, nil, []string{text})
			v.Update(1, nil)
			v.Ready(l, off, nil, []string{text})
			v.Speak(l, off, nil, text, Style{At: at},
				func() { begun++ })
			v.Update(2, func(show string, _ Style, _, _ float64) {
				t.Errorf("off %v: %q is shown", off, show)
			})
			if begun != 1 || v.Busy(2) {
				t.Errorf("off %v, at %v: begun %d times, busy %v",
					off, at, begun, v.Busy(2))
			}
		}
	}
}

// A clip that is missing is let go of as the others are, also while a line
// sounds.
func TestMissingClipLetGo(t *testing.T) {
	v := Voice{sounds: map[string]*sound.Clip{},
		playing: &sound.Clip{}, saidTimed: &sound.Clip{}}
	for i := range 2 * keepSaid {
		p := fmt.Sprintf("missing-%d.mp3", i)
		v.sounds[p], v.used = nil, append(v.used, p)
	}
	for range 2 * keepSaid { // one a frame
		v.Update(1, nil)
	}
	if len(v.sounds) != keepSaid || len(v.used) != keepSaid {
		t.Errorf("%d are kept, %d in order; want %d",
			len(v.sounds), len(v.used), keepSaid)
	}
}
