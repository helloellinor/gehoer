package look

import rl "github.com/gen2brain/raylib-go/raylib"

// the paper, the ink and the panels are set by the theme, light or dark
// (theme.go); the Granum colours stay the same in both
var Background, Ink, OnInk, Muted, Faint rl.Color

// InkFill is what is filled with ink, and the name: warm grey in the dark.
var InkFill rl.Color

// SoftInk is the grey of what is drawn soft and holds no text: a line, a
// glow. Text has Muted, which must be read (TestMutedText).
var SoftInk rl.Color

// OnStar is text on yellow, and on SwitchOn: black in either theme.
var OnStar = rl.NewColor(3, 3, 3, 255)

// SwitchOn is the green of a setting that is on: Right, 5 per cent
// lighter, so black text on it can be read (TestSwitchOn).
var SwitchOn = rl.NewColor(95, 172, 63, 255)

var ButtonFill, HoverFill, OffFill, KeyFill, Unknown rl.Color

// BlueFill is what is filled with blue and written on in White: the
// review's card and the button for a newer version. BlueHover is the same
// under the pointer. They are Blue, darker, so the text can be read
// (TestBlueFill).
var BlueFill, BlueHover rl.Color

// EdgedInk is the colour a word with an edge round its letters is written
// in where c is meant, and the edge: black round gold and green, the paper
// of the light theme round red and blue, so the word can be read on any
// ground (TestEdgedInk). Any other colour stays as it is, with the paper
// round it.
func EdgedInk(c rl.Color) (ink, edge rl.Color) {
	pale := rl.NewColor(250, 248, 243, 255)
	switch c {
	case Star:
		return Star, OnStar
	case Right:
		return rl.NewColor(102, 185, 68, 255), OnStar
	case Wrong:
		return rl.NewColor(161, 35, 41, 255), pale
	case Blue:
		return Blue, pale
	}
	return c, Background
}

// StarOnInk is gold on an ink-filled thing.
var StarOnInk rl.Color

// StaffInk is the ink of the notes, for the engraver.
var StaffInk rl.Color

// Wood is the piano's case.
var Wood rl.Color

var (
	Right = rl.NewColor(0x5A, 0xA4, 0x3C, 255)
	Wrong = rl.NewColor(0xD9, 0x30, 0x38, 255)
	Star  = rl.NewColor(0xF6, 0xB2, 0x21, 255)
	// StarDeep is the star's gold, darker: a key for a tone below the
	// keys; StarLight is lighter, for a tone above them
	StarDeep  = rl.NewColor(0xA8, 0x6A, 0x08, 255)
	StarLight = rl.NewColor(0xFF, 0xE9, 0xA8, 255)
	Blue      = rl.NewColor(0x28, 0x4D, 0xB2, 255)

	NoteRight = rl.Color{R: 0x5A, G: 0xA4, B: 0x3C, A: 255}
	NoteWrong = rl.Color{R: 0xD9, G: 0x30, B: 0x38, A: 255}
	// NoteStar is the neutral guidance gold: notes shown before the
	// answer are drawn in it, never the right/wrong colours.
	NoteStar = rl.Color{R: Star.R, G: Star.G, B: Star.B, A: 255}
)

// Mix is the colour a share t of the way from a to b.
func Mix(a, b rl.Color, t float32) rl.Color {
	f := func(x, y uint8) uint8 {
		return uint8(float32(x) + (float32(y)-float32(x))*t)
	}
	return rl.NewColor(f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), f(a.A, b.A))
}

// Shade makes a colour darker (f < 1) or lighter (f > 1).
func Shade(c rl.Color, f float32) rl.Color {
	ch := func(v uint8) uint8 { return uint8(min(255, float32(v)*f)) }
	return rl.NewColor(ch(c.R), ch(c.G), ch(c.B), c.A)
}
