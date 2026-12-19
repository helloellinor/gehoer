//go:build !js && !android && !tinyweb

package game

// The freeze watch (Sak 200): a goroutine of its own looks at the
// clock while the game runs. When one frame has stood for more than
// freezeAfter, it writes down where every goroutine stands, the main
// one too, so the line that holds the game up can be read afterwards
// in ~/Library/Logs/Gehør/frys.log. Once a frame.

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/pprof"
	"sync/atomic"
	"time"
)

const freezeAfter = 150 * time.Millisecond

var (
	frameStart atomic.Int64 // when the frame now running began, ns
	frameNo    atomic.Int64
)

// frameBegins marks the start of a frame, and starts the watch the
// first time.
func frameBegins() {
	if frameNo.Add(1) == 1 {
		go freezeWatch()
	}
	frameStart.Store(time.Now().UnixNano())
}

func freezeWatch() {
	// with no home, or no room for the log, there is no watch: the log
	// would land wherever the game was started from
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	dir := filepath.Join(home, "Library", "Logs", "Gehør")
	if os.MkdirAll(dir, 0o755) != nil {
		return
	}
	path := filepath.Join(dir, "frys.log")
	// the frame last written down, or passed over: once a frame
	var caught int64
	for range time.Tick(20 * time.Millisecond) {
		n := frameNo.Load()
		held := time.Since(time.Unix(0, frameStart.Load()))
		// resting, a frame waits on purpose (loop.go, Sak 261): it is
		// passed over, also in the moment after it wakes
		if resting.Load() {
			caught = n
		}
		if held < freezeAfter || n == caught {
			continue
		}
		caught = n
		f, err := os.OpenFile(path,
			os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			continue
		}
		fmt.Fprintf(f, "\n=== %s: frame %d has stood %v ===\n",
			time.Now().Format("15:04:05.000"), n, held)
		// the log is the only place to tell of a failure; part of the
		// stacks is still worth having
		_ = pprof.Lookup("goroutine").WriteTo(f, 2)
		f.Close()
	}
}
