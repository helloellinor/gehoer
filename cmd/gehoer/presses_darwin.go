//go:build !tinyweb

package main

// When a key or the mouse button went down, as the Mac itself has it: raylib
// takes them in once a frame, and tells only which frame it was.

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>
#include <time.h>

// by the Mac's own number of the key; the mouse button lies last
enum { KEYS = 256, MOUSE = KEYS };
static double pressed[KEYS + 1]; // seconds since the Mac was started

// watchPresses has every press the game is given noted first. It must wait
// till raylib has made its application, so it is put in the queue of the
// main thread, which that application empties. That is the drawing thread
// too, so the times need no lock.
static void watchPresses(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		NSEventMask mask =
			NSEventMaskKeyDown | NSEventMaskLeftMouseDown;
		[NSEvent addLocalMonitorForEventsMatchingMask:mask
			handler:^NSEvent *(NSEvent *e) {
			if (e.type == NSEventTypeLeftMouseDown)
				pressed[MOUSE] = e.timestamp;
			else if (!e.isARepeat && e.keyCode < KEYS)
				pressed[e.keyCode] = e.timestamp;
			return e;
		}];
	});
}

// pressedAgo is how long ago the press was, in seconds.
static double pressedAgo(int key) {
	return clock_gettime_nsec_np(CLOCK_UPTIME_RAW)/1e9 - pressed[key];
}
*/
import "C"

import (
	"gehoer/internal/control"
	"gehoer/internal/game"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// macKeys are the Mac's own numbers of the keys Rytme is struck with.
var macKeys = map[int32]C.int{
	control.Mouse: C.MOUSE, rl.KeySpace: 49, rl.KeyF: 3, rl.KeyJ: 38,
}

// timePresses gives p the moments of the presses.
func timePresses(p *game.Platform) {
	C.watchPresses()
	p.DownAt = func(key int32) float64 {
		k, ok := macKeys[key]
		if !ok {
			return 0
		}
		return look.Seconds() - float64(C.pressedAgo(k))
	}
}
