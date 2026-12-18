//go:build tinyweb

package main

// The browser build with TinyGo (Sak 206): Go and raylib in one
// WebAssembly program. The page starts the game (gehoer_start) and then
// calls a frame whenever the screen wants one (web/wasm/glue.c).
// The files lie in Emscripten's files in memory (build-wasm.sh),
// where raylib reads them and Go too (internal/files/cfs_tinyweb.go).

/*
int gehoer_dark(void);
int gehoer_lang(void);
int gehoer_take_backs(void);
void gehoer_want_back(int want);
*/
import "C"

import (
	"gehoer/internal/drill"
	"gehoer/internal/game"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// prepare ties the game to what the page knows. The page hands it over
// when it happens and C keeps it (web/wasm/platform.js, glue.c): here
// it is read from the program's own memory, at no cost to a frame.
func prepare() {
	look.DarkMode = func() bool { return C.gehoer_dark() != 0 }
	drill.SystemBokmal = func() bool { return C.gehoer_lang() == 1 }
	drill.SystemEnglish = func() bool { return C.gehoer_lang() == 2 }
	// WindowSize is in the canvas's own pixels, so one each
	look.DrawScale = func() float32 { return 1 }
	// the back gesture and button: a step of the history
	game.Back = func() bool { return C.gehoer_take_backs() > 0 }
	wanted := false // the page is told only when it changes
	game.WantBack = func(want bool) {
		if want == wanted {
			return
		}
		wanted = want
		n := C.int(0)
		if want {
			n = 1
		}
		C.gehoer_want_back(n)
	}
	fingers() // cmd/gehoer/main_tinyweb_touch.go; nothing with a mouse
}

// tapNow sounds a key the moment the finger comes down, called by the
// page between two frames (glue.c, gehoer_tap).
//
//export gehoer_tap_now
func tapNow(x, y float32) {
	if fingerBuild && game.TapNow != nil {
		game.TapNow(rl.NewVector2(x, y))
	}
}

// slideNow sounds the key a sliding finger has just come onto.
//
//export gehoer_slide_now
func slideNow(x, y float32) {
	if fingerBuild && game.SlideNow != nil {
		game.SlideNow(rl.NewVector2(x, y))
	}
}

// voiceArrived: the voice's recordings have come, after the game began
// (web/wasm/platform.js, voice).
//
//export gehoer_voice_arrived
func voiceArrived() {
	if game.VoiceArrived != nil {
		game.VoiceArrived()
	}
}

func main() {}

var g *game.Game

// gehoerStart opens the window and makes the game, once.
//
//export gehoer_start
func gehoerStart() {
	// the window's size in points, drawn at the screen's pixels, as
	// on a Retina Mac; raylib follows the browser window as it changes
	flags := uint32(rl.FlagWindowHighdpi | rl.FlagWindowResizable)
	if !fingerBuild {
		flags |= rl.FlagMsaa4xHint
	}
	rl.SetConfigFlags(flags)
	prepare()
	rl.InitWindow(1200, 800, "Gehør")
	game.FitScreen()
	g = game.New()
	g.Run() // keeps the frame; the page calls it (internal/game/loop_tinyweb.go)
}
