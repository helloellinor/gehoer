package game

// The answer button and the note beside the score keep one size as a right
// answer is praised (2026-12-27). This check draws the moment over and over
// with the words and the sparks taken away, and every picture is to be the
// same. It needs a window, the first there is (shapesMadeEarly): in a later
// one the materials, and with them the note, are black.

import (
	"bytes"
	"fmt"
	"testing"
	"unsafe"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	oneSizeMade  []string  // what TestMain found wrong
	oneSizeShots bool      // whether each frame is to be kept
	oneSizeShot  *rl.Image // the last one kept
)

// makeOneSize runs the check in g's window.
func makeOneSize(g *Game) (found []string) {
	oneSizeShots = true
	defer func() { oneSizeShots = false }()
	defer func(old func() float64) { look.Seconds = old }(look.Seconds)
	now := look.Seconds() + 100 // at 0 a star would just have landed
	look.Seconds = func() float64 { return now }
	FitScreen()
	for combo := 1; combo <= 5; combo++ {
		// from the combo below, which this answer lifts
		if combo > 1 {
			PreviewCombo(g, combo)
			g.streak--
		} else {
			PreviewGame(g)
			g.streak = 0
		}
		g.tickCombo(now)
		PreviewGameRight(g)
		if got := g.combo(); got != combo {
			found = append(found, fmt.Sprintf("×%d, want ×%d",
				got, combo))
		}
		g.tickCombo(now)
		g.q.bonus = bonus{}
		g.juice.shown = float32(g.juice.Score)
		g.juice.gainAt = 0 // the last heart beats a little for points
		g.syncChoiceButtons()
		g.Tick()
		g.stage.Clear()
		g.Draw() // what is made ready the first time it is drawn
		rl.UnloadImage(oneSizeShot)
		var first *rl.Image
		start := now
		for ; now < start+0.6; now += 0.05 {
			g.stage.Clear()
			g.Draw()
			shot := oneSizeShot
			if first == nil {
				first = shot
				continue
			}
			if r, same := changed(first, shot); !same {
				found = append(found, fmt.Sprintf("×%d, %.2f s "+
					"after the answer: %v has changed",
					combo, now-start, r))
			}
			rl.UnloadImage(shot)
		}
		rl.UnloadImage(first)
	}
	return found
}

// changed is the part of the picture that differs between two.
func changed(a, b *rl.Image) (r rl.RectangleInt32, same bool) {
	raw := func(i *rl.Image) []byte { // four bytes a pixel
		return unsafe.Slice((*byte)(i.Data), i.Width*i.Height*4)
	}
	if bytes.Equal(raw(a), raw(b)) {
		return r, true
	}
	x0, y0, x1, y1 := a.Width, a.Height, int32(-1), int32(-1)
	for y := range a.Height {
		for x := range a.Width {
			if !nearly(rl.GetImageColor(*a, x, y),
				rl.GetImageColor(*b, x, y)) {
				x0, y0 = min(x0, x), min(y0, y)
				x1, y1 = max(x1, x), max(y1, y)
			}
		}
	}
	return rl.RectangleInt32{X: x0, Y: y0, Width: x1 - x0 + 1,
		Height: y1 - y0 + 1}, x1 < 0
}

// TestOneSize tells what makeOneSize found.
func TestOneSize(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the picture needs a window: " + windowSkip)
	}
	for _, w := range oneSizeMade {
		t.Error(w)
	}
}
