package kit

import (
	"gehoer/internal/localization"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// MeasureText measures a text that is in the player's language already, as
// Kit.Text draws it, once LoadFonts has run; nil before. WrapLines breaks
// lines by it.
var MeasureText func(s string, size float32) float32

// MeasureLabel measures what is written on a button: Kit.LabelWidth, once
// LoadFonts has run; nil before.
var MeasureLabel func(s string, size float32) float32

// WrapLines breaks s into lines no wider than width at size, a word at a
// time.
func WrapLines(s string, size, width float32) []string {
	key := lineKey{s, 0, size, width, look.TextScale()}
	return key.lines(func(line string) float32 {
		return MeasureText(line, size)
	})
}

// LinesIn is s in the player's language, broken as WrapLines breaks it but
// measured in the font f. The lines are ready to be drawn, by DrawLetters:
// a line alone is no text to look up in the word list.
func (g *Kit) LinesIn(f rl.Font, s string, size, width float32) []string {
	return LinesAsWritten(f, g.Tr(s), size, width)
}

// LinesAsWritten is LinesIn for a text that is in the player's language
// already: looked up once more, a tone's name could become another's.
func LinesAsWritten(f rl.Font, s string, size, width float32) []string {
	key := lineKey{s, f.Texture.ID, size, width, look.TextScale()}
	return key.lines(func(line string) float32 {
		return Measure(f, line, size*look.TextScale())
	})
}

// lineKey names a text broken into lines: the text, the font it is
// measured in (its texture, or 0 for MeasureText), its size and width, and
// the text scale, which changes how wide it is drawn. The language changes
// it too: ForgetLines empties wrapped.
type lineKey struct {
	s               string
	font            uint32
	size, width, ts float32
}

var wrapped = map[lineKey][]string{}

// lines breaks the text where measure says that a line is full. A text is
// asked for every frame, for its height and to be drawn: it is broken once,
// and kept.
func (key lineKey) lines(measure func(string) float32) []string {
	if l, ok := wrapped[key]; ok {
		return l
	}
	if len(wrapped) > 256 {
		wrapped = map[lineKey][]string{}
	}
	var lines []string
	line := ""
	for _, word := range localization.Words(key.s) {
		c := word
		if line != "" {
			c = line + " " + word
		}
		if line != "" && measure(c) > key.width {
			lines = append(lines, line)
			c = word
		}
		line = c
	}
	if line != "" {
		lines = append(lines, line)
	}
	wrapped[key] = lines
	return lines
}

// ForgetLines drops every line broken so far: they were broken in the
// language before (toggleLang).
func ForgetLines() { wrapped = map[lineKey][]string{} }
