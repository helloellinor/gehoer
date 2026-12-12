//go:build js && touch

package main

import (
	"strings"
	"syscall/js"

	"gehoer/game"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// canvasAt is where the pointer event e is on the canvas, in its pixels:
// by the canvas's own pixels per CSS pixel, which the page may cap below
// the phone's (web/index.html, malKant; Sak 100)
func canvasAt(canvas, e js.Value) rl.Vector2 {
	r := canvas.Call("getBoundingClientRect")
	ratio := canvas.Get("width").Float() / r.Get("width").Float()
	x := (e.Get("clientX").Float() - r.Get("left").Float()) * ratio
	y := (e.Get("clientY").Float() - r.Get("top").Float()) * ratio
	return rl.NewVector2(float32(x), float32(y))
}

// fingers hands the game every finger that came down, as the Android build
// does: the page gathers them (web/index.html), so no quick tap is lost
// between two frames.
func fingers() {
	taps := js.Global().Get("gehoerTrykk")
	game.Taps = func() []rl.Vector2 {
		n := taps.Length() / 2
		out := make([]rl.Vector2, n)
		for i := range out {
			out[i] = rl.NewVector2(float32(taps.Index(2*i).Float()), float32(taps.Index(2*i+1).Float()))
		}
		taps.Set("length", 0)
		return out
	}
	// a key sounds the moment the finger comes down, not at the next frame
	canvas := js.Global().Get("document").Call("getElementById", "canvas")
	canvas.Call("addEventListener", "pointerdown", js.FuncOf(func(_ js.Value, a []js.Value) any {
		if game.TapNow != nil {
			game.TapNow(canvasAt(canvas, a[0]))
		}
		return nil
	}))
	// the finger as the page sees it, read by every frame (game.Finger),
	// and a key sounded the moment a sliding finger comes onto it
	var finger rl.Vector2
	var down bool
	at := func(e js.Value) rl.Vector2 { return canvasAt(canvas, e) }
	on := func(t string, f func(e js.Value)) {
		h := func(_ js.Value, a []js.Value) any {
			f(a[0])
			return nil
		}
		canvas.Call("addEventListener", t, js.FuncOf(h))
	}
	on("pointerdown", func(e js.Value) {
		if e.Get("isPrimary").Bool() {
			finger, down = at(e), true
		}
	})
	on("pointermove", func(e js.Value) {
		if !e.Get("isPrimary").Bool() || !down {
			return
		}
		finger = at(e)
		if game.SlideNow != nil {
			game.SlideNow(finger)
		}
	})
	up := func(e js.Value) {
		if e.Get("isPrimary").Bool() {
			down = false
		}
	}
	on("pointerup", up)
	on("pointercancel", up)
	game.Finger = func() (rl.Vector2, bool) { return finger, down }
	game.Cutout = cutout
	game.ScreenCorner = screenCorner
	game.Haptic = func(kind int) {
		if v := js.Global().Get("navigator").Get("vibrate"); v.Truthy() {
			js.Global().Get("navigator").Call("vibrate", 10+10*kind)
		}
	}
}

// cutout is the camera hole, in canvas pixels, as the Android build gives
// it. A page learns only how far the safe area keeps in from each edge
// (gehoerMaal in web/index.html, in CSS pixels), not where the hole is:
// it is taken to sit in the middle of that edge, a little wider than deep,
// as on most phones.
func cutout() [4]float32 {
	w, h := pixels() // reads the measures
	ratio := float32(maal[2])
	top, right, left := float32(maal[3])*ratio, float32(maal[4])*ratio, float32(maal[6])*ratio
	W, H := float32(w), float32(h)
	switch {
	case top > 0:
		return [4]float32{W/2 - top*0.6, 0, W/2 + top*0.6, top}
	case left > 0:
		return [4]float32{0, H/2 - left*0.6, left, H/2 + left*0.6}
	case right > 0:
		return [4]float32{W - right, H/2 - right*0.6, W, H/2 + right*0.6}
	}
	return [4]float32{}
}

// screenCorner is the radius of the screen's round corners, in canvas
// pixels, while the game fills the whole screen; 0 while it does not (in a
// window, or under the browser's bars), where it meets no screen corner.
//
// A page cannot ask the phone for its corners. An iPhone or iPad is known
// by the size of its screen, and its radius is Apple's for that model
// (iosCorner). Android phones are too many to know: the radius is taken as
// on the phone the game was made on, 100 pixels of a screen 1080 wide, the
// same share of any other; the Android app reads the true one.
func screenCorner() float32 {
	w, h := pixels() // reads the measures, the screen's size among them
	ratio := maal[2]
	cw, ch := maal[7], maal[8] // the screen, in CSS points
	sw, sh := cw*ratio, ch*ratio
	near := func(a, b float64) bool { return a > b-4 && a < b+4 }
	if !(near(w, sw) && near(h, sh)) && !(near(w, sh) && near(h, sw)) {
		return 0
	}
	if apple.iphone || apple.ipad {
		return float32(iosCorner(min(cw, ch), max(cw, ch), apple.ipad) * ratio)
	}
	return float32(min(w, h) * 100 / 1080)
}

// apple tells an iPhone or iPad from the browser's name for itself, once:
// asked every frame, the browser's answer is a cost on a phone.
var apple = func() (a struct{ iphone, ipad bool }) {
	nav := js.Global().Get("navigator")
	ua := nav.Get("userAgent").String()
	a.ipad = strings.Contains(ua, "iPad") || strings.Contains(ua, "Macintosh") && nav.Get("maxTouchPoints").Int() > 1
	a.iphone = strings.Contains(ua, "iPhone")
	return
}()

// iosCorner is the corner radius, in points, of the iPhone or iPad with a
// screen of w × h points (upright); 0 for the square-cornered ones.
func iosCorner(w, h float64, ipad bool) float64 {
	if ipad {
		// the iPads without a home button have round corners, all alike
		switch {
		case w == 768 && h == 1024, w == 810 && h == 1080, w == 834 && h == 1112:
			return 0 // with a home button
		}
		return 18
	}
	switch [2]float64{w, h} {
	case [2]float64{375, 812}: // X, XS, 11 Pro
		return 39
	case [2]float64{414, 896}: // XR, 11 (XS Max and 11 Pro Max are 39)
		return 41.5
	case [2]float64{360, 780}: // 12 mini, 13 mini
		return 44
	case [2]float64{390, 844}: // 12, 12 Pro, 13, 13 Pro, 14, 16e
		return 47.33
	case [2]float64{428, 926}: // 12 Pro Max, 13 Pro Max, 14 Plus
		return 53.33
	case [2]float64{393, 852}, [2]float64{430, 932}: // 14 Pro to 16, Max and Plus
		return 55
	case [2]float64{402, 874}, [2]float64{440, 956}: // 16 Pro, 16 Pro Max
		return 62
	}
	return 0 // the ones with a home button: square corners
}
