//go:build !js && !tinyweb

package game

import rl "github.com/gen2brain/raylib-go/raylib"

// busy is used by the web page's loop only (loop_js.go).
var busy func() bool

// loop runs frame once per frame until the window closes.
func loop(frame func()) {
	for !rl.WindowShouldClose() {
		frame()
	}
}
