package layout

import (
	"gehoer/internal/look"
	"gehoer/internal/notation"
	"gehoer/internal/piano"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Where the words that flash by a question stand: one place on a screen,
// whatever is asked, which nothing else comes into (the user, 2026-12-30:
// "just move the answer window slightly to the right and then set like a
// maximum length on the text. Make it just long enough to fit all of the
// interval names in one go. Otherwise, we don't really care where it
// splits").
//
// On the Mac and in a browser there the staff stands a little to the right,
// and the words have the room at its left, on up to three lines: praise is to
// be large. A scale's staff is as long as the window and leaves no such room.
//
// There, and on a phone, the words are one line under the staff, to the left
// of the column that hides the answer. Three tones or more, one after the
// other, have a column nearly as long as the staff: it ends over the words
// (ColumnFoot). A tall phone held upright has room for them over the staff
// and all its notes.

const (
	// wordsEnd is how far along the staff the words may reach, in its own
	// units. The column of an interval begins no sooner, also when it has
	// grown round the signs of the notes in it (staff.View's WordsEnd).
	wordsEnd = 256
	// ColumnFoot is how far under the staff's bottom line the words have
	// their room, and a long column ends: as far as the clef reaches, and
	// the lowest note there is, two ledger lines down.
	ColumnFoot = 51
	// wordsAir is the room over and under the words, as a share of their
	// size: small letters dance less than large ones (effects' danceOf),
	// and have a thinner outline.
	wordsAir = 0.125
	// riseShare is how much higher than a capital a «d» reaches, as a
	// share of the size too.
	riseShare = 0.07
	// wordsTall is how tall the room for a line is, as such a share.
	wordsTall = riseShare + capShare + tailShare + 2*wordsAir
	// easyWords is a size that is easy to read on a phone, and mostLift
	// how far the staff may stand higher for it, in its own units: over
	// the highest notes there is a little more room than that.
	easyWords, mostLift = 17, 12
)

const (
	// macWords is the most the size of the words is on the Mac, lowWords
	// on a phone where they stand under the staff.
	macWords, lowWords = 24, 22
	// longestName is how wide the longest name of the twelve intervals
	// is, of all languages, as a share of the size it is drawn at, and
	// longestRead that of the longest there is («Seconde augmentée.»).
	longestName, longestRead = 14.8, 16.9
)

const (
	// besideWords is the size of the words at the left of the Mac's staff,
	// and besideLines how many lines there is room for.
	besideWords, besideLines = 32, 3
	// besideW is how wide that room is: the longest name and its outline.
	// besideAir is the air between it and the staff.
	besideW, besideAir = 486, 24
	// staffAside is how much to the left of the window's middle that staff
	// begins. In the narrowest window, 1200 wide, the words then begin at
	// the margin, and the longest staff of a chord, 580, ends at the other.
	staffAside = 36
)

// staffAfterWords is where a staff with the words at its left begins: one
// place in a window, however long the staff is.
func (in MacIn) staffAfterWords() float32 { return in.W/2 - staffAside }

// wordsBeside reports whether the words have their room at the left of the
// staff: by every question on a staff that then ends inside the margin.
func (in MacIn) wordsBeside() bool {
	return !in.Beside && !in.Page &&
		in.staffAfterWords()+in.StaffW <= in.W-look.Margin
}

// besideStaff is the room for words at the left of a staff that begins at
// staffX, whose lines have their middle at mid.
func besideStaff(staffX, mid, textScale float32) PraiseRoom {
	const size = besideWords
	high := size * textScale * (capShare + (besideLines-1)*pitchShare)
	return LayPraise(staffX-besideAir-besideW, mid-high/2, besideW, size,
		besideLines, textScale)
}

// underStaff is the room for words under a staff that begins at staffX, has
// its bottom line at line and is drawn zoom times its own size. They stand
// in the middle between it and what is below, at foot, and are no larger
// than most and never farther to the left than left.
func underStaff(left, staffX, line, zoom, foot, most,
	textScale float32) PraiseRoom {
	top, end := line+ColumnFoot*zoom, staffX+wordsEnd*zoom
	size := min(most, float32(int((end-left)/(longestName*textScale))),
		float32(int((foot-top)/(wordsTall*textScale)+0.01)))
	x := max(left, end-longestRead*size*textScale)
	high := wordsTall * size * textScale
	y := (top + foot - high) / 2
	return PraiseRoom{Room: rl.NewRectangle(x, y, end-x, high),
		Size: size, Lines: 1, Pitch: size * textScale * pitchShare,
		top: y + (riseShare+wordsAir)*size*textScale}
}

// overStaff is the room for words over a staff and all its notes: w wide,
// and no larger than most.
func overStaff(x, w, caps, most float32, lines int,
	textScale float32) PraiseRoom {
	size := min(most, float32(int(w/(longestName*textScale))))
	return LayPraise(x, caps, w, size, lines, textScale)
}

// words finds the Mac's room for words: at the left of the staff, or under it
// and over the piano with the bonus round's gold frame.
func (l *Mac) words(in MacIn) {
	block := float32(notation.BlockBottom - notation.BlockTop)
	line := l.Staff.Y + max(0, (l.Staff.Height-block)/2) +
		notation.BlockLine - notation.BlockTop
	if l.WordsBeside {
		l.Words = besideStaff(l.Staff.X,
			line-notation.StaffSpacesToPixels(2), in.TextScale)
		return
	}
	// a question on a staff longer than it needs stands in its middle
	x := l.Staff.X + (l.Staff.Width-PageStaffW)/2
	l.Words = underStaff(look.Margin, x, line, 1, overPiano(l.PianoView),
		macWords, in.TextScale)
}

// wordsUnder finds the phone's room for words under the staff and over foot.
// The room is that under a staff as long as most, whose room is staff: a
// longer one is smaller, about the same middle, and ends over it. Only by the
// circle, where nothing else is asked, is it that of the staff there.
func (l *Phone) wordsUnder(in PhoneIn, staff rl.Rectangle, foot float32) {
	zoom := staff.Height / (notation.BlockBottom - notation.BlockTop)
	x := staff.X + staff.Width/2 - in.wordsStaff()*zoom/2
	line := staff.Y + (notation.BlockLine-notation.BlockTop)*zoom
	l.Praise = underStaff(sideMargin, x, line, zoom, foot, lowWords,
		in.TextScale)
}

// liftForWords is how much higher a staff in the room given has to stand for
// the words under it, over foot, to be easy to read: a large staff leaves them
// little room.
func (in PhoneIn) liftForWords(staff rl.Rectangle, foot float32) float32 {
	zoom := staff.Height / (notation.BlockBottom - notation.BlockTop)
	wide := (wordsEnd-in.wordsStaff()/2)*zoom + staff.X + staff.Width/2 -
		sideMargin
	size := min(easyWords, float32(int(wide/(longestName*in.TextScale))))
	under := staff.Y +
		(notation.BlockLine-notation.BlockTop+ColumnFoot)*zoom
	need := wordsTall*size*in.TextScale - (foot - under)
	return max(0, min(need, mostLift*zoom))
}

// wordsStaff is how long the staff is that the words have their room under.
func (in PhoneIn) wordsStaff() float32 {
	if in.Circle {
		return in.StaffW
	}
	return PageStaffW
}

// overPiano is where the room over the piano ends, with the bonus round's
// gold frame round it.
func overPiano(view rl.Rectangle) float32 {
	return piano.Drawn(view).Y - bonusFrameRoom
}
