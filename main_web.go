//go:build js

package main

import (
	"embed"
	"runtime/debug"
	"syscall/js"
	"unsafe"

	"gehoer/fil"
	"gehoer/game"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The browser has no disk to read from, so the files the game needs are built
// into the program. The voice is not: the page fetches it once the game is
// running (web/index.js), as it is most of the download. Nor is the
// piano: the page fetches and decodes it itself (web/ljod.js), and built
// in it made the program bigger to compile and was copied twice.
//
//go:embed assets/fonts/hus
//go:embed assets/bakt
//go:embed assets/fonts/Leland/Leland.otf assets/fonts/Leland/leland_metadata.json
//go:embed external/smufl/metadata/glyphnames.json external/smufl/metadata/ranges.json external/smufl/metadata/classes.json
var filer embed.FS

// maal holds the page's measures (gehoerMaal in web/index.html): the
// canvas's size in CSS pixels, the pixel ratio, the safe area's distance in
// from the top, right, bottom and left edges, and the screen's size in CSS
// pixels. The page updates them when
// the window changes; reading them is one copy, made many times a frame.
var (
	maalBuf js.Value
	maal    [9]float64
)

func lesMaal() {
	if maalBuf.IsUndefined() {
		maalBuf = js.Global().Get("gehoerMaalBytes")
	}
	js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&maal[0])), 8*len(maal)), maalBuf)
}

// pixels is the size of the canvas in screen pixels: on a Retina screen
// twice its size in CSS pixels.
func pixels() (w, h float64) {
	lesMaal()
	return maal[0] * maal[2], maal[1] * maal[2]
}

func prepare() (width, height int32) {
	// light or dark, as the phone or computer is set: the page is asked
	// once, and the answer it keeps up to date is read every frame
	darkQuery := js.Global().Call("matchMedia", "(prefers-color-scheme: dark)")
	game.DarkMode = func() bool { return darkQuery.Get("matches").Bool() }
	// bokmål or nynorsk as the page found it: chosen before, or the browser's
	game.SystemBokmal = func() bool {
		f := js.Global().Get("gehoerBokmal")
		return f.Type() == js.TypeFunction && f.Invoke().Bool()
	}
	game.SystemEnglish = func() bool {
		f := js.Global().Get("gehoerEngelsk")
		return f.Type() == js.TypeFunction && f.Invoke().Bool()
	}
	// the heap is a few megabytes: let it grow to five times what lives
	// before collecting, so the collector, which stops the page's one
	// thread, comes a quarter as often and takes fewer frames
	debug.SetGCPercent(400)
	fil.Inne = filer
	rl.AddFileSystem(filer)
	// raylib on the web draws at CSS pixels, which is blurred on a Retina
	// screen. So the canvas is made as large as the screen pixels, and the
	// page shrinks it back to the window. raylib scales the pointer itself.
	game.OwnProjection = true
	// WindowSize is in the canvas's own pixels, so one each: asked of
	// raylib, it crossed the bridge twice a call, and the metal faces ask
	// for every pixel (game/metall.go; 473 000 calls in one frame, Sak 100)
	game.DrawScale = func() float32 { return 1 }
	// the size raylib was last given: asked many times a frame, raylib
	// would answer each time across the bridge into its own memory
	var size [2]float64
	game.WindowSize = func() (float32, float32) {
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
