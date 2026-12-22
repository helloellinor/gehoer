package look

// The lines above import "C" are C, which cgo builds with this file. The
// file's name ends in _darwin, so only a build for macOS takes it in.

/*
#cgo LDFLAGS: -framework CoreGraphics
#include <CoreGraphics/CoreGraphics.h>

// awakeDisplays counts the screens that are on, as raylib's window
// library (GLFW) does when it looks for one.
static int awakeDisplays(void) {
	CGDirectDisplayID ids[16];
	uint32_t n = 0;
	int awake = 0;
	CGGetOnlineDisplayList(16, ids, &n);
	for (uint32_t i = 0; i < n; i++)
		if (!CGDisplayIsAsleep(ids[i]))
			awake++;
	return awake;
}
*/
import "C"

// DisplayAsleep tells whether every screen is asleep, or there is none.
// raylib crashes when it opens a window then, a hidden one too, so
// cmd/preview and the tests with a window ask first.
func DisplayAsleep() bool { return C.awakeDisplays() == 0 }
