package layout

import (
	"gehoer/internal/look"
	"gehoer/internal/notation"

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

// swellsInto lets the words swell into the air under the room, clear tall.
func (p *PraiseRoom) swellsInto(clear float32) {
	p.Most = 1 + clear/(swellShare*p.Size)
}

// MovedTo is the room with its top left corner at x, y.
func (p PraiseRoom) MovedTo(x, y float32) PraiseRoom {
	p.top += y - p.Room.Y
	p.Room.X, p.Room.Y = x, y
	return p
}

// PraiseClear is the least air between the praise's room and what is under
// it, enough for the words to swell a little.
const PraiseClear = look.Small / 2

// PraiseOver is a room for one line of praise, w wide, that ends right over
// what begins at y, with the least air between.
func PraiseOver(x, y, w, textScale float32) PraiseRoom {
	h := praiseH(PraiseSize, 1, textScale)
	p := LayPraise(x, y-PraiseClear-h+praiseAir, w, PraiseSize, 1,
		textScale)
	p.swellsInto(PraiseClear)
	return p
}

// PraisedH is the height one line of praise takes, with the air under it.
func PraisedH(textScale float32) float32 {
	return praiseH(PraiseSize, 1, textScale) + PraiseClear
}

// How far the ink of a staff reaches up and down from its middle, in the
// staff's own units.
var (
	// notesInk is with notes: as far as the band that hides them
	notesInk = notation.BandRect(0, 1, 0).Height / 2
	// signsInk is with the clef and a key's signs alone: two spaces over
	// the lines and under them
	signsInk = notation.StaffSpacesToPixels(4)
)

// layPraised centres a staff of the given length in area, as large as it
// fits there with one line of praise over it, from the staff's left end.
// ink is how far the staff's ink reaches from its middle (notesInk). Where
// there is no room for the praise over a staff in the middle, the staff
// stands lower.
func layPraised(area rl.Rectangle, length, ink,
	textScale float32) (praise PraiseRoom, staff rl.Rectangle) {
	h := PraisedH(textScale)
	zoom := min(2.2, area.Width/(length+40), (area.Height-h)/(2*ink))
	mid := area.Y + max(area.Height/2, h+ink*zoom)

	tall := zoom * (notation.BlockBottom - notation.BlockTop)
	staff = rl.NewRectangle(area.X, mid-tall/2, area.Width, tall)
	w := length * zoom
	praise = PraiseOver(area.X+(area.Width-w)/2, mid-ink*zoom, w,
		textScale)
	return praise, staff
}

// Caps is where the capitals of the first of n lines begin: fewer lines
// than there is room for stand in the middle of it.
func (p PraiseRoom) Caps(n int) float32 {
	return p.top + float32(max(0, p.Lines-n))*p.Pitch/2
}
