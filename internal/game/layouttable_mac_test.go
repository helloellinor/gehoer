//go:build !android && !touch

package game

import (
	"gehoer/internal/drill"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/praise"
	"gehoer/internal/run"
)

// homePart and exercisePart are parts of those screens the layout tool can
// move: none on the Mac's home.
const homePart, exercisePart = "", "piano"

// The parts of the golden table (layouttable_test.go) only the Mac has.

// header writes down the back button, which the Mac places as it draws the
// title, and the room of a menu page.
func (tb *table) header() {
	tb.g.Draw()
	tb.rect("esc", tb.g.EscButton().Rect)
	tb.rect("menu's room", tb.g.PageRoom())
	f, size := tb.g.TitleFont, float32(layout.MacMenuTitle)
	tb.nums("menu's title and esc",
		layout.MacTitleY(f, size, look.TextScale()),
		layout.EscUnder(tb.g.CapHeight(f, size)).Y)
}

// exerciseOwn writes down what stands between the title and the control
// buttons, and the row of the status.
func (tb *table) exerciseOwn() {
	g := tb.g
	tb.rect("staff's room", g.macStaff())
	l := g.macLayoutNow()
	tb.nums("staff, piano's height, answers", l.Staff.Y, l.PianoH,
		l.AnswersTop)
	tb.nums("columns", float32(l.Cols))
	tb.nums("status, from, to, middle", g.macStatusLeft(),
		macStatusRight(), g.macStatusMid())
	x, y, size := g.titlePlace(g.exerciseTitle())
	tb.nums("title", x, y, size)
}

// statusRow writes down what the status row holds in every state it has:
// how wide each part of it is, from left to right, and where it begins.
// How the parts look is held by the pictures of cmd/preview.
func (tb *table) statusRow() {
	lesson := func(questions int) func(g *Game) {
		return func(g *Game) {
			g.askAmong(drill.KindInterval, 4)
			g.lesson.Questions = questions
		}
	}
	points := func(score, stars int) func(g *Game) {
		return func(g *Game) {
			lesson(10)(g)
			g.juice.Score, g.Progress.Stars = score, stars
		}
	}
	for _, s := range []struct {
		name string
		set  func(g *Game)
	}{
		{"a lesson of 10", lesson(10)},
		{"a lesson of 5, one answered", func(g *Game) {
			lesson(5)(g)
			g.unlockAt = 0
			g.answer(g.q.choice)
		}},
		{"a lesson without an end", lesson(0)},
		{"free practice", func(g *Game) { g.startLesson(-1, 0) }},
		{"free practice, many answered", func(g *Game) {
			g.startLesson(-1, 0)
			g.right, g.total = 104, 117
		}},
		{"free practice, editing", (*Game).PreviewFreeEdit},
		{"review", func(g *Game) {
			g.PreviewRecord() // cards that are due
			g.PreviewReview()
		}},
		{"weekly test", (*Game).PreviewWeeklyTest},
		{"the game", (*Game).PreviewGame},
		{"the game, no lives", func(g *Game) {
			g.PreviewGame()
			g.blitz.Lives = 0
		}},
		{"the game, the level won", func(g *Game) {
			g.PreviewGame()
			g.blitz.LevelRights = run.RightPerLevel
		}},
		{"the game, combo at its best", func(g *Game) {
			g.PreviewGame()
			g.streak = praise.ComboSteps[len(praise.ComboSteps)-1]
		}},
		{"no points, no stars", points(0, 0)},
		{"many points and stars", points(1234567, 10240)},
		{"points under nothing", points(-40, 3)},
	} {
		tb.screen("status row, "+s.name, s.set, func(tb *table) {
			// screen gave every state the same points and stars
			tb.g.Progress.Stars = 137
			s.set(tb.g)
			tb.g.Tick()
			var widths []float32
			for _, it := range tb.g.macStatus(look.Seconds()) {
				widths = append(widths, it.w)
			}
			tb.nums("widths", widths...)
			tb.nums("begins", tb.g.macStatusLeft())
			tb.rect("pencil", tb.g.editButton().Rect)
			x, y, size := tb.g.titlePlace(tb.g.exerciseTitle())
			tb.nums("title", x, y, size)
		})
	}
}
