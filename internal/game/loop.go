//go:build !js && !tinyweb

package game

import rl "github.com/gen2brain/raylib-go/raylib"

// loop runs frame once per frame until the window closes.
func loop(frame func()) {
	for !rl.WindowShouldClose() {
		frame()
	}
}
