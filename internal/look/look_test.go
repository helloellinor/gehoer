package look

import (
	"math"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Mix goes from the first colour to the second, clearness and all.
func TestMix(t *testing.T) {
	a, b := rl.NewColor(0, 100, 200, 255), rl.NewColor(200, 100, 0, 55)
	for _, c := range []struct {
		share float32
		want  rl.Color
	}{
		{0, a}, {1, b}, {0.5, rl.NewColor(100, 100, 100, 155)},
	} {
		if got := Mix(a, b, c.share); got != c.want {
			t.Errorf("share %v: %v, want %v", c.share, got, c.want)
		}
	}
}

// Shade makes a colour darker or lighter. A channel that is full stays
// full: were it to go past 255 it would start again from black. How clear
// the colour is does not change.
func TestShade(t *testing.T) {
	c := rl.NewColor(200, 100, 0, 40)
	darker, lighter := Shade(c, 0.5), Shade(c, 2)
	if want := rl.NewColor(100, 50, 0, 40); darker != want {
		t.Errorf("half as light: %v, want %v", darker, want)
	}
	if want := rl.NewColor(255, 200, 0, 40); lighter != want {
		t.Errorf("twice as light: %v, want %v", lighter, want)
	}
}

// The measures are named after intervals, and add up as intervals do: a
// fourth and a fifth make an octave, and an octave is twice as much.
// Adding intervals is multiplying their ratios. They are written with 16
// decimals, and only the rounding of the last ones is allowed for, so a
// slip in any digit but those is found.
func TestRatiosAddUpAsIntervals(t *testing.T) {
	for _, c := range []struct {
		what      string
		got, want float64
	}{
		{"fourth + fifth", Fourth * Fifth, 2},
		{"two tritones", Tritone * Tritone, 2},
		{"three major thirds", MajorThird * MajorThird * MajorThird, 2},
		{"major third + minor sixth", MajorThird * MinorSixth, 2},
		{"major + minor third", MajorThird * MinorThird, Fifth},
		{"two semitones", Semitone * Semitone, WholeTone},
		{"semitone + major seventh", Semitone * MajorSeventh, 2},
		{"octave + semitone", 2 * Semitone, MinorNinth},
		{"octave + whole tone", 2 * WholeTone, MajorNinth},
		{"octave + major third", 2 * MajorThird, MajorTenth},
		// the golden ratio: its square is itself and one more
		{"golden squared", Golden * Golden, Golden + 1},
	} {
		if math.Abs(c.got-c.want) > 1e-14 {
			t.Errorf("%s: %v, want %v", c.what, c.got, c.want)
		}
	}
}

// Union is the smallest box round all the boxes, also when one lies left
// of nought.
func TestUnion(t *testing.T) {
	got := Union(rl.NewRectangle(10, 10, 5, 5),
		rl.NewRectangle(-5, 12, 10, 20))
	if want := rl.NewRectangle(-5, 10, 20, 22); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := Union(); got != (rl.Rectangle{}) {
		t.Errorf("round nothing: %v, want an empty box", got)
	}
}

// A dial has its default until it is turned. After that the game reads
// the value it was turned to, whatever default it asks with.
func TestReadDial(t *testing.T) {
	const name = "test.dial"
	defer delete(Dials, name)
	if got := ReadDial(name, 60, 20, 90); got != 60 {
		t.Errorf("a new dial reads %v, want its default 60", got)
	}
	if !slices.Contains(DialNames(), name) {
		t.Error("a dial that has been read is not in the list")
	}
	Dials[name].Value = 75
	if got := ReadDial(name, 60, 20, 90); got != 75 {
		t.Errorf("turned to 75 it reads %v", got)
	}
	if got := DialValues()[name]; got != 75 {
		t.Errorf("the list of values has %v, want 75", got)
	}
	if d := *Dials[name]; d.Default != 60 || d.Min != 20 ||
		d.Max != 90 {
		t.Errorf("turning it changed default or range: %+v", d)
	}
}

// onScreen lays a canvas out in a window for one test: the canvas is w ×
// h, the window winW × winH, and the screen's corners have radius corner
// in window pixels.
func onScreen(t *testing.T, w, h, winW, winH, corner float32) {
	oldW, oldH := ScreenWidth, ScreenHeight
	old := SetDisplay(Display{
		WindowSize:   func() (float32, float32) { return winW, winH },
		ScreenCorner: func() float32 { return corner },
	})
	t.Cleanup(func() {
		ScreenWidth, ScreenHeight = oldW, oldH
		SetDisplay(old)
	})
	ScreenWidth, ScreenHeight = w, h
}

// The whole canvas is always seen: as large as the window lets it be, and
// in the middle where the window has another shape.
func TestViewScale(t *testing.T) {
	onScreen(t, 1200, 800, 3000, 1600, 0)
	scale, offset := ViewScale()
	if scale != 2 || offset != rl.NewVector2(300, 0) {
		t.Errorf("in a wide window: scale %v from %v,"+
			" want 2 from {300 0}", scale, offset)
	}
	onScreen(t, 1200, 800, 600, 1000, 0)
	scale, offset = ViewScale()
	if scale != 0.5 || offset != rl.NewVector2(0, 300) {
		t.Errorf("in a tall window: scale %v from %v,"+
			" want 0.5 from {0 300}", scale, offset)
	}
}

// Fit gives a panel corners that run alongside the screen's own: the
// further in, the smaller. On a screen with square corners the panel
// keeps a small round corner.
func TestFit(t *testing.T) {
	onScreen(t, 1200, 800, 2400, 1600, 120) // 60 on the canvas
	if got := Fit(0); got != 60 {
		t.Errorf("at the edge: %v, want the screen's own 60", got)
	}
	if got := Fit(24); got != 36 {
		t.Errorf("24 in: %v, want 36", got)
	}
	if got := Fit(1000); got != 12 {
		t.Errorf("far in: %v, want 12", got)
	}
	onScreen(t, 1200, 800, 2400, 1600, 0)
	if got := Fit(0); got != 12 {
		t.Errorf("on a square screen: %v, want 12", got)
	}
}

// Only the corner of a box that lies in a corner of the screen is made as
// round as the screen. The order is top left, top right, bottom right,
// bottom left.
func TestScreenCorners(t *testing.T) {
	onScreen(t, 1200, 800, 1200, 800, 60)
	for _, c := range []struct {
		what string
		r    rl.Rectangle
		want Corners
	}{
		{"in the middle", rl.NewRectangle(500, 300, 100, 100),
			Corners{12, 12, 12, 12}},
		{"the whole screen", rl.NewRectangle(0, 0, 1200, 800),
			Corners{60, 60, 60, 60}},
		{"top right, 10 in", rl.NewRectangle(1090, 10, 100, 100),
			Corners{12, 50, 12, 12}},
		{"bottom left", rl.NewRectangle(0, 700, 100, 100),
			Corners{12, 12, 12, 60}},
	} {
		if got := ScreenCorners(c.r); got != c.want {
			t.Errorf("%s: %v, want %v", c.what, got, c.want)
		}
	}
}

// ConcentricCorners follows the screen's corner inwards, also where that
// is less round than the box's other corners: ScreenCornersOr stops there.
func TestConcentricCorners(t *testing.T) {
	onScreen(t, 1200, 800, 1200, 800, 60)
	// how far in from the screen's corner the box lies, and its corner
	// there by the one function and by the other
	for _, c := range []struct{ in, concentric, orBase float32 }{
		{0, 60, 60}, {10, 50, 50}, {40, 20, 24}, {58, 4, 24},
		{60, 24, 24},
	} {
		r := rl.NewRectangle(c.in, c.in, 100, 100)
		want := Corners{c.concentric, 24, 24, 24}
		if got := ConcentricCorners(r, 24); got != want {
			t.Errorf("%v in: %v, want %v", c.in, got, want)
		}
		want[0] = c.orBase
		if got := ScreenCornersOr(r, 24); got != want {
			t.Errorf("%v in, no less than 24: %v, want %v",
				c.in, got, want)
		}
	}
}

// The game follows the system from light to dark and back, and in both
// the text can be read on the paper. 7 to 1 is the strictest contrast in
// the web's rules for readable text (WCAG, level AAA).
func TestTheme(t *testing.T) {
	old := SetDisplay(Display{})
	defer func() { SetDisplay(old); SetTheme(false) }()
	for _, dark := range []bool{true, false} {
		SetDisplay(Display{DarkMode: func() bool { return dark }})
		FollowTheme()
		if Dark != dark {
			t.Errorf("the system's dark is %v, the game's %v",
				dark, Dark)
		}
		if c := contrast(Ink, Background); c < 7 {
			t.Errorf("dark %v: ink on paper is %.1f to 1, want 7",
				dark, c)
		}
		if StaffInk.R != Ink.R || StaffInk.G != Ink.G ||
			StaffInk.B != Ink.B {
			t.Errorf("dark %v: the notes are %v, the text %v",
				dark, StaffInk, Ink)
		}
	}
}

// The small text under a card's title is read as easily as the rest, 7 to
// 1, on every fill it stands on, in both themes. A card is a sticker, and
// its face is drawn darker than its fill: ButtonFill, 235 on paper and 44
// in the dark, comes out as 215 and 39 on the screen (measured in the
// pictures of cmd/preview, 2026-12-22). A button on a panel is KeyFill,
// 253 and 64, and comes out as 231 and 58: on the phone an answer that
// waits is written on it.
func TestMutedText(t *testing.T) {
	defer SetTheme(false)
	for dark, face := range map[bool]float32{
		false: 215.0 / 235,
		true:  39.0 / 44,
	} {
		SetTheme(dark)
		onPanel := float32(231.0 / 253)
		if dark {
			onPanel = 58.0 / 64
		}
		for name, ground := range map[string]rl.Color{
			"the paper":           Background,
			"a card":              Shade(ButtonFill, face),
			"a card pointed at":   Shade(HoverFill, face),
			"a card switched off": Shade(OffFill, face),
			"a button on a panel": Shade(KeyFill, onPanel),
		} {
			if c := contrast(Muted, ground); c < 7 {
				t.Errorf("dark %v: muted text on %s is "+
					"%.1f to 1, want 7", dark, name, c)
			}
		}
	}
}

// The outline of a word in the logo's colours is read against the page in
// both themes, 7 to 1; a word in another colour has the page's own.
func TestEdgeOf(t *testing.T) {
	defer SetTheme(false)
	for _, dark := range []bool{false, true} {
		SetTheme(dark)
		for _, c := range []rl.Color{Right, Wrong, Star, Blue} {
			if r := contrast(EdgeOf(c), Background); r < 7 {
				t.Errorf("dark %v: round %v %.2f to 1, want 7",
					dark, c, r)
			}
		}
		if EdgeOf(Muted) != Background {
			t.Errorf("dark %v: grey has an outline", dark)
		}
	}
}

// The colours are the logo's; contrast is met with the text's colour. The
// values are those of the Granum logo's file, in both themes, and the text
// on each is black or white, whichever is read best. Black on green and
// white on red cannot reach 7 to 1: there the logo's colour wins, and what
// the pair does reach is held.
func TestOnLogo(t *testing.T) {
	defer SetTheme(false)
	black := rl.NewColor(0x03, 0x03, 0x03, 255)
	for _, dark := range []bool{false, true} {
		SetTheme(dark)
		for _, c := range []struct {
			name       string
			is, logo   rl.Color
			ink, other rl.Color
			reach      float64
		}{
			{"green", Right, rl.NewColor(0x5A, 0xA4, 0x3C, 255),
				black, rl.White, 6.6},
			{"red", Wrong, rl.NewColor(0xD9, 0x30, 0x38, 255),
				rl.White, black, 4.6},
			{"gold", Star, rl.NewColor(0xF6, 0xB2, 0x21, 255),
				black, rl.White, 7},
			{"blue", Blue, rl.NewColor(0x28, 0x4D, 0xB2, 255),
				rl.White, black, 7},
		} {
			if c.is != c.logo {
				t.Errorf("dark %v: %s is %v, the logo's is %v",
					dark, c.name, c.is, c.logo)
			}
			ink, ok := OnLogo(c.is)
			if !ok || ink != c.ink {
				t.Errorf("dark %v: text on %s is %v, want %v",
					dark, c.name, ink, c.ink)
			}
			best := contrast(c.ink, c.logo)
			t.Logf("%s: %.2f, the other %.2f", c.name, best,
				contrast(c.other, c.logo))
			if best < c.reach {
				t.Errorf("text on %s is %.2f to 1, want %.1f",
					c.name, best, c.reach)
			}
			if contrast(c.other, c.logo) > best {
				t.Errorf("on %s the other is read better",
					c.name)
			}
		}
	}
}

// The text on the button that leads on is read as easily, 7 to 1, in both
// themes. In the dark its face is drawn darker than its fill, as the
// game's card is: 188 comes out as 171 (measured in a picture of
// cmd/preview, 2026-12-23).
func TestMainButton(t *testing.T) {
	defer SetTheme(false)
	for _, dark := range []bool{false, true} {
		SetTheme(dark)
		if c := contrast(OnMain, Shade(MainFill, 171.0/188)); c < 7 {
			t.Errorf("dark %v: %.2f to 1, want 7", dark, c)
		}
	}
}

// The text on the game's card is read as easily, 7 to 1, in both themes,
// also under the pointer. In the dark the card's face is drawn darker than
// its fill: 188 comes out as 171 on the screen (measured in a picture of
// cmd/preview, 2026-12-23). On paper the card is black, and its face can
// be taken as its fill.
func TestGameCard(t *testing.T) {
	defer SetTheme(false)
	for dark, face := range map[bool]float32{
		false: 1,
		true:  171.0 / 188,
	} {
		SetTheme(dark)
		for state, fill := range map[string]rl.Color{
			"at rest":    GameFill,
			"pointed at": HoverOf(GameFill),
		} {
			ground := Shade(fill, face)
			for name, ink := range map[string]rl.Color{
				"the title":           OnInk,
				"the rank and record": StarOnInk,
			} {
				if c := contrast(ink, ground); c < 7 {
					t.Errorf("dark %v, %s: %s is %.1f "+
						"to 1, want 7", dark, state,
						name, c)
				}
			}
		}
	}
}

// contrast is how much lighter one colour is than the other, from 1 (the
// same) to 21 (black and white), as WCAG reckons it.
func contrast(a, b rl.Color) float64 {
	light := func(c rl.Color) float64 {
		ch := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return 0.2126*ch(c.R) + 0.7152*ch(c.G) + 0.0722*ch(c.B)
	}
	la, lb := light(a), light(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

// A fingerprint is FNV-1a, a published recipe with published answers: the
// one for "a" is below. Baked pictures are found by names made of it, so
// another recipe would lose them all.
func TestFingerprint(t *testing.T) {
	start := NewFingerprint()
	f := start
	f.Byte('a')
	if want := Fingerprint(0xaf63dc4c8601ec8c); f != want {
		t.Errorf("of the letter a: %x, want %x", f, want)
	}
	// where one text ends and the next begins counts too
	one, other := start, start
	one.Text("ab")
	one.Text("c")
	other.Text("a")
	other.Text("bc")
	if one == other {
		t.Error("ab, c and a, bc have the same fingerprint")
	}
}
