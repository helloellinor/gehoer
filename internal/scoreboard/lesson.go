package scoreboard

import (
	"fmt"

	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The board at the end of a lesson.

// passed reports whether the lesson just played is passed.
func (b *Board) passed() bool { return b.Result.Percent >= drill.PassPercent }

// onward reports whether the next lesson is the one to take: this one is
// passed, and there is one more.
func (b *Board) onward() bool { return b.passed() && b.Result.HasNext }

// LessonButtons are the ways on from a lesson's board: the one to take
// large (the next lesson once this one is passed, else this one again),
// and under it, side by side, the other and home.
func (b *Board) LessonButtons() (again, next, home control.Button) {
	big, small := EndButtons()
	w := (small.Rect.Width - 16) / 2
	s := small.Rect
	left := rl.NewRectangle(s.X, s.Y, w, s.Height)
	right := rl.NewRectangle(s.X+w+16, s.Y, w, s.Height)
	again = control.Button{Label: "Ein gong til", Key: "mellomrom"}
	next = control.Button{Label: "Neste leksjon", Key: "return"}
	home = control.Button{Rect: right, Label: "Heim", Key: "esc"}
	if b.onward() {
		next.Rect, again.Rect = big.Rect, left
	} else {
		again.Rect, next.Rect = big.Rect, left
	}
	return
}

// drawLesson draws the answers right, the share right and the longest
// combo, and the answers as balls.
func (b *Board) drawLesson(now float64) {
	r := &b.Result
	l := b.Layout()
	b.drawBox(l, r.Heading, []stat{
		{fmt.Sprintf("%d/%d", r.Right, r.Total), "rette"},
		{fmt.Sprintf("%d %%", r.Percent), "prosent"},
		{fmt.Sprint(r.BestCombo), "lengste kombo"},
	}, now)
	b.drawAnswerBalls(b.answersLeft(), l.BallsY+ballR)
	b.drawRank(l, now)

	// the one to take large and dark, the other and home light under it
	again, next, home := b.LessonButtons()
	main, other := again, next
	if b.onward() {
		main, other = next, again
	}
	main.Size, other.Size, home.Size = 30, 24, 24
	if look.Touch {
		c := panelCorners
		main.Corners, other.Corners, home.Corners = c, c, c
	}
	control.Draw(b, main, look.MainFill, look.OnMain, true)
	if r.HasNext {
		control.Draw(b, other, look.ButtonFill, look.Ink, true)
	} else {
		// the other is the next lesson, and there is none to open
		control.Draw(b, other, look.OffFill, look.Faint, false)
	}
	control.Draw(b, home, look.ButtonFill, look.Ink, true)
}

// updateLesson: again, the next lesson, or home.
func (b *Board) updateLesson() Choice {
	again, next, home := b.LessonButtons()
	switch {
	case b.Frame.Escape() || control.Pressed(home):
		return GoHome
	case b.Frame.KeyHit(rl.KeySpace) || control.Pressed(again):
		return Again
	case b.Result.HasNext && (b.Frame.Enter() || control.Pressed(next)):
		return NextLesson
	}
	return Stay
}
