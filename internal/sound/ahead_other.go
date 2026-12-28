//go:build !tinyweb

package sound

import (
	"sync"

	"gehoer/internal/threads"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// aheadThread: the piano's recordings go the way of UnpackAhead. Here they
// have a thread of their own (NewPlayer).
const aheadThread = false

// ahead is a recording being unpacked, or lying ready.
type ahead struct {
	path    string
	wave    rl.Wave
	ready   bool
	dropped bool // nobody wants it any more
}

// aheads are the recordings handed over and not taken, by path. The lock
// is held for a moment only, never while one is unpacked.
var aheads = struct {
	sync.Mutex
	by      map[string]*ahead
	queue   []*ahead
	running bool
}{by: map[string]*ahead{}}

// unpackAhead hands one recording to the thread. It is a variable, as
// dropAhead is, so that a test can see what is handed over.
var unpackAhead = func(path string, _ bool) {
	a := &ahead{path: path}
	aheads.Lock()
	defer aheads.Unlock()
	aheads.by[path] = a
	aheads.queue = append(aheads.queue, a)
	if !aheads.running {
		aheads.running = true
		threads.Start(unpackQueue)
	}
}

// unpackQueue unpacks what is in the queue, till nothing is.
func unpackQueue() {
	aheads.Lock()
	defer aheads.Unlock()
	for len(aheads.queue) > 0 {
		a := aheads.queue[0]
		aheads.queue = aheads.queue[1:]
		if a.dropped {
			continue
		}
		aheads.Unlock()
		w := rl.LoadWave(a.path)
		if w.FrameCount > 0 {
			// 16 bits a sample, half of what the unpacking gives
			rl.WaveFormat(&w, int32(w.SampleRate), 16,
				int32(w.Channels))
		}
		aheads.Lock()
		if a.dropped {
			rl.UnloadWave(w)
			continue
		}
		a.wave, a.ready = w, true
	}
	aheads.running = false
}

// dropAhead throws a recording away, unpacked or not.
var dropAhead = func(path string) {
	if w, _, ok := unpackedAhead(path); ok {
		rl.UnloadWave(w)
	}
}

// unpackedAhead takes the recording at path, if it is ready; if not, the
// thread lets it be, and the caller unpacks it.
func unpackedAhead(path string) (w rl.Wave, s rl.Sound, ok bool) {
	aheads.Lock()
	defer aheads.Unlock()
	a := aheads.by[path]
	if a == nil {
		return w, s, false
	}
	delete(aheads.by, path)
	a.dropped = !a.ready
	return a.wave, s, a.ready && a.wave.FrameCount > 0
}
