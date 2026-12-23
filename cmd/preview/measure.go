package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"slices"
	"time"

	"gehoer/internal/game"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// measured are the shots whose frames are measured: Spel with its clock
// running, a lesson's question, and home.
var measured = []string{"spel", "leksjon", "heim"}

const (
	// frames drawn before the counting starts: the first ones make what
	// the later only show
	warmFrames     = 30
	measuredFrames = 90
)

// measure prints what a frame of some screens costs, a line for each: the
// layout, the shot, how many things a frame allocates, their bytes, and its
// time in milliseconds, drawing and all. No picture is saved.
// scripts/preview-diff.sh sets two versions of the code beside each other
// by these lines.
//
// The lines tell how much; a profile tells where. With a file's name in
// profile it writes two, for go tool pprof: what was allocated in the
// file, and the processor's time in the same name with .cpu after it. To
// note every allocation takes time, so the milliseconds are then too many.
func (c *camera) measure(g *game.Game, layout, profile string) (err error) {
	if profile != "" {
		stop, startErr := startProfile(profile)
		if startErr != nil {
			return startErr
		}
		defer func() { err = errors.Join(err, stop()) }()
	}
	rl.SetTargetFPS(0) // a frame's own time, with no wait for the next
	for _, s := range shots {
		if !slices.Contains(measured, s.name) {
			continue
		}
		s.set(g)
		for range warmFrames {
			c.drawFrame(g)
		}
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		for range measuredFrames {
			c.drawFrame(g)
		}
		took := time.Since(start)
		runtime.ReadMemStats(&after)
		fmt.Printf("frame %s %s %d %d %.2f\n", layout, s.name,
			(after.Mallocs-before.Mallocs)/measuredFrames,
			(after.TotalAlloc-before.TotalAlloc)/measuredFrames,
			took.Seconds()*1000/measuredFrames)
	}
	return nil
}

// startProfile begins the two profiles that measure tells of; stop ends
// and writes them.
func startProfile(file string) (stop func() error, err error) {
	cpu, err := os.Create(file + ".cpu")
	if err != nil {
		return nil, err
	}
	if err := pprof.StartCPUProfile(cpu); err != nil {
		return nil, errors.Join(err, cpu.Close())
	}
	// every allocation from here on, and not one now and then
	runtime.MemProfileRate = 1
	return func() error {
		pprof.StopCPUProfile()
		allocs, err := os.Create(file)
		if err != nil {
			return errors.Join(err, cpu.Close())
		}
		return errors.Join(cpu.Close(),
			pprof.Lookup("allocs").WriteTo(allocs, 0),
			allocs.Close())
	}, nil
}
