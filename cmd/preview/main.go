// preview draws the game's screens in a hidden window and saves each as
// a PNG file: the shots in shots.go, in one of three layouts. Run it from
// the project folder:
//
//	go run -tags touch ./cmd/preview <folder> lying     a phone
//	go run -tags touch ./cmd/preview <folder> upright   a phone
//	go run ./cmd/preview <folder> mac                   the Mac app
//
// Upright, home is drawn on a few low screens too (lowScreens) and the
// praise on three (praiseScreens), and lying, the pages of columns on a
// tablet's (tablet).
//
// With no layout named it is lying. The phone's layouts need -tags touch,
// for the game is built for fingers or for a mouse, and the Mac's must be
// without it. The display must be awake. The player's own progress is
// never read or written.
//
// Two runs of the same code on the same machine give the same pictures,
// byte for byte; scripts/preview-diff.sh compares two versions of the
// code by them. What would differ is held still here: the clock, the
// date, the pointer, the draw of the questions, and the pictures worked
// out on threads.
//
// For looking closer, set in the environment:
//
//	PREVIEW_DARK=1    the dark theme
//	PREVIEW_LANG=<name>  every shot in one language, by the name the
//	                  progress keeps it under: français, english
//	PREVIEW_ROUNDS=1  only the board that ends Spel, after three
//	                  made-up runs (rounds.go)
//	PREVIEW_WAITS=1   also list the pictures the build did not bake
//	PREVIEW_FRAMES=1  take no pictures: print what a frame costs
//	                  (measure.go)
//	PREVIEW_PROFILE=<file>  with PREVIEW_FRAMES: write profiles too, that
//	                  tell where in the code it is spent
//
// The go:debug lines under this comment are directives to the go command,
// for this program only: math/rand starts from the same seed on every
// run, and can be given a new one (seed), so the same questions are drawn.
// The game does not have them.
//
//go:debug randautoseed=0
//go:debug randseednop=0
package main

import (
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"time"

	"gehoer/internal/bake"
	"gehoer/internal/drill"
	"gehoer/internal/game"

	"gehoer/internal/localization"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "preview:", err)
		os.Exit(1)
	}
}

// run takes every shot. It is apart from main because os.Exit there would
// skip what is deferred here.
func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: preview <folder> [lying|upright|mac]")
	}
	out, name := args[0], "lying"
	if len(args) > 1 {
		name = args[1]
	}
	l, ok := layouts[name]
	switch {
	case !ok:
		return fmt.Errorf("no layout called %q", name)
	case (name == "mac") == look.Touch:
		return fmt.Errorf("%s: the Mac's layout is built without "+
			"-tags touch, the phone's with it", name)
	case look.DisplayAsleep():
		return look.ErrDisplayAsleep
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	// progress and cards go to a folder of their own, never the player's
	home, err := os.MkdirTemp("", "forsyn")
	if err != nil {
		return err
	}
	defer os.RemoveAll(home)
	os.Setenv("HOME", home)
	os.Unsetenv("XDG_CONFIG_HOME") // Linux would look there first

	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(l.width, l.height, "forsyn")
	points := int32(1) // to a point asked for, how many are given
	if look.Touch && rl.GetRenderWidth() == rl.GetScreenWidth() {
		// The phone's window is measured in pixels, two to a point as
		// on a Retina screen. Here is one to a point, so the window
		// is made twice as large: opened anew, since one that is
		// changed has its new size only some frames later.
		points = 2
		rl.CloseWindow()
		rl.InitWindow(l.width*points, l.height*points, "forsyn")
	}
	defer rl.CloseWindow()
	c := holdStill()
	var p game.Platform // the Mac needs nothing told
	if look.Touch {
		p = l.phone()
	}
	if os.Getenv("PREVIEW_DARK") != "" {
		p.DarkMode = func() bool { return true }
	}
	p.AfterDraw = c.afterDraw
	// a shot in no language of its own is in the one the game is written in
	p.Languages = func() []string { return []string{"nn"} }
	g := game.New(p)
	rl.SetMasterVolume(0) // pictures only: no sound out of the speakers

	if os.Getenv("PREVIEW_FRAMES") != "" {
		return c.measure(g, name, os.Getenv("PREVIEW_PROFILE"))
	}
	if name := os.Getenv("PREVIEW_LANG"); name != "" {
		only = localization.LanguageNamed(name)
		show(g, only)
		localization.OnMissedFrench(func(s string) {
			fmt.Fprintln(os.Stderr, "no French:", s)
		})
	}
	take := func(shots []shot) error {
		for _, s := range shots {
			seed(s.name)
			c.wholeTurn()
			s.set(g)
			file := filepath.Join(out, l.prefix+s.name+".png")
			if err := c.shoot(g, file); err != nil {
				return err
			}
		}
		return nil
	}
	// the same window and game, made another size
	resize := func(to layout) {
		l = to
		rl.SetWindowSize(int(l.width*points), int(l.height*points))
	}
	if os.Getenv("PREVIEW_ROUNDS") != "" {
		held := map[string][]layout{
			"lying": {tablet}, "upright": praiseScreens}[name]
		if err := take(roundShots); err != nil {
			return err
		}
		for _, screen := range held {
			resize(screen)
			c.drawFrame(g) // the window has its new size after one
			if err := take(roundShots); err != nil {
				return err
			}
		}
		return nil
	}
	if err := take(shots); err != nil {
		return err
	}
	switch name {
	case "upright":
		for _, low := range lowScreens {
			resize(low)
			if err := take(lowShots); err != nil {
				return err
			}
		}
		for _, held := range praiseScreens {
			resize(held)
			c.drawFrame(g) // the window has its new size after one
			if err := take(praiseShots); err != nil {
				return err
			}
		}
	case "lying":
		resize(tablet)
		if err := take(tabletShots); err != nil {
			return err
		}
	}
	// the pictures worked out on the way, which the build did not bake:
	// each is a wait the first time it is shown
	if os.Getenv("PREVIEW_WAITS") != "" {
		for _, picture := range bake.WorkedOut() {
			println("computed:", picture)
		}
	}
	return nil
}

// layout is a screen the game is drawn for.
type layout struct {
	prefix        string // before the name of each picture
	width, height int32  // the window, in points
	// a phone's camera hole, in pixels: left, top, right, bottom
	cutout [4]float32
	// the radius of the screen's corners, in pixels
	corner float32
}

var layouts = map[string]layout{
	"mac": {prefix: "mac-", width: 1200, height: 800},
	// the top of the phone to the left
	"lying": {"liggjande-", 2392 / 2, 1080 / 2,
		[4]float32{47, 519, 90, 562}, 100},
	// the hole at the top, left of the middle
	"upright": {"ståande-", 1080 / 2, 2392 / 2,
		[4]float32{519, 47, 562, 90}, 100},
}

// lowScreens are the browser on a small phone, 375 points wide with
// square corners and no hole, where home has the least room: the whole
// screen; with the red line that the browser is full, 29 high, over its
// foot; and with the browser's own bars.
var lowScreens = []layout{
	{prefix: "låg-667-", width: 375, height: 667},
	{prefix: "låg-638-", width: 375, height: 638},
	{prefix: "låg-559-", width: 375, height: 559},
}

// praiseScreens are where the praise is drawn upright: the smallest there
// is, a tall phone, and a tablet.
var praiseScreens = []layout{
	lowScreens[2], layouts["upright"],
	{prefix: "brett-ståande-", width: 384, height: 512},
}

// tablet is a tablet lying down, three to two, with square corners and no
// hole. The canvas is as high as a lying phone's and much narrower, while
// the text is as large: a page of columns has the least room here.
var tablet = layout{prefix: "brett-", width: 600, height: 400}

// phone is what the game is told of the phone it is drawn for. It reads
// l each time it is asked, so the phone may become another on the way.
func (l *layout) phone() game.Platform {
	var p game.Platform
	// the window is drawn at twice its size on a Retina screen, and
	// measured in pixels here
	p.WindowSize = func() (float32, float32) {
		return float32(rl.GetRenderWidth()),
			float32(rl.GetRenderHeight())
	}
	p.DrawScale = func() float32 { return 1 }
	p.ScreenCorner = func() float32 { return l.corner }
	p.Cutout = func() [4]float32 { return l.cutout }
	return p
}

// camera takes the pictures, and keeps the time they are taken at.
type camera struct {
	now  float64 // seconds, as the game's clock shows them
	open bool    // whether the next frame drawn is to be taken
	// taken is the last picture taken
	taken *rl.Image
}

// afterDraw takes the picture when the frame is drawn, before it is
// shown (game.Platform's AfterDraw): showing it swaps the window's
// buffers, and what is read after that is an older frame, whichever the
// system hands back.
func (c *camera) afterDraw() {
	if c.open {
		c.taken, c.open = rl.LoadImageFromScreen(), false
	}
}

// frame is how long each frame lasts on the camera's clock, in seconds.
const frame = 1.0 / 60

// holdStill takes over all that would make two runs differ, and gives the
// camera whose clock the game then follows. (The seed of the questions is
// set at the top of this file.)
func holdStill() *camera {
	c := &camera{now: 10}
	look.Seconds = func() float64 { return c.now }
	look.FrameSeconds = func() float32 { return frame }
	// a date, for the days of the statistics
	day := time.Date(2026, 12, 17, 12, 0, 0, 0, time.Local)
	drill.Now = func() time.Time { return day }
	// the pointer outside the window, so it lights no button
	look.Pointer = func() rl.Vector2 { return rl.NewVector2(-1, -1) }
	// a picture not baked is worked out before it is drawn, so no
	// screen is taken with a button's shade still missing
	bake.WaitForPictures = true
	return c
}

// seed starts the random numbers anew for the shot called name. With one row
// of numbers for them all, a shot more changed the questions of every shot
// after it.
func seed(name string) {
	h := fnv.New32a()
	h.Write([]byte(name))
	//nolint:staticcheck // the game draws from math/rand's own source
	rand.Seed(int64(h.Sum32()))
}

// wholeTurn moves the clock on to where all that glows by it begins a turn
// (sines of 4 and 14 times the seconds), so that a shot glows the same
// however many came before it.
func (c *camera) wholeTurn() {
	const turn = math.Pi / 2
	c.now = math.Ceil(c.now/turn) * turn
}

// drawFrame draws the game once, and moves the clock on.
func (c *camera) drawFrame(g *game.Game) {
	game.FitScreen()
	game.RenderPiano(g)
	g.Tick()
	g.Draw()
	c.now += frame
}

// shoot draws the game for three frames and saves the third.
func (c *camera) shoot(g *game.Game, file string) error {
	for i := range 3 {
		c.open = i == 2
		c.drawFrame(g)
	}
	defer rl.UnloadImage(c.taken)
	if !rl.ExportImage(*c.taken, file) {
		return fmt.Errorf("could not save %s", file)
	}
	return nil
}
