package splash

import (
	"math"
	"os"
	"strings"
	"testing"

	"gehoer/internal/kit"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The timings are CSS's own, so the game's opening and the web page's
// move alike: they start at 0, end at 1 and never go back.
func TestTimings(t *testing.T) {
	for name, f := range map[string]func(float64) float64{
		"ease": ease, "sweepEase": sweepEase} {
		start, end := f(0), f(1)
		if math.Abs(start) > 1e-6 || math.Abs(end-1) > 1e-6 {
			t.Errorf("%s goes from %v to %v, want 0 to 1",
				name, start, end)
		}
		before := start
		for i := 1; i <= 100; i++ {
			now := f(float64(i) / 100)
			if now < before {
				t.Errorf("%s goes back at %d %%", name, i)
			}
			before = now
		}
	}
	// half way through its time, CSS's «ease» is 80 % done
	if got := ease(0.5); math.Abs(got-0.8024) > 0.0001 {
		t.Errorf("ease at a half is %.4f, want 0.8024", got)
	}
}

// The opening picture covers the game until its sweep is over, and does
// not go before the sweep has begun: the player never sees a half loaded
// game.
func TestClosed(t *testing.T) {
	l := &Screen{}
	if !l.Closed(1000, true) {
		t.Error("the game is shown before the sweep has begun")
	}
	l.sweepAt = 10
	if !l.Closed(10.1, true) {
		t.Error("the game is shown in the middle of the sweep")
	}
	if !l.Closed(12, false) {
		t.Error("the game is shown before its name is painted")
	}
	if l.Closed(12, true) {
		t.Error("the game is still covered two seconds later")
	}
	l.covered = true // the game has been shown
	if l.Closed(12, false) {
		t.Error("the picture closes again over the game")
	}
}

// The game's first frame makes the start screen's name, and may take longer
// than all of the fade. The picture covers it whole, and fades from the
// next on, in as long as it always has: never a hard cut (2026-12-28).
func TestFadeAfterFirstFrame(t *testing.T) {
	l := &Screen{sweepAt: 10}
	if a, gone := l.cover(10.6); a != 1 || gone {
		t.Errorf("the first frame is covered %.2f, want 1", a)
	}
	const second = 13.0 // the first frame took over two seconds
	if a, gone := l.cover(second); a != 1 || gone {
		t.Errorf("the fade begins at %.2f, want 1", a)
	}
	if a, gone := l.cover(second + introFade/2); a <= 0 || a >= 1 || gone {
		t.Errorf("half way the picture covers %.2f", a)
	}
	if a, gone := l.cover(second + introFade + 0.01); a != 0 || !gone {
		t.Errorf("after the fade it covers %.2f, gone: %v", a, gone)
	}
}

// The name is made without its own font too. That one is licensed and not
// in the repository, so whoever builds the app from it has none. The game
// is shown when the picture has turned into the name: with no name, it
// never was.
func TestNameWithoutItsFont(t *testing.T) {
	// no window, so no fonts: one with a single letter, ten high, and
	// nothing in it to paint
	letter := rl.Font{BaseSize: 10, CharsCount: 1,
		Texture: rl.Texture2D{ID: 1},
		Recs:    &rl.Rectangle{Width: 8, Height: 10},
		Chars:   &rl.GlyphInfo{AdvanceX: 9}}
	l := &Screen{w: 190, h: 60, k: 0.5, leland: letter}
	l.FontsLoaded(rl.Font{}, letter)
	if l.name.px == nil {
		t.Fatal("no name is on its way: the game would never be shown")
	}
	if px := <-l.name.px; len(px) != l.w*l.h {
		t.Errorf("the name is %d pixels, want %d", len(px), l.w*l.h)
	}
}

// The web page's loading picture has the same stage on its tag as the app.
func TestStageOnTheWeb(t *testing.T) {
	js, err := os.ReadFile("../../web/loading.js")
	if err != nil {
		t.Fatal(err)
	}
	want := `const STAGE = "` + kit.Stage + `";`
	if !strings.Contains(string(js), want) {
		t.Errorf("web/loading.js has no «%s»", want)
	}
}

// The picture fits on the screen, whichever way the phone is held.
func TestIntroBoxFits(t *testing.T) {
	w, h := look.ScreenWidth, look.ScreenHeight
	defer func() { look.ScreenWidth, look.ScreenHeight = w, h }()
	for _, s := range [][2]float32{{1200, 800}, {1733, 800},
		{800, 1733}} {
		look.ScreenWidth, look.ScreenHeight = s[0], s[1]
		b := introBox(0)
		if b.X < 0 || b.Y < 0 || b.X+b.Width > s[0] ||
			b.Y+b.Height > s[1] {
			t.Errorf("on a screen of %v it lies at %v", s, b)
		}
		if middle := b.X + b.Width/2; middle != s[0]/2 {
			t.Errorf("on a screen of %v its middle is at %v",
				s, middle)
		}
	}
}
