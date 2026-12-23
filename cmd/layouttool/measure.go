package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"time"
)

// meter measures the game screen for 300 frames: how long each takes and
// what it allocates. The profile it writes to file tells from where (go
// tool pprof), and the one beside it, file.cpu, where the time goes. With
// no file it does nothing.
type meter struct {
	file   string
	before runtime.MemStats
	start  time.Time
}

// the frames it measures from and to: the first ones load
const meterFrom, meterFrames = 30, 300

// frame is called before each frame, and tells when the last is measured.
func (m *meter) frame(n int) (done bool) {
	switch {
	case m.file == "":
	case n == meterFrom:
		m.begin()
	case n == meterFrom+meterFrames:
		m.end()
		return true
	}
	return false
}

func (m *meter) begin() {
	runtime.ReadMemStats(&m.before)
	m.start = time.Now()
	c, err := os.Create(m.file + ".cpu")
	if err == nil {
		err = pprof.StartCPUProfile(c)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "cpu profile:", err)
	}
}

func (m *meter) end() {
	pprof.StopCPUProfile()
	var after runtime.MemStats
	runtime.ReadMemStats(&after)
	fmt.Printf("per ramme: %d allokeringar, %d byte, %v\n",
		(after.Mallocs-m.before.Mallocs)/meterFrames,
		(after.TotalAlloc-m.before.TotalAlloc)/meterFrames,
		time.Since(m.start)/meterFrames)
	f, err := os.Create(m.file)
	if err == nil {
		err = pprof.Lookup("allocs").WriteTo(f, 0)
		err = errors.Join(err, f.Close())
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "allocs profile:", err)
	}
}
