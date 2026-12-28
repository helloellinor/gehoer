package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"slices"
	"testing"
	"time"
)

// fakePlatform is a platform for the tests: a phone with no screen of
// its own, which notes what the game asks of it. The hooks it leaves
// nil are the game's own way, as on a Mac.
type fakePlatform struct {
	haptics   []int       // Haptic's kinds, in turn
	backs     int         // backs come and not yet taken
	wantBack  []bool      // what WantBack was told, in turn
	reminders []time.Time // Remind's times, in turn
}

// Platform is the Platform to give New.
func (f *fakePlatform) Platform() Platform {
	return Platform{
		// what the scenes and traces are written in
		Languages: func() []string { return []string{"nn-NO"} },
		Haptic:    func(kind int) { f.haptics = append(f.haptics, kind) },
		Back: func() bool {
			if f.backs == 0 {
				return false
			}
			f.backs--
			return true
		},
		WantBack: func(want bool) {
			f.wantBack = append(f.wantBack, want)
		},
		Remind: func(at time.Time, title, text string) {
			f.reminders = append(f.reminders, at)
		},
	}
}

// The game asks the platform it was given.
func TestPlatformAsked(t *testing.T) {
	was := platform
	defer func() {
		platform, buzzOff = was, false
		frameBack, wantsBack = false, false
	}()
	f := new(fakePlatform)
	platform = f.Platform()

	buzz(hapticWrong)
	buzzOff = true // the setting that keeps the phone still
	buzz(hapticTick)
	if want := []int{hapticWrong}; !slices.Equal(f.haptics, want) {
		t.Errorf("buzzes %v, want %v", f.haptics, want)
	}

	f.backs = 1
	if readBack(); !frameBack {
		t.Error("a back came, and the frame did not take it")
	}
	if readBack(); frameBack {
		t.Error("one back was taken twice")
	}

	g := new(Game).wire()
	g.Screen = commons.ScreenSettings // a screen to go back from
	g.offerBack()
	g.offerBack() // the same again: the platform is not told twice
	if want := []bool{true}; !slices.Equal(f.wantBack, want) {
		t.Errorf("WantBack told %v, want %v", f.wantBack, want)
	}
}

// What the packages under the game ask for reaches them, every field of
// it, and is gone again when the next platform does not give it.
func TestApplyPlatform(t *testing.T) {
	was := platform
	offset := drill.UTCOffset
	w, h := look.ScreenWidth, look.ScreenHeight
	old := look.SetDisplay(look.Display{})
	defer func() {
		platform, drill.UTCOffset = was, offset
		look.ScreenWidth, look.ScreenHeight = w, h
		look.SetDisplay(old)
	}()

	applyPlatform(Platform{
		Display: look.Display{
			DarkMode:     func() bool { return true },
			DrawScale:    func() float32 { return 3 },
			PointScale:   func() float32 { return 2 },
			WindowSize:   wide,
			ScreenCorner: func() float32 { return 40 },
		},
		UTCOffset: func(time.Time) int { return 3600 },
	})
	if !look.DarkMode() || look.DrawScale() != 3 ||
		look.PointScale() != 2 || look.ScreenCorner() != 40 {
		t.Error("look does not have the platform's display")
	}
	// the canvas is shaped to the window at once: 800 high, 2 to 1
	if look.ScreenWidth != 1600 || look.ScreenHeight != 800 {
		t.Errorf("the canvas is %v by %v, want 1600 by 800",
			look.ScreenWidth, look.ScreenHeight)
	}
	if drill.UTCOffset == nil || drill.UTCOffset(time.Time{}) != 3600 {
		t.Error("drill does not have the platform's clock")
	}

	applyPlatform(Platform{})
	if look.DarkMode() || look.PointScale() != 1 ||
		look.ScreenCorner() != 0 || drill.UTCOffset != nil {
		t.Error("a platform that gives nothing has the last one's")
	}
}

// wide is a window twice as wide as it is high.
func wide() (float32, float32) { return 2000, 1000 }

// A platform with no hooks at all, as the tools give: nothing is asked
// of it and nothing breaks.
func TestPlatformNone(t *testing.T) {
	was := platform
	defer func() { platform = was }()
	platform = Platform{}

	buzz(hapticHeavy)
	if readBack(); frameBack {
		t.Error("a back came from a platform with none")
	}
	g := new(Game).wire()
	if g.Canvas().Hole.Width > 0 {
		t.Error("a camera hole on a platform with none")
	}
	g.offerBack()
	g.scheduleReminder()
}
