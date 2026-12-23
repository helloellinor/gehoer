// layouttool is the layout tool: Gehør as the phone shows it, in a window
// on the Mac, with a panel beside it for working together with Claude.
// Drag the parts of a screen to where they ought to be; turn the wheel
// over the name to make it larger or smaller; O turns the phone; R puts
// this way of holding it back as it was. The panel shows Claude's
// proposals (build/forslag.json), the dials, and a note; «Godta» writes
// the answer to build/svar.json. See internal/game/layouttool.go and
// internal/dev/panel.go.
// Start it with scripts/layout-tool.sh from the project folder.
//
// The environment says how it starts:
//
//	LAYOUT_DARK=1              the dark theme
//	LAYOUT_LANGUAGE=english    the game in that language (or bokmål)
//	LAYOUT_SCREEN=spel         that screen: spel, leksjon or samling
//	LAYOUT_STREAK=<n>          so many right in a row
//	LAYOUT_PICTURE=<file.png>  draw a few frames unseen, save, end
//	LAYOUT_MEASURE=<file>      measure 300 frames unseen, end (measure.go)
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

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
	if err := saveLanguage(os.Getenv("LAYOUT_LANGUAGE")); err != nil {
		fmt.Fprintln(os.Stderr, "LAYOUT_LANGUAGE:", err)
		os.Exit(1)
	}
	picture := os.Getenv("LAYOUT_PICTURE")
	m := meter{file: os.Getenv("LAYOUT_MEASURE")}
	// mac: the Mac app's game screen (built without -tags touch:
	// scripts/layout-tool.sh mac)
	t := tool{
		mac:     len(os.Args) > 1 && os.Args[1] == "mac",
		upright: true,
	}
	t.openWindow(picture != "" || m.file != "")
	defer rl.CloseWindow()
	game.Arranging = true
	t.game = game.New(t.platform())
	if picture != "" {
		// a picture for a build (bake-assets.sh): no sound out of the
		// speakers; the window for arranging keeps its sound
		rl.SetMasterVolume(0)
	}
	t.openScreen(os.Getenv("LAYOUT_SCREEN"), os.Getenv("LAYOUT_STREAK"))
	if m.file != "" {
		t.game.PreviewGame()
		runtime.MemProfileRate = 1
		rl.SetTargetFPS(0) // the frame's own time, not the pace
	}
	for frame := 0; !rl.WindowShouldClose(); frame++ {
		if m.frame(frame) {
			return
		}
		// frame 10: the stickers kept the same are stored by then
		if picture != "" && frame == 10 {
			img := rl.LoadImageFromScreen()
			rl.ExportImage(*img, picture)
			return
		}
		t.frame()
	}
}

// saveLanguage writes a progress file that has chosen language, for the
// game to read as it starts; "" leaves the game to choose.
func saveLanguage(language string) error {
	if language == "" {
		return nil
	}
	dir, _ := os.UserConfigDir()
	dir = filepath.Join(dir, "gehoer")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "framgang.json"),
		[]byte(`{"lang":"`+language+`"}`), 0o644)
}

// tool is the window: the phone, or the Mac app's screen, and the panel to
// the right of it.
type tool struct {
	mac     bool // the Mac app's screen in place of a phone
	upright bool // how the phone is held
	game    *game.Game
}

// openWindow opens the window; hidden shows nothing on the screen.
func (t *tool) openWindow(hidden bool) {
	flags := uint32(rl.FlagWindowHighdpi | rl.FlagMsaa4xHint)
	if hidden {
		flags |= rl.FlagWindowHidden
	}
	rl.SetConfigFlags(flags)
	if t.mac {
		rl.InitWindow(macW+panelW, macH, "Gehør – flytt (Mac)")
	} else {
		rl.InitWindow(phoneW/2+panelW, phoneH/2, "Gehør – flytt")
	}
	rl.SetTargetFPS(60)
}

// platform is the phone, or the Mac, as the game sees it.
func (t *tool) platform() game.Platform {
	var p game.Platform
	p.WindowSize = phoneSize
	// the window is measured in pixels here
	p.DrawScale = func() float32 { return 1 }
	p.PointScale = pointScale
	p.ScreenCorner = t.corner
	p.Cutout = t.cutout
	// the panel beside the phone; the game is there before the first
	// frame
	p.AfterDraw = func() {
		w, _ := phoneSize()
		dev.DrawPanel(t.game, w)
	}
	if os.Getenv("LAYOUT_DARK") != "" {
		p.DarkMode = func() bool { return true }
	}
	return p
}

// pointScale is how many of the window's pixels a point is: 2 on a Retina
// screen.
func pointScale() float32 {
	px, pt := rl.GetRenderWidth(), rl.GetScreenWidth()
	return float32(px) / float32(pt)
}

// phoneSize is the phone's screen in pixels: the window less the panel, on
// the left.
func phoneSize() (w, h float32) {
	return float32(rl.GetRenderWidth()) - panelW*pointScale(),
		float32(rl.GetRenderHeight())
}

// phoneScale is how large one of the phone's own pixels is in the window.
func phoneScale() float32 {
	w, h := phoneSize()
	return min(w, h) / phoneW
}

// corner is the radius of the phone's corners: 100 of its pixels.
func (t *tool) corner() float32 {
	if t.mac {
		return 0
	}
	return 100 * phoneScale()
}

// cutout is where the camera hole is.
func (t *tool) cutout() [4]float32 {
	if t.mac {
		return [4]float32{}
	}
	k := phoneScale()
	if !t.upright {
		// lying with its top to the left: the hole on the left edge, in
		// the middle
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

// openScreen opens the screen called name, with streak right in a row, a
// number, or "" for none.
func (t *tool) openScreen(name, streak string) {
	g := t.game
	g.PreviewRecord()
	switch name {
	case "spel":
		g.PreviewGame() // the game screen, in a run with a combo
	case "leksjon":
		g.PreviewLesson() // a lesson: the cards left beside the score
	case "samling":
		g.PreviewCollection() // the medals
	case "":
		if t.mac {
			// the game, answered wrong: every part of the screen is
			// out
			g.PreviewGame()
			g.PreviewGameWrong()
		}
	}
	// last, so it stays
	var n int
	if _, err := fmt.Sscan(streak, &n); err == nil {
		g.PreviewStreak(n)
	}
}

// frame draws one frame, and turns the phone when it is asked to.
func (t *tool) frame() {
	game.FitScreen()
	if t.game.Arrange() && !t.mac {
		t.turn()
	}
	t.game.RenderPiano()  // the 3D piano, before the frame
	material.StorePuffs() // and the stickers kept the same
	// drawing into the piano's own surface leaves raylib's view in
	// points on a Retina screen; back to the window's pixels
	w, h := int32(rl.GetRenderWidth()), int32(rl.GetRenderHeight())
	rl.Viewport(0, 0, w, h)
	rl.MatrixMode(rl.Projection)
	rl.LoadIdentity()
	rl.Ortho(0, float64(w), float64(h), 0, 0, 1)
	rl.MatrixMode(rl.Modelview)
	t.game.Tick()
	t.game.Draw()
}

// turn holds the phone the other way.
func (t *tool) turn() {
	t.upright = !t.upright
	if t.upright {
		rl.SetWindowSize(phoneW/2+panelW, phoneH/2)
	} else {
		rl.SetWindowSize(phoneH/2+panelW, phoneW/2)
	}
}
