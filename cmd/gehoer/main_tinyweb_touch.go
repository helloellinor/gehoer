//go:build tinyweb && touch

package main

/*
int gehoer_apple(void);
float gehoer_measure(int i);
int gehoer_finger_down(void);
float gehoer_finger_x(void);
float gehoer_finger_y(void);
int gehoer_take_taps(float *out, double *ago);
void gehoer_vibrate(int ms);
*/
import "C"

import (
	"gehoer/internal/control"
	"gehoer/internal/game"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// fingerBuild: the game is laid out for fingers here.
const fingerBuild = true

// the measures the page hands over (glue.c, sida.maal)
const (
	insetTop = iota
	insetRight
	insetBottom
	insetLeft
	screenW
	screenH
	pixelRatio
)

func measure(i int) float32 { return float32(C.gehoer_measure(C.int(i))) }

// fingers hands the game every finger that came down, as the Android
// build does: the page gathers them, so no quick tap is lost between
// two frames (web/wasm/platform.js). It gives p what a phone has.
func fingers(p *game.Platform) {
	var buf [64]C.float
	var ago [32]C.double
	p.Taps = func() []control.Tap {
		n := int(C.gehoer_take_taps(&buf[0], &ago[0]))
		if n == 0 {
			return nil
		}
		now := look.Seconds()
		out := make([]control.Tap, n)
		for i := range out {
			out[i] = control.Tap{
				At: rl.NewVector2(float32(buf[2*i]),
					float32(buf[2*i+1])),
				When: now - float64(ago[i]),
			}
		}
		return out
	}
	p.Finger = func() (rl.Vector2, bool) {
		at := rl.NewVector2(float32(C.gehoer_finger_x()),
			float32(C.gehoer_finger_y()))
		return at, C.gehoer_finger_down() != 0
	}
	p.Cutout = cutout
	p.ScreenCorner = screenCorner
	p.Haptic = func(kind int) { C.gehoer_vibrate(C.int(10 + 10*kind)) }
}

// cutout is the camera hole, in canvas pixels, as the Android build
// gives it. A page learns only how far the safe area keeps in from
// each edge, not where the hole is: it is taken to sit in the middle
// of that edge, a little wider than deep, as on most phones.
func cutout() [4]float32 {
	k := measure(pixelRatio)
	top, right, left := measure(insetTop)*k, measure(insetRight)*k,
		measure(insetLeft)*k
	W, H := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	switch {
	case top > 0:
		return [4]float32{W/2 - top*0.6, 0, W/2 + top*0.6, top}
	case left > 0:
		return [4]float32{0, H/2 - left*0.6, left, H/2 + left*0.6}
	case right > 0:
		return [4]float32{W - right, H/2 - right*0.6, W,
			H/2 + right*0.6}
	}
	return [4]float32{}
}

// screenCorner is the radius of the screen's round corners, in canvas
// pixels, while the game fills the whole screen; 0 while it does not
// (in a window, or under the browser's bars), where it meets no screen
// corner. A page cannot ask the phone for its corners: an iPhone or
// iPad is known by its screen's size (iosCorner); for an Android phone
// the radius is taken as 100 pixels of a screen 1080 wide.
func screenCorner() float32 {
	w, h := float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())
	k := float64(measure(pixelRatio))
	cw, ch := float64(measure(screenW)), float64(measure(screenH))
	sw, sh := cw*k, ch*k
	near := func(a, b float64) bool { return a > b-4 && a < b+4 }
	if !(near(w, sw) && near(h, sh)) && !(near(w, sh) && near(h, sw)) {
		return 0
	}
	if a := int(C.gehoer_apple()); a != 0 {
		return float32(iosCorner(min(cw, ch), max(cw, ch), a == 2) * k)
	}
	return float32(min(w, h) * 100 / 1080)
}
