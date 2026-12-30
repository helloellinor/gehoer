//go:build tinyweb

package main

// The browser build with TinyGo (Sak 206): Go and raylib in one
// WebAssembly program. The page starts the game (gehoer_start) and then
// calls a frame whenever the screen wants one (web/wasm/glue.c).
// The files lie in Emscripten's files in memory (build-wasm.sh),
// where raylib reads them and Go too (internal/files/cfs_tinyweb.go).

/*
int gehoer_dark(void);
void gehoer_start_language(char *buf, int n);
int gehoer_take_backs(void);
void gehoer_want_back(int want);
int gehoer_utc_offset(double ms);
int gehoer_build(void);
double gehoer_pressed_ago(int key);
int gehoer_take_saved(void);
*/
import "C"

import (
	"strconv"
	"strings"
	"time"
	"unsafe"

	"gehoer/internal/files"
	"gehoer/internal/game"
	"gehoer/internal/localization"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// prepare ties the game to what the page knows. The page hands it over
// when it happens and C keeps it (web/wasm/platform.js, glue.c): here
// it is read from the program's own memory, at no cost to a frame.
func prepare() (p game.Platform) {
	p.DarkMode = func() bool { return C.gehoer_dark() != 0 }
	p.StartLanguage = startLanguage
	p.UTCOffset = func(t time.Time) int {
		return int(C.gehoer_utc_offset(C.double(t.UnixMilli())))
	}
	p.Build = func() string {
		if n := int(C.gehoer_build()); n != 0 {
			return "web " + strconv.FormatInt(int64(n), 16)
		}
		return "" // a page made without start.js, to time it
	}
	// made in the browser's console (CONTRIBUTING.md)
	p.RestoreWish = func() string {
		wish, _ := files.ReadAside("restore")
		return string(wish)
	}
	p.TakeSaved = func() bool { return C.gehoer_take_saved() != 0 }
	// WindowSize is in the canvas's own pixels, so one each
	p.DrawScale = func() float32 { return 1 }
	// the back gesture and button: a step of the history
	p.Back = func() bool { return C.gehoer_take_backs() > 0 }
	wanted := false // the page is told only when it changes
	p.WantBack = func(want bool) {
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
	p.DownAt = func(key int32) float64 {
		return look.Seconds() - float64(C.gehoer_pressed_ago(C.int(key)))
	}
	fingers(&p) // cmd/gehoer/main_tinyweb_touch.go; nothing with a mouse
	return p
}

// startLanguage is the page's: this browser remembers it, for the page, the
// voice and the game alike (web/language.js).
func startLanguage() *localization.Language {
	var buf [32]byte
	C.gehoer_start_language((*C.char)(unsafe.Pointer(&buf[0])),
		C.int(len(buf)))
	name, _, _ := strings.Cut(string(buf[:]), "\x00")
	return localization.LanguageNamed(name)
}

// The functions below marked //export are the ones the page calls, from
// C (web/wasm/glue.c). Go's own cgo asks that such a function is called
// the same in Go as in C; TinyGo does not mind. They keep C's names here
// too, underscores and all, so that go vet can read this file.

// gehoer_tap_now sounds a key the moment the finger comes down, called
// by the page between two frames (glue.c, gehoer_tap).
//
//export gehoer_tap_now
func gehoer_tap_now(x, y float32) {
	if fingerBuild && g != nil { // nil until the game is made
		g.TapNow(rl.NewVector2(x, y))
	}
}

// gehoer_slide_now sounds the key a sliding finger has just come onto.
//
//export gehoer_slide_now
func gehoer_slide_now(x, y float32) {
	if fingerBuild && g != nil {
		g.SlideNow(rl.NewVector2(x, y))
	}
}

// gehoer_voice_arrived: the voice's recordings have come, after the game
// began (web/wasm/platform.js, voice).
//
//export gehoer_voice_arrived
func gehoer_voice_arrived() {
	if g != nil { // else New unpacks what has come
		g.VoiceArrived()
	}
}

func main() {}

// g is the game, from gehoer_start on; nil before.
var g *game.Game

// gehoer_start opens the window and makes the game, once.
//
//export gehoer_start
func gehoer_start() {
	// the window's size in points, drawn at the screen's pixels, as
	// on a Retina Mac; raylib follows the browser window as it changes
	flags := uint32(rl.FlagWindowHighdpi | rl.FlagWindowResizable)
	if !fingerBuild {
		flags |= rl.FlagMsaa4xHint
	}
	rl.SetConfigFlags(flags)
	p := prepare()
	rl.InitWindow(1200, 800, "Gehør")
	g = game.New(p)
	// keeps the frame; the page calls it (internal/game/loop_tinyweb.go)
	g.Run()
}
