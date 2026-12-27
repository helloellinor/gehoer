//go:build tinyweb

package sound

/*
int gehoer_fade_start(void *buffer, int frames);
int gehoer_fade_done(int i);
void gehoer_fade_end(int i);
*/
import "C"

import (
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// mixer is the fades in raylib's mixer (fade.h, built into
// web/wasm/glue.c).
var mixer = fader{
	playing: rl.IsSoundPlaying,
	stop:    rl.StopSound,
	start: func(b *rl.AudioBuffer, frames int) int {
		return int(C.gehoer_fade_start(unsafe.Pointer(b),
			C.int(frames)))
	},
	done: func(i int) bool { return C.gehoer_fade_done(C.int(i)) != 0 },
	end:  func(i int) { C.gehoer_fade_end(C.int(i)) },
}
