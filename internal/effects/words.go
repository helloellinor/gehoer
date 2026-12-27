package effects

import (
	"math"

	"gehoer/internal/kit"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// How a word in one of the logo's colours is set off from the ground it
// stands on: the colour is exact, so something round it must do it.

// WordStyle is a way to do it.
type WordStyle int

const (
	// Outlined draws a thin line round the letters (look.EdgeOf).
	Outlined WordStyle = iota
	// Plated writes the word on a plate in its colour (look.OnLogo).
	Plated
)

// FlashStyle is the flashing words' style; set it to Plated to switch.
var FlashStyle = Outlined

// ring is the way to each of the copies that together make an outline, all
// equally far off. With so many the line is even and its corners are round.
var ring = func() (r [16][2]float32) {
	for i := range r {
		turn := float64(i) / float64(len(r))
		sin, cos := math.Sincos(2 * math.Pi * turn)
		r[i] = [2]float32{float32(cos), float32(sin)}
	}
	return r
}()

// OutlineOf is how thick the outline is round letters of the title font so
// high: it follows their size, so small words do not drown in it.
func OutlineOf(height float32) float32 { return height * 0.031 }

// DotOutlineOf is the same for the digit font, whose dots are smaller than
// the strokes of a title.
func DotOutlineOf(height float32) float32 { return OutlineOf(height) / 2 }

// outlineInk is the colour of each copy round a word in c. When the word
// fades, each has a share, so that all of them, one over another, are as
// faint as the word.
func outlineInk(c rl.Color) rl.Color {
	edge := look.EdgeOf(opaque(c))
	clear := 1 - float64(c.A)/255
	edge.A = uint8(255 * (1 - math.Pow(clear, 1/float64(len(ring)))))
	return edge
}

// Edged writes a word at x, y in the colour c, its outline first, thick
// units wide: write is called for each time the word is drawn.
func Edged(x, y, thick float32, c rl.Color,
	write func(x, y float32, c rl.Color)) {
	edge := outlineInk(c)
	for _, d := range ring {
		write(x+d[0]*thick, y+d[1]*thick, edge)
	}
	write(x, y, c)
}

// piece is a part of a word, ready to be drawn: a letter, or all of it.
type piece struct {
	text string
	x, y float32
	line float32 // the y its plate follows: a dancing letter may leave it
	ink  rl.Color
}

// drawOutlined draws the pieces of a word, all the outlines first, so that
// none lies over the letter before it.
func drawOutlined(f rl.Font, word []piece, size, thick float32) {
	for _, p := range word {
		edge := outlineInk(p.ink)
		for _, d := range ring {
			kit.DrawLetters(f, p.text, p.x+d[0]*thick,
				p.y+d[1]*thick, size, edge)
		}
	}
	for _, p := range word {
		kit.DrawLetters(f, p.text, p.x, p.y, size, p.ink)
	}
}

// drawPlated draws the pieces of a word on plates in their own colours.
func drawPlated(k *kit.Kit, f rl.Font, word []piece, size float32) {
	height := size * look.TextScale()
	capTop, capH := k.CapOffsetIn(f, size), k.CapHeight(f, size)
	for from := 0; from < len(word); {
		n := plateRun(word[from:])
		first, last := word[from], word[from+n-1]
		end := last.x + kit.Measure(f, last.text, height)
		r, c := plateRect(first.x, end, first.line+capTop, capH, height)
		look.DrawShape(r, c, first.ink)
		from += n
	}
	for _, p := range word {
		kit.DrawLetters(f, p.text, p.x, p.y, size, plateInk(p.ink))
	}
}

// platable reports whether every piece has a colour of the logo's, which
// alone have a text colour that goes with them.
func platable(word []piece) bool {
	for _, p := range word {
		if _, ok := look.OnLogo(opaque(p.ink)); !ok {
			return false
		}
	}
	return true
}

// plateRun is how many of the pieces, from the first, share its plate:
// those of its colour.
func plateRun(word []piece) int {
	for i, p := range word {
		if p.ink != word[0].ink {
			return i
		}
	}
	return len(word)
}

// plateRect is the plate behind letters from left to right, whose capitals
// are capH high from top, in a font so high: as much air on every side, and
// room under the line for a g.
func plateRect(left, right, top, capH, height float32) (rl.Rectangle,
	look.Corners) {
	air := height * 0.2
	r := air * 0.9
	return rl.NewRectangle(left-air, top-air, right-left+2*air,
		capH+2*air), look.Corners{r, r, r, r}
}

// plateInk is the colour of the letters on a plate in c, as faint as it.
func plateInk(c rl.Color) rl.Color {
	ink, _ := look.OnLogo(opaque(c))
	ink.A = c.A
	return ink
}

// opaque is c before it fades.
func opaque(c rl.Color) rl.Color {
	c.A = 255
	return c
}
