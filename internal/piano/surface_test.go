package piano

import (
	"testing"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// clock stands in for the game's clock: now, and a sixtieth of a
// second a frame.
func clock(t *testing.T, now *float64) {
	seconds, frame := look.Seconds, look.FrameSeconds
	look.Seconds = func() float64 { return *now }
	look.FrameSeconds = func() float32 { return 1.0 / 60 }
	t.Cleanup(func() { look.Seconds, look.FrameSeconds = seconds, frame })
}

func TestAnimate(t *testing.T) {
	now := 10.0
	clock(t, &now)
	var s Surface
	f := Frame{Held: 5}
	f.Lit[3] = true
	s.Strike(7)
	f.Lit[9], f.Lift[9] = true, true // let up between two strokes
	s.depth[11] = 0.0005             // nearly up, and nothing holds it
	s.animate(&f)
	for _, i := range []int{3, 5, 7} {
		if s.depth[i] <= 0 {
			t.Errorf("key %d: depth %v, want on its way down", i,
				s.depth[i])
		}
	}
	if s.depth[9] != 0 {
		t.Errorf("lifted key 9: depth %v, want 0", s.depth[9])
	}
	if s.depth[11] != 0 {
		t.Errorf("key 11 at rest: depth %v, want 0", s.depth[11])
	}
	// the struck key comes up again once its time is past
	now += strikeTime + 0.01
	for range 120 {
		s.animate(&f)
	}
	if s.depth[7] != 0 {
		t.Errorf("struck key 7 after its time: depth %v, want 0",
			s.depth[7])
	}
	if s.depth[3] < 0.99 || s.depth[5] < 0.99 {
		t.Errorf("lit and held keys: depths %v and %v, want down",
			s.depth[3], s.depth[5])
	}
}

func TestFingerprint(t *testing.T) {
	var s Surface
	f := Frame{Held: -1, Name: "Fiss", In: 1}
	for i := range f.Colors {
		f.Colors[i] = look.KeyWhite
	}
	const w, h = 300, 200 // upright: one octave
	a := s.fingerprint(&f, w, h)
	if b := s.fingerprint(&f, w, h); a != b {
		t.Fatal("the same frame gave two fingerprints")
	}
	g := f
	g.Colors[20] = look.Star // not on a one-octave piano
	if s.fingerprint(&g, w, h) != a {
		t.Error("a key not shown changed the fingerprint")
	}
	changes := map[string]func(*Frame, *Surface){
		"a key's colour": func(f *Frame, _ *Surface) {
			f.Colors[4] = look.Star
		},
		"the held key": func(f *Frame, _ *Surface) { f.Held = 2 },
		"the name":     func(f *Frame, _ *Surface) { f.Name = "G" },
		"how far in":   func(f *Frame, _ *Surface) { f.In = 0.5 },
		"the typed":    func(f *Frame, _ *Surface) { f.Typed = "f" },
		"key names": func(f *Frame, _ *Surface) {
			f.KeyNames = true
		},
		"a key down": func(_ *Frame, s *Surface) { s.depth[1] = 0.5 },
	}
	for what, change := range changes {
		g, s2 := f, s
		change(&g, &s2)
		if s2.fingerprint(&g, w, h) == a {
			t.Errorf("%s did not change the fingerprint", what)
		}
	}
	if s.fingerprint(&f, w+1, h) == a {
		t.Error("the size did not change the fingerprint")
	}
}

// letters is a Lettering that counts what it is asked for.
type letters struct{ answers, keys int }

func (l *letters) Answer(string) (rl.RenderTexture2D,
	[]rl.RenderTexture2D) {
	l.answers++
	return rl.RenderTexture2D{ID: 1}, nil
}

func (l *letters) Key(int) Letters { l.keys++; return Letters{} }

func TestNames(t *testing.T) {
	s := Surface{w: 300, h: 200} // upright: one octave
	cases := []struct {
		what          string
		change        func(*Frame)
		answers, keys int
		lit, answer   bool
	}{
		{"plain keys", func(*Frame) {}, 0, 0, false, false},
		{"the answer", func(f *Frame) { f.Name = "Fiss" },
			1, 0, false, true},
		{"names to type", func(f *Frame) { f.KeyNames = true },
			0, 12, false, false},
		{"a key in colour", func(f *Frame) { f.Colors[4] = look.Star },
			0, 12, true, false},
		{"in colour, names off", func(f *Frame) {
			f.Colors[4] = look.Star
			f.NamesOff = true
		}, 0, 0, false, false},
		{"in colour, not shown", func(f *Frame) {
			f.Colors[16] = look.Star
		}, 0, 0, false, false},
	}
	for _, c := range cases {
		f := Frame{Held: -1}
		for _, k := range OctaveKeys[2] {
			f.Colors[k.Pitch] = look.KeyWhite
			if k.Black {
				f.Colors[k.Pitch] = KeyBlack
			}
		}
		l := &letters{}
		f.Letters = l
		c.change(&f)
		ns := s.names(&f)
		if l.answers != c.answers || l.keys != c.keys {
			t.Errorf("%s: asked for %d answers and %d keys,"+
				" want %d and %d", c.what, l.answers, l.keys,
				c.answers, c.keys)
		}
		if ns.lit != c.lit {
			t.Errorf("%s: lit %v, want %v", c.what, ns.lit, c.lit)
		}
		if (ns.answer.ID != 0) != c.answer {
			t.Errorf("%s: answer %v", c.what, ns.answer.ID)
		}
	}
}

// The piano's place hangs on how large the canvas is drawn, as its picture
// is a whole number of pixels: in another window it is worked out anew,
// though the place asked for is the same.
func TestBetweenFollowsWindow(t *testing.T) {
	size := float32(1)
	old := look.SetDisplay(look.Display{
		WindowSize: func() (float32, float32) {
			return size * look.ScreenWidth, size * look.ScreenHeight
		},
	})
	t.Cleanup(func() { look.SetDisplay(old) })
	for _, w := range []float32{700, 1100} {
		size = 1
		Between(24, w, 500, 700)
		size = 0.31
		kept := Between(24, w, 500, 700)
		clear(places)
		if want := Between(24, w, 500, 700); kept != want {
			t.Errorf("%v wide: at %v, want %v", w, kept, want)
		}
	}
}

func TestKeysShown(t *testing.T) {
	old := look.SetDisplay(look.Display{
		WindowSize: func() (float32, float32) {
			return look.ScreenWidth, look.ScreenHeight
		},
		DrawScale: func() float32 { return 1 },
	})
	t.Cleanup(func() { look.SetDisplay(old) })
	cases := []struct {
		what string
		r    rl.Rectangle
		n    int
	}{
		{"no pixels", rl.NewRectangle(0, 0, 0, 100), 0},
		{"upright", rl.NewRectangle(0, 0, 300, 200), 12},
		{"lying", rl.NewRectangle(0, 0, 900, 200), 24},
	}
	for _, c := range cases {
		if got := len(KeysShown(c.r)); got != c.n {
			t.Errorf("%s: %d keys, want %d", c.what, got, c.n)
		}
	}
}
