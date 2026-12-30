package control

import (
	"slices"
	"testing"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Two pads and three fingers in one frame: each pad has its own, with the
// moment it came down. One with no moment, or an impossible one, has the
// frame's.
func TestStrikesHaveTheirMoments(t *testing.T) {
	// the window as big as the canvas: a finger's pixel is its point
	size := func() (float32, float32) {
		return look.ScreenWidth, look.ScreenHeight
	}
	old, seconds := look.SetDisplay(look.Display{WindowSize: size}),
		look.Seconds
	look.Seconds = func() float64 { return 10 }
	defer func() {
		look.SetDisplay(old)
		look.Seconds, fingers = seconds, false
	}()

	right := Button{Rect: rl.NewRectangle(500, 300, 400, 200)}
	left := Button{Rect: rl.NewRectangle(80, 300, 400, 200)}
	on := func(x float32, when float64) Tap {
		return Tap{At: rl.NewVector2(x, 400), When: when}
	}
	BeginFrame(func() []Tap {
		return []Tap{on(700, 9.99), on(200, 9.995), on(710, 0),
			on(210, 11), on(220, 3), on(230, 9.2)}
	})
	if at := Strikes(right); !slices.Equal(at, []float64{9.99, 10}) {
		t.Errorf("right: %v", at)
	}
	// the last one waited for a slow frame, and keeps its moment
	if at := Strikes(left); !slices.Equal(at,
		[]float64{9.995, 10, 10, 9.2}) {
		t.Errorf("left: %v", at)
	}

	// the piano: a finger that is up again is there, and one that is
	// still down is there once
	here := rl.NewVector2(200, 400)
	none := func() []Tap { return nil }
	one := func() []Tap { return []Tap{on(200, 9.99)} }
	for _, c := range []struct {
		name  string
		taps  func() []Tap
		fresh bool
		want  int
	}{
		{"up again before the frame", one, false, 1},
		{"still down", one, true, 1},
		{"held since before", none, false, 0},
		{"a platform with no taps", nil, true, 1},
	} {
		BeginFrame(c.taps)
		at := CameDown(here, c.fresh)
		if len(at) != c.want || c.want == 1 && at[0] != here {
			t.Errorf("%s: %v", c.name, at)
		}
	}

	DownAt = func(key int32) float64 { return 9.9 + float64(key)/1000 }
	defer func() { DownAt = nil }()
	if at := PressedAt(rl.KeySpace); at != 9.932 {
		t.Errorf("the space bar went down at %v", at)
	}
}
