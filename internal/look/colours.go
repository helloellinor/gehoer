package look

import rl "github.com/gen2brain/raylib-go/raylib"

// the paper, the ink and the panels are set by the theme, light or dark
// (theme.go); the Granum colours stay the same in both
var Background, Ink, OnInk, Muted, Faint rl.Color

// InkFill is what is filled with ink, and the name: warm grey in the dark.
var InkFill rl.Color

// MainFill is the button that leads on (Neste), and OnMain the text on
// it: ink on paper; in the dark a grey paler than InkFill, so the text can
// be read (TestMainButton).
var MainFill, OnMain rl.Color

// SoftInk is the grey of what is drawn soft and holds no text: a line, a
// glow. Text has Muted, which must be read (TestMutedText).
var SoftInk rl.Color

// The text on the Granum logo's colours, the same in either theme: the
// logo's black or pure white, whichever is read best (TestOnLogo).
var (
	OnRight = rl.NewColor(3, 3, 3, 255)
	OnWrong = rl.White
	OnStar  = rl.NewColor(3, 3, 3, 255)
	OnBlue  = rl.White
)

// OnLogo is the colour of the text on fill, if fill is one of the logo's
// four colours.
func OnLogo(fill rl.Color) (ink rl.Color, ok bool) {
	switch fill {
	case Right:
		return OnRight, true
	case Wrong:
		return OnWrong, true
	case Star:
		return OnStar, true
	case Blue:
		return OnBlue, true
	}
	return rl.Color{}, false
}

// EdgeOf is the outline round the letters of a word written in c: for the
// logo's colours the ink, black on paper and pale in the dark, so the word
// can keep its colour on either ground; for others the paper.
func EdgeOf(c rl.Color) rl.Color {
	if _, ok := OnLogo(c); ok {
		return Ink
	}
	return Background
}

var ButtonFill, HoverFill, OffFill, KeyFill, Unknown rl.Color

// GameFill is the game's card on the home screen: ink on paper, and in
// the dark a grey paler than InkFill, so its small text can be read
// (TestGameCard).
var GameFill rl.Color

// StarOnInk is gold on the game's card: the rank and the record. On the
// pale card in the dark so deep that it is nearly black.
var StarOnInk rl.Color

// StaffInk is the ink of the notes, for the engraver.
var StaffInk rl.Color

// Wood is the piano's case.
var Wood rl.Color

// The four are the Granum logo's, exactly, and are drawn as they are: not
// shaded, not mixed. Where text on one is hard to read, the text's colour
// is changed (OnLogo).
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
