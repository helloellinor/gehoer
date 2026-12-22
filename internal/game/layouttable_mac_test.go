//go:build !android && !touch

package game

// homePart and exercisePart are parts of those screens the layout tool can
// move: none on the Mac's home.
const homePart, exercisePart = "", "piano"

// The parts of the golden table (layouttable_test.go) only the Mac has.

// header writes down the back button, which the Mac places as it draws the
// title, and the room of a menu page.
func (tb *table) header() {
	tb.g.Draw()
	tb.rect("esc", tb.g.escButton().Rect)
	tb.rect("menu's room", menuFrame{&tb.g.core}.Area())
	tb.nums("menu's title and esc", macTitleY(tb.g.TitleFont,
		macMenuTitle), macMenuEscY(tb.g.TitleFont))
}

// exerciseOwn writes down what stands between the title and the control
// buttons, and the row of the status.
func (tb *table) exerciseOwn() {
	g := tb.g
	tb.rect("staff's room", g.macStaff())
	top, pianoH, answers := g.macMiddle()
	tb.nums("staff, piano's height, answers", top, pianoH, answers)
	tb.nums("columns", float32(g.macColumns()))
	tb.nums("status, from, to, middle", g.macStatusLeft(),
		macStatusRight(), g.macStatusMid())
	x, y, size := g.titlePlace(g.exerciseTitle())
	tb.nums("title", x, y, size)
}
