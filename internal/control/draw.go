package control

import (
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A small layer over material's cushions. A page states its intent
// (neutral, right, wrong, ...) and the styling — cushion or flat,
// colour, hover, press — is chosen here, once, not re-derived from
// colour constants at every call site.

// Standard control sizes, so every page's buttons are one size.
// ControlH is a dock control (Spel om att, Neste); OptionH is an
// answer or option in a panel. They match the exercise screen.
const (
	ControlH = 100
	OptionH  = ControlH / look.Fourth // a fourth under: 74.9
)

// PanelRound is a panel's corner, a fifth over the pad: 35.96.
const PanelRound = look.Pad * look.Fifth

// Writer writes a button's text in the game's fonts and language.
type Writer interface {
	// Label writes s centred on cx, its top at y, in the button font.
	Label(s string, cx, y, size float32, c rl.Color)
	// LabelWidth is how wide Label writes s.
	LabelWidth(s string, size float32) float32
	// Hint writes the key that presses a button, in its corner.
	Hint(s string, x, y, size float32, c rl.Color)
}

// Mood is the stance a pressable takes right now; it picks the styling.
// Like a verb's grammatical mood, it is a small, closed set of stances.
type Mood int

const (
	Neutral    Mood = iota // the normal, resting control
	Primary                // the confirming control (e.g. Neste)
	Indicative             // pointed out, stating a fact: the star yellow
	Right                  // the correct answer, revealed
	Wrong                  // a wrong answer, revealed
	Disabled               // not pressable now
)

// Pressable draws a control in its mood: always a cushion, with the
// right colour, hover and press. Pair it with Pressed(b) for the tap.
func Pressable(w Writer, b Button, m Mood) {
	b.OnPanel = true // a pressable is a cushion, never flat on paper
	if b.Corners == (look.Corners{}) {
		// follow the screen's rounded corners at the edges, small away
		b.Corners = look.ScreenCorners(b.Rect)
	}
	fill, ink, active := look.ButtonFill, look.Ink, true
	switch m {
	case Primary:
		fill, ink = look.InkFill, look.OnInk
	case Indicative:
		fill, ink = look.Star, look.OnStar
	case Right:
		fill, ink = look.Right, look.White
	case Wrong:
		fill, ink = look.Wrong, look.White
	case Disabled:
		fill, ink, active = look.OffFill, look.Faint, false
	}
	Draw(w, b, fill, ink, active)
}

// Panel draws a rounded surface that hosts controls, and returns its
// inner area, inset by the standard gap.
func Panel(r rl.Rectangle) rl.Rectangle {
	const p = PanelRound
	look.DrawShape(r, look.Corners{p, p, p, p}, look.ButtonFill)
	return inset(r)
}

// Dock draws the bottom bar that holds a page's controls, h tall, with
// its top corners rounded and its foot to the screen edge. It returns
// the inner area.
func Dock(h float32) rl.Rectangle {
	r := rl.NewRectangle(0, look.ScreenHeight-h, look.ScreenWidth, h)
	// top rounded into the page, foot hugging the screen's corners
	o, p := look.Corner(), float32(PanelRound)
	look.DrawShape(r, look.Corners{p, p, o, o}, material.HeadColour())
	return inset(r)
}

func inset(r rl.Rectangle) rl.Rectangle {
	return rl.NewRectangle(r.X+look.Pad, r.Y+look.Pad,
		r.Width-2*look.Pad, r.Height-2*look.Pad)
}

// Draw draws a button in fill, its label in ink; active, it lights
// under the pointer and goes down when pressed.
func Draw(w Writer, b Button, fill, ink rl.Color, active bool) {
	if b.OnPanel && fill == look.ButtonFill {
		fill = look.KeyFill
	}
	over := active && Hovered(b)
	if over && (fill == look.ButtonFill || fill == look.KeyFill) {
		fill = look.HoverFill
	} else if over {
		// a coloured one lighter, in its own colour (Sak 164)
		fill = look.Mix(fill, rl.White, 0.2)
	}
	c := b.Corners
	if c == (look.Corners{}) {
		c = material.RoundCorners(b.Rect, 0.25)
	}
	flat := fill == look.ButtonFill && !b.OnPanel && look.Touch
	if fill == look.OffFill || flat {
		// off, or lying flat on the paper
		look.DrawShape(b.Rect, c, fill)
	} else {
		press := active && Held(b)
		material.DrawPuffy(b.Rect, c, fill, press)
		if press {
			b.Rect.Y += material.Sink
		}
	}
	r := b.Rect
	if b.Label == "‹" {
		drawBack(w, b, ink)
		return
	}
	size := float32(24)
	if r.Height < 40 {
		size = 18
	}
	if b.Size > 0 {
		size = b.Size
	}
	// smaller until it fits the button
	for size > 12 && w.LabelWidth(b.Label, size) > r.Width-20 {
		size--
	}
	top := r.Y + (r.Height-size*look.TextScale())/2
	w.Label(b.Label, r.X+r.Width/2, top, size, ink)
	if b.Key != "" && !look.Touch {
		keyInk := look.Muted
		if ink == rl.White || ink == look.White || ink == look.OnInk ||
			ink == look.OnStar {
			keyInk = ink
			keyInk.A = 190
		}
		switch b.Key {
		case "return":
			drawReturnKey(r.X+11, r.Y+8, 13, keyInk)
		case "mellomrom":
			drawSpaceKey(r.X+11, r.Y+8, 13, keyInk)
		default:
			w.Hint(b.Key, r.X+10, r.Y+7, 14, keyInk)
		}
	}
}

// drawBack draws the back button's chevron, as the text font has none.
func drawBack(w Writer, b Button, ink rl.Color) {
	r := b.Rect
	cx, cy := r.X+r.Width/2, r.Y+r.Height/2
	if b.Key != "" && !look.Touch {
		// its key in the corner, as on the other buttons; the chevron
		// a little to the right of it
		w.Hint(b.Key, r.X+10, r.Y+7, 14, look.Muted)
		cx += 14
	}
	// as tall as a label's capitals, its stroke as a letter's
	const half, wide, stroke = 8, 8, 3
	tip := rl.NewVector2(cx-wide/2, cy)
	up := rl.NewVector2(cx+wide/2, cy-half)
	down := rl.NewVector2(cx+wide/2, cy+half)
	rl.DrawLineEx(up, tip, stroke, ink)
	rl.DrawLineEx(tip, down, stroke, ink)
	rl.DrawCircleV(tip, stroke/2, ink)
}

// drawSpaceKey draws the sign for the space bar, ␣: a line with its
// two ends turned up, as wide as the Return sign and its height.
// The word «mellomrom» was far wider than the other keys' signs.
func drawSpaceKey(x, y, size float32, color rl.Color) {
	const thick = 1.5
	v := rl.NewVector2
	right, foot, top := x+size, y+size*0.75, y+size*0.35
	rl.DrawLineEx(v(x, top), v(x, foot), thick, color)
	rl.DrawLineEx(v(x, foot), v(right, foot), thick, color)
	rl.DrawLineEx(v(right, foot), v(right, top), thick, color)
}

// drawReturnKey draws the Return symbol of a Mac keyboard: an arrow that
// goes down and then points left.
func drawReturnKey(x, y, size float32, color rl.Color) {
	const thick = 1.5
	v := rl.NewVector2
	right, mid := x+size, y+size*0.6
	rl.DrawLineEx(v(right, y), v(right, mid), thick, color)
	rl.DrawLineEx(v(right, mid), v(x, mid), thick, color)
	rl.DrawLineEx(v(x, mid), v(x+size*0.3, mid-size*0.28), thick, color)
	rl.DrawLineEx(v(x, mid), v(x+size*0.3, mid+size*0.28), thick, color)
}
