// layouttool is the layout tool: Gehør as the phone shows it, in a window
// on the Mac, with a panel beside it for working together with Claude.
// Drag the parts of a screen to where they ought to be; turn the wheel
// over the name to make it larger or smaller; O turns the phone; R puts
// this way of holding it back as it was. The panel shows Claude's
// proposals (build/forslag.json), the dials, and a note; «Godta» writes
// the answer to build/svar.json. See internal/game/layouttool.go and
// internal/dev/panel.go.
// Start it with scripts/layout-tool.sh from the project folder.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"time"

	"gehoer/internal/dev"
	"gehoer/internal/game"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// the phone: its screen in pixels, upright, and its camera hole; and the
// panel's width, in window points
const (
	phoneW, phoneH = 1080, 2392
	panelW         = 440
	macW, macH     = 1200, 800 // the Mac app's window, in points
)

var camera = [4]float32{519, 47, 562, 90}

func main() {
	if look.DisplayAsleep() {
		fmt.Fprintln(os.Stderr, look.ErrDisplayAsleep)
		os.Exit(1)
	}
	// progress and cards go to a folder of their own, never the player's
	home, _ := os.MkdirTemp("", "flytt")
	defer os.RemoveAll(home)
	os.Setenv("HOME", home)
	// LAYOUT_DARK=1: the dark theme
	var p game.Platform
	if os.Getenv("LAYOUT_DARK") != "" {
		p.DarkMode = func() bool { return true }
	}
	// LAYOUT_LANGUAGE=english (or bokmål): the game in that language
	if l := os.Getenv("LAYOUT_LANGUAGE"); l != "" {
		dir, _ := os.UserConfigDir()
		dir = filepath.Join(dir, "gehoer")
		err := os.MkdirAll(dir, 0o755)
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, "framgang.json"),
				[]byte(`{"lang":"`+l+`"}`), 0o644)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "LAYOUT_LANGUAGE:", err)
			os.Exit(1)
		}
	}
	// LAYOUT_PICTURE=<file.png>: draw a few frames in a hidden window,
	// save, end
	shot := os.Getenv("LAYOUT_PICTURE")
	// mac: the Mac app's game screen (built without -tags touch:
	// scripts/layout-tool.sh mac)
	mac := len(os.Args) > 1 && os.Args[1] == "mac"
	flags := uint32(rl.FlagWindowHighdpi | rl.FlagMsaa4xHint)
	// measuring (LAYOUT_MEASURE) is hidden too: nothing on the screen
	if shot != "" || os.Getenv("LAYOUT_MEASURE") != "" {
		flags |= rl.FlagWindowHidden
	}
	rl.SetConfigFlags(flags)
	if mac {
		rl.InitWindow(macW+panelW, macH, "Gehør – flytt (Mac)")
	} else {
		rl.InitWindow(phoneW/2+panelW, phoneH/2, "Gehør – flytt")
	}
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)
	upright := true
	// window pixels per point: 2 on a Retina screen
	scale := func() float32 {
		px, pt := rl.GetRenderWidth(), rl.GetScreenWidth()
		return float32(px) / float32(pt)
	}
	// the phone is the window less the panel, on the left
	phone := func() (float32, float32) {
		return float32(rl.GetRenderWidth()) - panelW*scale(),
			float32(rl.GetRenderHeight())
	}
	p.WindowSize = phone
	// the window is measured in pixels here
	p.DrawScale = func() float32 { return 1 }
	p.PointScale = scale
	short := func() float32 { w, h := phone(); return min(w, h) }
	// the phone's corners: a radius of 100 of its pixels, at the
	// window's scale
	p.ScreenCorner = func() float32 { return 100 * short() / phoneW }
	if mac {
		p.ScreenCorner = func() float32 { return 0 }
	}
	p.Cutout = func() [4]float32 {
		if mac {
			return [4]float32{}
		}
		k := short() / phoneW
		if !upright {
			// lying with its top to the left: the hole on the left
			// edge, in the middle
			return [4]float32{
				camera[1] * k, camera[0] * k,
				camera[3] * k, camera[2] * k,
			}
		}
		return [4]float32{
			camera[0] * k, camera[1] * k,
			camera[2] * k, camera[3] * k,
		}
	}
	// the panel beside the phone; g is there before the first frame
	var g *game.Game
	p.AfterDraw = func() {
		w, _ := phone()
		dev.DrawPanel(g, w)
	}
	game.Arranging = true
	g = game.New(p)
	if shot != "" {
		// a picture for a build (bake-assets.sh): no sound out of the
		// speakers; the window for arranging keeps its sound
		rl.SetMasterVolume(0)
	}
	g.PreviewRecord()
	screenName := os.Getenv("LAYOUT_SCREEN")
	switch screenName {
	case "spel":
		g.PreviewGame() // the game screen, in a run with a combo
	case "leksjon":
		g.PreviewLesson() // a lesson: the cards left beside the score
	case "samling":
		g.PreviewCollection() // the medals
	}
	if mac && screenName == "" {
		// the game, answered wrong: every part of the screen is out
		g.PreviewGame()
		g.PreviewGameWrong()
	}
	// LAYOUT_STREAK=<n>: so many right in a row, last, so it stays
	n, streak := 0, os.Getenv("LAYOUT_STREAK")
	if _, err := fmt.Sscan(streak, &n); err == nil {
		g.PreviewStreak(n)
	}
	// LAYOUT_MEASURE=<file.pprof>: the game screen for 300 frames, with
	// what each frame allocates; the profile tells from where (go tool
	// pprof)
	measure := os.Getenv("LAYOUT_MEASURE")
	if measure != "" {
		g.PreviewGame()
		runtime.MemProfileRate = 1
		rl.SetTargetFPS(0) // the frame's own time, not the pace
	}
	var before runtime.MemStats
	var t0 time.Time
	for frame := 0; !rl.WindowShouldClose(); frame++ {
		if measure != "" && frame == 30 { // past the first, which load
			runtime.ReadMemStats(&before)
			t0 = time.Now()
			// where the frames' time goes
			c, err := os.Create(measure + ".cpu")
			if err == nil {
				err = pprof.StartCPUProfile(c)
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, "cpu profile:", err)
			}
		}
		if measure != "" && frame == 330 {
			pprof.StopCPUProfile()
			var after runtime.MemStats
			runtime.ReadMemStats(&after)
			fmt.Printf("per ramme: %d allokeringar, %d byte, %v\n",
				(after.Mallocs-before.Mallocs)/300,
				(after.TotalAlloc-before.TotalAlloc)/300,
				time.Since(t0)/300)
			f, err := os.Create(measure)
			if err == nil {
				err = pprof.Lookup("allocs").WriteTo(f, 0)
				err = errors.Join(err, f.Close())
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, "allocs profile:", err)
			}
			return
		}
		// frame 10: the stickers kept the same are stored by then
		if shot != "" && frame == 10 {
			img := rl.LoadImageFromScreen()
			rl.ExportImage(*img, shot)
			return
		}
		game.FitScreen()
		if g.Arrange() && !mac {
			upright = !upright
			if upright {
				rl.SetWindowSize(phoneW/2+panelW, phoneH/2)
			} else {
				rl.SetWindowSize(phoneH/2+panelW, phoneW/2)
			}
		}
		g.RenderPiano()       // the 3D piano, before the frame
		material.StorePuffs() // and the stickers kept the same
		// drawing into the piano's own surface leaves raylib's view in
		// points on a Retina screen; back to the window's pixels
		w, h := int32(rl.GetRenderWidth()), int32(rl.GetRenderHeight())
		rl.Viewport(0, 0, w, h)
		rl.MatrixMode(rl.Projection)
		rl.LoadIdentity()
		rl.Ortho(0, float64(w), float64(h), 0, 0, 1)
		rl.MatrixMode(rl.Modelview)
		g.Tick()
		g.Draw()
	}
}
