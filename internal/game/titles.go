package game

import (
	"gehoer/internal/kit"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The title of the question's screen shares its line with the counters. One
// too long for the room beside them goes on more lines, and is never written
// over them.

// headLines is a title as it is written: its lines, in the player's
// language, and their size.
type headLines struct {
	lines []string
	size  float32
}

const (
	// titlePitch is from one line of a title to the next, and titleTall
	// a line from the top of its capitals to the foot of a «g», both of
	// the height of a line of text.
	titlePitch, titleTall = 1.05, 0.83
	// oneLine is how much smaller a title is made to stand on one line.
	oneLine = 0.75
)

// fitTitle writes title at size, or a little smaller, on one line; or as
// large as it can be on more, in a room high units high. The room is as
// wide as width tells for a size.
func (g *Game) fitTitle(title string, size, high float32,
	width func(size float32) float32) headLines {
	f := g.TitleFont
	for s := size; s >= size*oneLine; s-- {
		if w := width(s); g.WidthIn(f, title, s) <= w {
			return headLines{g.LinesIn(f, title, s, w), s}
		}
	}
	const least = 8 // to end somewhere: no title comes near it
	for s := size; s > least; s-- {
		h := headLines{g.LinesIn(f, title, s, width(s)), s}
		n := float32(len(h.lines) - 1)
		if s*look.TextScale()*(titleTall+n*titlePitch) <= high &&
			h.width(f) <= width(s) {
			return h
		}
	}
	return headLines{g.LinesIn(f, title, least, width(least)), least}
}

// width is how wide the widest line is.
func (h headLines) width(f rl.Font) (w float32) {
	for _, line := range h.lines {
		w = max(w, kit.Measure(f, line, h.size*look.TextScale()))
	}
	return w
}

// draw writes the lines from x, about the line that has its top at y.
func (h headLines) draw(f rl.Font, x, y float32, c rl.Color) {
	pitch := h.size * look.TextScale() * titlePitch
	y -= float32(len(h.lines)-1) * pitch / 2
	for i, line := range h.lines {
		kit.DrawLetters(f, line, x, y+float32(i)*pitch, h.size, c)
	}
}
