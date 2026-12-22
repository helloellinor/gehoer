package game

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/look"
	"gehoer/internal/menus"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The parts of the Mac's game screen, each movable in the layout tool
// (go run ./cmd/layouttool mac): where they stand is worked out here, once,
// and drawn and clicked from the same place.

// macStaff is the room of the staff with its notes, high and low, on the
// Mac: centred, from staffBlockTop to staffBlockBottom.
func (g *Game) macStaff() rl.Rectangle {
	w := g.staffWidth()
	y, _, _ := g.macMiddle()
	if g.Screen == commons.ScreenKeySig || g.circle() {
		// faste forteikn and the circle's lessons (Sak 226): the
		// staff on the left, the circle beside it
		return rl.NewRectangle(look.Margin, y, w, g.macBlock())
	}
	return nudged("notelinjer", rl.NewRectangle((look.ScreenWidth-w)/2,
		y, w, g.macBlock()))
}

// macBlock is the height of the staff's room; in a circle lesson the
// circle stands beside the staff, and both have all the height over
// the piano (the staff in its middle, drawStaffBlock).
func (g *Game) macBlock() float32 {
	if !g.circle() {
		return staffBlockBottom - staffBlockTop
	}
	top, pianoH, answersTop := g.macMiddle()
	room := look.ReadDial("mac.piano.luft", 24, 6, 60)
	return answersTop - 2*room - pianoH - top
}

// macMiddle lays out what stands between the title and the control
// buttons: the staff, the piano and the answers, one under the other with
// the same room between, the whole kept together in the middle of the
// room there is. The flashes are written in the staff's own room above
// its lines, as on the phone lying down, so it may stand right under the
// title. When the answers take so many rows that it does not all fit,
// the piano gives way. It gives the staff's top, the piano's height, and
// where the answers begin.
func (g *Game) macMiddle() (staffTop, pianoH, answersTop float32) {
	ts := look.TextScale()
	// under the title and its line
	top := macTitleY(g.TitleFont, macExerciseTitle) + macExerciseTitle*ts +
		8 + 20*ts + 8
	bottom := float32(macControlsY - buttonGap)
	cols := g.macColumns()
	rows := float32((len(g.lesson.Choices) + cols - 1) / cols)
	answersH := rows*buttonH + (rows-1)*buttonGap
	block := float32(staffBlockBottom - staffBlockTop)
	room := look.ReadDial("mac.piano.luft", 24, 6, 60)
	full := look.ReadDial("mac.piano.høgd", 190, 60, 300)
	if g.circle() {
		// the circle is staff and answers in one: no rows under the
		// piano, which stands on the control buttons' gap
		return top, 150, bottom + room
	}
	rest := bottom - top - block - 2*room - answersH // what the piano may have
	pianoH = min(full, max(60, rest))
	// what is over, shared above and below
	staffTop = top + max(0, (rest-pianoH)/2)
	answersTop = staffTop + block + room + pianoH + room
	return
}

// macControlsY is the top of the row of control buttons on the Mac, at the
// foot of the window, above the clock along its bottom edge.
const macControlsY = ScreenHeightMac - 12 - 22 - buttonH

// ScreenHeightMac is the height of the Mac's canvas.
const ScreenHeightMac = 800

// macAnswersTop is where the answers begin: under the piano at its full
// height when there is room, and higher, with the piano lower, when three
// rows of answers have to fit above the control buttons.
func (g *Game) macAnswersTop() float32 {
	_, _, a := g.macMiddle()
	return a
}

// The status row stands in the title's line, its right end at the
// margin. What is in it is in exercise_mac.go; here is where the row and
// the star at its end stand, as won stars fly there (starCentre, which
// the phone's build has too).

// macStatusRight is the row's right end, and macStatusMid its middle
// level, that of the title's capitals; both moved as in the layout tool.
func macStatusRight() float32 {
	return look.ScreenWidth - look.Margin + nudges["mac/status"].X
}

func (g *core) macStatusMid() float32 {
	return look.Margin + g.CapHeight(g.TitleFont, macExerciseTitle)/2 +
		nudges["mac/status"].Y
}

// macStarsWidth is how wide the row's star and its number are.
func (g *core) macStarsWidth() float32 {
	n := fmt.Sprint(g.Progress.Stars)
	return 2*menus.MacGlyph + 12 +
		g.WidthIn(g.DigitFont, n, menus.MacDigits)
}

// macStarCentre is the middle of the row's star.
func (g *core) macStarCentre() (x, y float32) {
	return macStatusRight() - g.macStarsWidth() + menus.MacGlyph,
		g.macStatusMid()
}
