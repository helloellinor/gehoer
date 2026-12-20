package game

import (
	"encoding/json"
	"fmt"
	"gehoer/internal/kit"
	"gehoer/internal/look"
	"maps"
	"os"
	"sort"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Flytt, the layout tool (cmd/layouttool, started with
// scripts/layout-tool.sh): the game as the phone shows it, in a window on
// the Mac, where the parts of a screen can be dragged to where they ought
// to be, and the name made larger or smaller with the scroll wheel.
// Upright and lying down each keep their own moves. Every change is
// written to build/flytt-<ståande|liggjande>.json, to be made into the
// layout's own rules.
//
// A part becomes movable by passing its rectangle through nudged(name, r)
// where it is laid out; the tool then finds it by itself, on any screen.
//
// The tool's panel beside the phone lives in internal/dev, which sits
// above this package: it may call the game, the game never calls it. The
// game reaches the panel only through AfterDraw and Typing below, which
// the panel fills in.

// Arranging is true in the layout tool.
var Arranging bool

// ArrangeDir is where the tool writes what was moved.
var ArrangeDir = "build"

// AfterDraw, when set, is drawn over the whole window after the game,
// before the frame is shown (Draw, draw.go). The layout tool sets it to
// draw its panel (dev.DrawPanel); the app leaves it nil.
var AfterDraw func()

// Typing is true while a text field of the developer tools, the layout
// panel's note, has the keyboard. The keys then only type: they neither
// move nor turn things (Arrange), and each one thwocks (keyThwock).
// Only internal/dev sets it; in the app it stays false.
var Typing bool

var (
	// how far each part was dragged, by orientation and part:
	// "ståande/logo"
	nudges = map[string]rl.Vector2{}
	// the movable parts being drawn this frame
	seen = map[string]rl.Rectangle{}
	// those drawn last frame: what the mouse can take
	shown    = map[string]rl.Rectangle{}
	dragging string
	lastDrag rl.Vector2
)

func orientation() string {
	if !look.Touch {
		return "mac"
	}
	if look.Portrait() {
		return "ståande"
	}
	return "liggjande"
}

// nudged moves a part by what was dragged in the layout tool, and makes it
// known to the tool.
func nudged(name string, r rl.Rectangle) rl.Rectangle {
	return shift(r, moved(name, r))
}

// moved is how far a part has been dragged in the layout tool, and makes
// the part, at r before the move, known to the tool.
func moved(name string, r rl.Rectangle) rl.Vector2 {
	if !Arranging {
		return rl.Vector2{}
	}
	d := nudges[orientation()+"/"+name]
	seen[name] = shift(r, d)
	return d
}

func shift(r rl.Rectangle, d rl.Vector2) rl.Rectangle {
	return rl.NewRectangle(r.X+d.X, r.Y+d.Y, r.Width, r.Height)
}

// Nudges returns a copy of every move made so far, keyed as the moves
// are kept: orientation and part, "ståande/logo". The layout panel
// writes them into its answer. A copy, so the caller cannot change the
// moves by accident; SetNudge is the one way in.
func Nudges() map[string]rl.Vector2 { return maps.Clone(nudges) }

// SetNudge moves the part under key ("ståande/logo") by d from where the
// layout puts it, as if it had been dragged there. The layout panel uses
// it to show a proposal on the phone.
func SetNudge(key string, d rl.Vector2) { nudges[key] = d }

// translated (exercise_mac.go) draws a part moved by its d.

// logoAt is where the name stands on the home screen: its left edge and
// baseline. In the layout tool its ink is what is dragged.
func (g *core) logoAt(h headerLayout, nameTop float32) (x, base float32) {
	// in line with the cards
	x, base = g.homeArea().X, nameTop+g.GehorAbove(kit.GehorSize())
	if Arranging {
		d := nudges[orientation()+"/logo"]
		x, base = x+d.X, base+d.Y
		seen["logo"] = g.GehorParts(
			x, base, kit.GehorSize(), g.LogoFont, g.ClefFont).Ink
	}
	return
}

// Arrange reads the mouse and keys in the layout tool: drag a part, turn
// the wheel over the name, O to turn the phone, R to put this way back.
func (g *Game) Arrange() (turn bool) {
	p := look.MousePos()
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		dragging = ""
		// the smallest part under the pointer: a button before the
		// name it lies near
		best := float32(1e9)
		for name, r := range shown {
			area := r.Width * r.Height
			if rl.CheckCollisionPointRec(p, r) && area < best {
				dragging, best, lastDrag = name, area, p
			}
		}
	}
	if dragging != "" && rl.IsMouseButtonDown(rl.MouseButtonLeft) {
		key := orientation() + "/" + dragging
		d := nudges[key]
		nudges[key] = rl.NewVector2(
			d.X+p.X-lastDrag.X, d.Y+p.Y-lastDrag.Y)
		lastDrag = p
	}
	if dragging != "" && rl.IsMouseButtonReleased(rl.MouseButtonLeft) {
		dragging = ""
		g.SaveArrangement()
	}
	w := rl.GetMouseWheelMove()
	if w != 0 && rl.CheckCollisionPointRec(p, shown["logo"]) {
		// the wheel over the name turns its size dial
		if r := look.Dials["heim.logo."+orientation()]; r != nil {
			r.Value = max(r.Min, min(r.Max, r.Value*(1+0.03*w)))
		}
		g.SaveArrangement()
	}
	if !Typing && keyHit(rl.KeyR) {
		o := orientation()
		for k := range nudges {
			if len(k) > len(o) && k[:len(o)] == o {
				delete(nudges, k)
			}
		}
		g.SaveArrangement()
	}
	return !Typing && keyHit(rl.KeyO)
}

// drawArrange outlines the movable parts with their names and how far
// they have moved, and gives the keys along the bottom.
func (g *Game) drawArrange() {
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		r := seen[name]
		c := look.Blue
		if name == dragging {
			c = look.Wrong
		}
		rl.DrawRectangleLinesEx(r, 2, c)
		d := nudges[orientation()+"/"+name]
		label := name
		if d.X != 0 || d.Y != 0 {
			label += fmt.Sprintf("  %+.0f, %+.0f", d.X, d.Y)
		}
		g.Text(label, r.X, r.Y-16*look.TextScale(), 12, c)
	}
	// the mouse takes what was drawn this frame; next frame is seen afresh
	shown, seen = seen, map[string]rl.Rectangle{}
}

type arrangedPart struct {
	// how far it was dragged, in canvas units
	Moved [2]float32 `json:"flytt"`
	// where it is now: x, y, width, height
	At [4]float32 `json:"no"`
}

// SaveArrangement writes the moves of this way of holding the phone to
// ArrangeDir/flytt-<orientation>.json: the canvas, every dial, and each
// part shown last frame with its move and where it now stands. Arrange
// calls it after every drag; the layout panel calls it on «Godta».
func (g *Game) SaveArrangement() {
	out := struct {
		Canvas [2]float32              `json:"lerret"`
		Dials  map[string]float32      `json:"rattar"`
		Parts  map[string]arrangedPart `json:"delar"`
	}{
		[2]float32{look.ScreenWidth, look.ScreenHeight},
		look.DialValues(), map[string]arrangedPart{},
	}
	for name, r := range shown {
		d := nudges[orientation()+"/"+name]
		out.Parts[name] = arrangedPart{
			[2]float32{d.X, d.Y},
			[4]float32{r.X, r.Y, r.Width, r.Height},
		}
	}
	if c, ok := cutout(); ok {
		out.Parts["kamera"] = arrangedPart{At: [4]float32{
			c.X + look.Pad, c.Y + look.Pad,
			c.Width - 2*look.Pad, c.Height - 2*look.Pad,
		}}
	}
	file := ArrangeDir + "/flytt-" + orientation() + ".json"
	data, err := json.MarshalIndent(out, "", "  ")
	if err == nil {
		err = os.MkdirAll(ArrangeDir, 0o755)
	}
	if err == nil {
		err = os.WriteFile(file, data, 0o644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "flytt:", err)
	}
}
