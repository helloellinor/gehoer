package main

import (
	"fmt"
	"runtime"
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
func (c *camera) measure(g *game.Game, layout string) {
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
}
