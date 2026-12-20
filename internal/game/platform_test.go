package game

import (
	"gehoer/internal/commons"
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
		Haptic: func(kind int) { f.haptics = append(f.haptics, kind) },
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
	if _, ok := cutout(); ok {
		t.Error("a camera hole on a platform with none")
	}
	g := new(Game).wire()
	g.offerBack()
	g.scheduleReminder()
}
