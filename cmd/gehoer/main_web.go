//go:build js

package main

import (
	"runtime/debug"
	"syscall/js"
	"unsafe"

	"gehoer"
	"gehoer/internal/drill"
	"gehoer/internal/files"
	"gehoer/internal/game"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// the game's files, built into the program (files_js.go at the top)
var builtIn = gehoer.Files

// maal holds the page's measures (gehoerMaal in web/index.html): the
// canvas's size in CSS pixels, the pixel ratio, the safe area's distance in
// from the top, right, bottom and left edges, and the screen's size in CSS
// pixels. The page updates them when
// the window changes; reading them is one copy, made many times a frame.
var (
	measureBuf js.Value
	measure    [9]float64
)

func readMeasures() {
	if measureBuf.IsUndefined() {
		measureBuf = js.Global().Get("gehoerMaalBytes")
	}
	js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&measure[0])), 8*len(measure)), measureBuf)
}

// pixels is the size of the canvas in screen pixels: on a Retina screen
// twice its size in CSS pixels.
func pixels() (w, h float64) {
	readMeasures()
	return measure[0] * measure[2], measure[1] * measure[2]
}

func prepare() (width, height int32) {
	// light or dark, as the phone or computer is set: the page is asked
	// once, and the answer it keeps up to date is read every frame
	darkQuery := js.Global().Call("matchMedia", "(prefers-color-scheme: dark)")
	look.DarkMode = func() bool { return darkQuery.Get("matches").Bool() }
	// bokmål or nynorsk as the page found it: chosen before, or the browser's
	drill.SystemBokmal = func() bool {
		f := js.Global().Get("gehoerBokmal")
		return f.Type() == js.TypeFunction && f.Invoke().Bool()
	}
	drill.SystemEnglish = func() bool {
		f := js.Global().Get("gehoerEngelsk")
		return f.Type() == js.TypeFunction && f.Invoke().Bool()
	}
	// the heap is a few megabytes: let it grow to five times what lives
	// before collecting, so the collector, which stops the page's one
	// thread, comes a quarter as often and takes fewer frames
	debug.SetGCPercent(400)
	files.Embedded = builtIn
	rl.AddFileSystem(builtIn)
	// raylib on the web draws at CSS pixels, which is blurred on a Retina
	// screen. So the canvas is made as large as the screen pixels, and the
	// page shrinks it back to the window. raylib scales the pointer itself.
	look.OwnProjection = true
	// WindowSize is in the canvas's own pixels, so one each: asked of
	// raylib, it crossed the bridge twice a call, and the metal faces ask
	// for every pixel (internal/game/metalface.go; 473 000 calls in one frame, Sak 100)
	look.DrawScale = func() float32 { return 1 }
	// the size raylib was last given: asked many times a frame, raylib
	// would answer each time across the bridge into its own memory
	var size [2]float64
	look.WindowSize = func() (float32, float32) {
		w, h := pixels()
		if w != size[0] || h != size[1] {
			rl.SetWindowSize(int(w), int(h))
			size = [2]float64{w, h}
		}
		return float32(w), float32(h)
	}
	fingers()
	// the back gesture and button: a step of the history (web/index.js)
	game.Back = func() bool {
		if js.Global().Get("gehoerTilbake").Int() == 0 {
			return false
		}
		js.Global().Set("gehoerTilbake", 0)
		return true
	}
	game.WantBack = func(want bool) { js.Global().Call("gehoerVilTilbake", want) }
	w, h := pixels()
	return int32(w), int32(h)
}
