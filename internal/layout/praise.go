package layout

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// PraiseRoom is where the words that flash are written, praise and grades
// and names alike, and the one size they all have on a screen. A text that
// does not fit is shown in parts, never made smaller.
type PraiseRoom struct {
	Room  rl.Rectangle
	Size  float32 // as text sizes are, before look.TextScale
	Lines int     // how many lines there is room for
	Pitch float32 // from one line to the next
	// Most is how much larger the words may swell and still touch nothing
	// round the room; 0 where they lie over the staff anyhow.
	Most float32
	// top is where the capitals of a text of all the lines begin
	top float32
}

// PraiseSize is the size of the praise where there is room enough.
const PraiseSize = 40

// praiseAir is the room over the capitals and under the tails of the
// praise: its letters dance by 5, and their light edge is 3.
const praiseAir = 8

// The measures of the title font, as shares of the size it is drawn at: a
// capital, and how far the tail of a «g» hangs. They are a little more than
// both Union Gothic's and Ubuntu's, which stands in for it.
const (
	capShare   = 0.63
	tailShare  = 0.2
	pitchShare = 1.05
	// swellShare is how far down the tails come, for each unit the size
	// swells (effects.Popup).
	swellShare = 0.88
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
		Size: size, Lines: lines, Pitch: size * textScale * pitchShare,
		top: top}
}

// Caps is where the capitals of the first of n lines begin: fewer lines
// than there is room for stand in the middle of it.
func (p PraiseRoom) Caps(n int) float32 {
	return p.top + float32(max(0, p.Lines-n))*p.Pitch/2
}
