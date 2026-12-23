package kit

import (
	"gehoer/internal/look"
	"strings"
)

// MeasureText measures text as drawn: Kit.TextWidth, once LoadFonts has
// run; nil before. WrapLines breaks lines by it.
var MeasureText func(s string, size float32) float32

// MeasureLabel measures what is written on a button: Kit.LabelWidth, once
// LoadFonts has run; nil before.
var MeasureLabel func(s string, size float32) float32

// WrapLines breaks s into lines no wider than width at size, a word at a
// time. A text is asked for every frame, for its height and to be drawn:
// it is broken once, and kept.
func WrapLines(s string, size, width float32) []string {
	key := lineKey{s, size, width, look.TextScale()}
	if l, ok := wrapped[key]; ok {
		return l
	}
	if len(wrapped) > 256 {
		wrapped = map[lineKey][]string{}
	}
	var lines []string
	line := ""
	for _, word := range strings.Fields(s) {
		c := word
		if line != "" {
			c = line + " " + word
		}
		if line != "" && MeasureText(c, size) > width {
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

// lineKey names a text broken into lines: the text, its size and width,
// and the text scale, which changes how wide it is drawn. The language
// changes it too: ForgetLines empties wrapped.
type lineKey struct {
	s               string
	size, width, ts float32
}

var wrapped = map[lineKey][]string{}

// ForgetLines drops every line broken so far: they were broken in the
// language before (toggleLang).
func ForgetLines() { wrapped = map[lineKey][]string{} }
