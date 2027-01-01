package layout

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// PraiseRoom is the room upright over the staff, as high as lines of praise
// of a size. The words that flash were written there before they were burnt
// into the piano's wood. It holds the staff where it is.
type PraiseRoom struct {
	Room  rl.Rectangle
	Size  float32 // as text sizes are, before look.TextScale
	Lines int     // how many lines there is room for
}

// PraiseSize is the size of the praise where there is room enough.
const PraiseSize = 40

// praiseAir is the room over the capitals and under the tails of the
// praise: its letters dance by 5, and their outline is 2.
const praiseAir = 8

// The measures of the title font, as shares of the size it is drawn at: a
// capital, and how far the tail of a «g» hangs. They are a little more than
// both Union Gothic's and Ubuntu's, which stands in for it.
const (
	capShare   = 0.63
	tailShare  = 0.2
	pitchShare = 1.05
)

// praiseH is the height of a room for so many lines of praise.
func praiseH(size float32, lines int, textScale float32) float32 {
	return 2*praiseAir + size*textScale*
		(capShare+tailShare+float32(lines-1)*pitchShare)
}

// LayPraise is a room for praise w wide, where the capitals of its first
// line begin at top.
func LayPraise(x, top, w, size float32, lines int,
	textScale float32) PraiseRoom {
	return PraiseRoom{
		Room: rl.NewRectangle(x, top-praiseAir, w,
			praiseH(size, lines, textScale)),
		Size: size, Lines: lines}
}
