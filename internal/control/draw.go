package control

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// How a button looks. A page says what the button is now, its Mood, and
// the colours, the hover and the press are chosen here, once for all
// pages. The cushion itself is material's.

// The heights of buttons, the same on every page: ControlH in a dock
// (Spel om att, Neste), OptionH for an answer in a panel.
const (
	ControlH = 100
	OptionH  = ControlH / look.Fourth // a fourth under: 74.9
)

// Back is the label of the way back. The text font has no such sign, so
// it is drawn (drawBack).
const Back = "‹"

// PanelRound is a panel's corner, a fifth over the pad: 35.96.
const PanelRound = look.Pad * look.Fifth

// Writer writes a button's text in the game's fonts and language.
type Writer interface {
	// Label writes s centred on cx, its top at y, in the button font.
	Label(s string, cx, y, size float32, c rl.Color)
	// LabelWidth is how wide Label writes s.
	LabelWidth(s string, size float32) float32
	// Tr is s in the player's language, as Label writes it.
	Tr(s string) string
	// Hint writes the key that presses a button, in its corner.
	Hint(s string, x, y, size float32, c rl.Color)
}

// Mood is what a button is just now. It picks the colours (Pressable).
type Mood int

const (
	Neutral    Mood = iota // a button like any other
	Primary                // the one that leads on (Neste)
	Indicative             // pointed out: the star's yellow
	Right                  // the right answer, shown
	Wrong                  // a wrong answer, shown
	Disabled               // cannot be pressed now
)

// Pressable draws b in its mood, always as a cushion. It only draws:
// Pressed(b) tells whether it was pressed.
func Pressable(w Writer, b Button, m Mood) {
	b.OnPanel = true // a pressable is a cushion, never flat on paper
	if b.Corners == (look.Corners{}) {
		// follow the screen's rounded corners at the edges, small away
		b.Corners = look.ScreenCorners(b.Rect)
	}
	fill, ink, active := look.ButtonFill, look.Ink, true
	switch m {
	case Primary:
		fill, ink = look.MainFill, look.OnMain
	case Indicative:
		fill, ink = look.Star, look.OnStar
	case Right:
		fill, ink = look.Right, look.OnRight
	case Wrong:
		fill, ink = look.Wrong, look.OnWrong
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
	c := b.Corners
	if c == (look.Corners{}) {
		c = material.RoundCorners(b.Rect, 0.25)
	}
	over := active && Hovered(b)
	onLogo, logo := look.OnLogo(fill)
	switch {
	case logo:
		// the logo's colour stays as it is, whatever the page asks for
		// on it, and under the pointer it gets a rim
		ink = onLogo
		if over {
			DrawRim(b.Rect, c)
		}
	case over && (fill == look.ButtonFill || fill == look.KeyFill):
		fill = look.HoverFill
	case over:
		// a coloured one lighter, in its own colour (Sak 164)
		fill = look.Mix(fill, rl.White, 0.2)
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
	if b.Label == Back {
		drawBack(w, b, ink)
		return
	}
	DrawLabel(w, b, ink)
	drawKey(w, b, ink, logo)
}

// DrawLabel draws b's label alone, in the middle of b.
func DrawLabel(w Writer, b Button, ink rl.Color) {
	r, size := b.Rect, labelSize(w, b)
	lines := labelLines(w, b, size)
	line := size * look.TextScale()
	// two lines on a small disc stand closer
	pitch := min(line, max(r.Height/2, closest*line))
	top := r.Y + (r.Height-line-pitch*float32(len(lines)-1))/2
	for i, s := range lines {
		w.Label(s, r.X+r.Width/2, top+pitch*float32(i), size, ink)
	}
}

// labelMargin is the room kept free beside a label, both sides together.
const labelMargin = 20

// closest is the least from one line of a label to the next, of the height
// of a line.
const closest = 0.75

// round tells whether b is a disc.
func (b Button) round() bool { return b.Corners[0] >= b.Rect.Height/2 }

// labelLines are the lines b's label is written on: one, or two when it is
// too wide even at its smallest, as «septième mineure» is on a low phone.
func labelLines(w Writer, b Button, size float32) []string {
	name := w.Tr(b.Label)
	first, rest, two := strings.Cut(name, " ")
	if at := strings.IndexFunc(name, unicode.IsSpace); b.round() && at > 0 {
		// a key's name, «Mib m», has a thin space that holds it
		// together; a disc is too small for that
		_, wide := utf8.DecodeRuneInString(name[at:])
		first, rest, two = name[:at], name[at+wide:], true
	}
	// as close as two lines can stand, one's tails over the other's
	// capitals; on a disc less is enough, as nothing is beside them
	least := (1 + closest) * size * look.TextScale()
	high := least <= b.Rect.Height || b.round() &&
		size*look.TextScale() <= b.Rect.Height
	if !two || !high ||
		w.LabelWidth(b.Label, size) <= b.Rect.Width-labelMargin {
		return []string{b.Label}
	}
	return []string{first, rest}
}

// DrawRim draws the rim round a thing in one of the logo's colours while
// it is pointed at. It is drawn before the thing, which covers its middle.
func DrawRim(r rl.Rectangle, c look.Corners) {
	const rim = 2
	r = rl.NewRectangle(r.X-rim, r.Y-rim, r.Width+2*rim, r.Height+2*rim)
	for i := range c {
		c[i] += rim
	}
	look.DrawShape(r, c, look.Ink)
}

// labelSize is the size of b's label: b's own or the usual one, and
// smaller if the label is too wide for the button.
func labelSize(w Writer, b Button) float32 {
	const usual, onLow, smallest = 24, 18, 12

	size := float32(usual)
	if b.Rect.Height < 40 {
		size = onLow
	}
	if b.Size > 0 {
		size = b.Size
	}
	for size > smallest &&
		w.LabelWidth(b.Label, size) > b.Rect.Width-labelMargin {
		size--
	}
	return size
}

// drawKey draws the key that presses b in its upper left corner, where
// there is a keyboard: muted, or on a coloured button the label's own
// ink, a little fainter; on one of the logo's colours (logo) as clear as
// the label, for it can have no more contrast than that.
func drawKey(w Writer, b Button, ink rl.Color, logo bool) {
	if b.Key == "" || look.Touch {
		return
	}
	keyInk := look.Muted
	if ink == rl.White || ink == look.White || ink == look.OnInk ||
		ink == look.OnStar {
		keyInk = ink
		keyInk.A = 190
	}
	if logo {
		keyInk = ink
	}
	r := b.Rect
	switch b.Key {
	case "return":
		drawReturnKey(r.X+11, r.Y+8, 13, keyInk)
	case "mellomrom":
		drawSpaceKey(r.X+11, r.Y+8, 13, keyInk)
	default:
		w.Hint(b.Key, r.X+10, r.Y+7, 14, keyInk)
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
