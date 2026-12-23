package scoreboard

import (
	"fmt"

	"gehoer/internal/control"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The board at the end of gjentaking, and of the Vekeprøve that may
// begin it.

// Played reports whether the end of gjentaking has a board to show: when
// a session was played, and not when there was nothing to play.
func (b *Board) Played() bool { return b.Result.Total > 0 }

// drawReview draws the cards right, the longest combo and the cards
// still due, and the session's answers as balls.
func (b *Board) drawReview(now float64) {
	r := &b.Result
	due := b.due()
	heading, stats := "", []stat{
		{fmt.Sprintf("%d/%d", r.Right, r.Total), "rette"},
		{fmt.Sprint(r.BestCombo), "lengste kombo"},
		{fmt.Sprint(due), "kort att"},
	}
	if t := r.Test; t != nil {
		// Vekeprøve: no combo, as nothing was told; last week's instead
		heading, stats[1] = "Vekeprøve", stat{"–", "førre veke"}
		if t.HadLast {
			stats[1].n = fmt.Sprintf("%d/%d", t.Last.Right,
				t.Last.Total)
		}
	}
	l := b.Layout()
	b.drawBox(l, heading, stats, now)
	b.drawAnswerBalls(b.answersLeft(), l.BallsY+ballR)
	b.drawRank(l, now)

	again, home := EndButtons()
	switch {
	case r.Test == nil:
		b.drawEndButtons(again, home, due > 0)
	case due == 0:
		// nothing more to do: the answers large
		again.Label = "Sjå svara"
		b.drawEndButtons(again, home, true)
	default:
		// the lesson board's three: on to the cards large, and under it
		// the answers and home
		again, answers, home := b.LessonButtons()
		again.Label, answers.Label = "Vidare til korta", "Sjå svara"
		answers.Key = "" // Enter is the large one's
		answers.Size = 24
		if look.Touch {
			answers.Corners = panelCorners
		}
		b.drawEndButtons(again, home, true)
		control.Draw(b, answers, look.ButtonFill, look.Ink, true)
	}
}

// updateReview goes home, on to the next cards if any are due, or to the
// answers of the Vekeprøve.
func (b *Board) updateReview() Choice {
	again, home := EndButtons()
	due := b.due() > 0
	if b.Result.Test != nil {
		// its answers, all, or the one of a ball tapped
		answers := again // with no cards due, the large one
		if due {
			again, answers, home = b.LessonButtons()
		}
		if control.Pressed(answers) || !due && b.Frame.Enter() {
			b.Lit = -1
			return SeeAnswers
		}
		for i, ball := range b.BallButtons() {
			if control.Pressed(ball) {
				b.Lit = i
				return SeeAnswers
			}
		}
	}
	switch {
	case b.Frame.Escape() || control.Pressed(home):
		return GoHome
	case (b.Frame.Enter() || b.Frame.KeyHit(rl.KeySpace) ||
		control.Pressed(again)) && due:
		return Again
	}
	return Stay
}
