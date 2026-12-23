package kit

import (
	"slices"
	"strings"
	"testing"

	"gehoer/internal/localization"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// measureLetters has every letter 10 wide, whatever the size, for one
// test, so the tests need no font and no window.
func measureLetters(t *testing.T) {
	was := MeasureText
	MeasureText = func(s string, _ float32) float32 {
		return 10 * float32(len([]rune(s)))
	}
	ForgetLines()
	t.Cleanup(func() { MeasureText = was; ForgetLines() })
}

// A text is broken between words, and each line takes as many words as
// there is room for.
func TestWrapLines(t *testing.T) {
	measureLetters(t)
	for _, c := range []struct {
		text  string
		width float32
		want  []string
	}{
		{"ein to tre", 1000, []string{"ein to tre"}},
		{"ein to tre", 60, []string{"ein to", "tre"}}, // just room
		{"ein to tre", 59, []string{"ein", "to", "tre"}},
		{"  ein \n to  ", 1000, []string{"ein to"}},
		{"", 100, nil},
		// ø is one letter, though it is stored as two bytes
		{"høyr høgt", 40, []string{"høyr", "høgt"}},
		// a word wider than the line stands alone: it is not cut
		{"ei undervassfotograf no", 50,
			[]string{"ei", "undervassfotograf", "no"}},
	} {
		got := WrapLines(c.text, 20, c.width)
		if !slices.Equal(got, c.want) {
			t.Errorf("%q in %v: %q, want %q",
				c.text, c.width, got, c.want)
		}
	}
}

// Whatever the width, no word is lost and none changes places.
func TestWrapKeepsEveryWord(t *testing.T) {
	measureLetters(t)
	const text = "Det du har lært, att før du gløymer det."
	for width := float32(10); width < 450; width += 10 {
		lines := WrapLines(text, 20, width)
		if got := strings.Join(lines, " "); got != text {
			t.Errorf("in %v: %q", width, got)
		}
	}
}

// LinesIn breaks a text by the font it is given, and keeps its lines apart
// from another font's: the bold is wider, and broken earlier. The fonts are
// made up, all their letters as wide as their size.
func TestLinesInEachFont(t *testing.T) {
	measureLetters(t)
	wasWidths := widths
	widths = map[widthKey]float32{}
	t.Cleanup(func() { widths = wasWidths })
	font := func(id uint32, letter float32) (f rl.Font) {
		f.Texture.ID, f.BaseSize = id, 10
		for _, s := range []string{"ein", "to", "ein to"} {
			widths[widthKey{id, s}] = letter * float32(len(s))
		}
		return f
	}
	g := &Kit{Tongue: localization.Nynorsk}
	for _, c := range []struct {
		font rl.Font
		want int
	}{{font(1, 5), 1}, {font(2, 7), 2}, {font(1, 5), 1}} {
		width := 35 * look.TextScale()
		if got := g.LinesIn(c.font, "ein to", 10, width); len(got) !=
			c.want {
			t.Errorf("font %d: %q, want %d lines",
				c.font.Texture.ID, got, c.want)
		}
	}
}

// The lines are kept, since they are asked for every frame. ForgetLines
// throws them away when the language changes: the same text is then
// written with other words, and may need to be broken elsewhere.
func TestForgetLines(t *testing.T) {
	measureLetters(t)
	WrapLines("ein to", 20, 60)
	MeasureText = func(string, float32) float32 { return 1000 }
	if got := WrapLines("ein to", 20, 60); len(got) != 1 {
		t.Errorf("measured again though kept: %q", got)
	}
	ForgetLines()
	if got := WrapLines("ein to", 20, 60); len(got) != 2 {
		t.Errorf("after ForgetLines: %q, want two lines", got)
	}
}
