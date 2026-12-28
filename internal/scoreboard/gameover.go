package scoreboard

import (
	"fmt"
	"math"
	"slices"

	"gehoer/internal/control"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The board at the end of «Spel», the game with lives.

// Game is how far a run of the game came.
type Game struct {
	Level int // the level reached, from 1
	Right int // the right answers
	// Pips are the balls filled on that level, of run.PipsPerLevel.
	Pips int
	// Before is the best level before this run, from 1; 0 for none.
	Before int
	// Collected are the intervals the game has brought in all runs, and
	// Fresh those that came in this one.
	Collected, Fresh []int
}

// EndButtons are the two ways on from the end of a run, where every
// board has them: the main one large, home under it.
func EndButtons() (again, home control.Button) {
	w, h := float32(460), float32(78)
	if look.Touch {
		h = 110
	}
	x := (look.ScreenWidth - w) / 2
	y := look.ScreenHeight - look.Pad - (h + 16 + h*0.7)
	if look.Touch && look.Portrait() {
		y = look.ScreenHeight * 0.66
	}
	again = control.Button{Rect: rl.NewRectangle(x, y, w, h),
		Label: "Ein gong til", Key: "return"}
	home = control.Button{Rect: rl.NewRectangle(x, y+h+16, w, h*0.7),
		Label: "Heim", Key: "esc"}
	return
}

// drawGameOver draws the level, the right answers and the longest combo,
// and the intervals collected as balls.
func (b *Board) drawGameOver(now float64) {
	if Shown != DesignNow {
		b.drawRound(now)
		return
	}
	r := &b.Result
	l := b.Layout()
	b.drawBox(l, "", []stat{
		{fmt.Sprint(r.Game.Level), "nivå"},
		{fmt.Sprint(r.Game.Right), "rette"},
		{fmt.Sprint(r.BestCombo), "lengste kombo"},
	}, now)
	drawCollected(look.ScreenWidth/2, l.BallsY+ballR, &r.Game, now)
	b.drawRank(l, now)
	again, home := EndButtons()
	b.drawEndButtons(again, home, true)
}

// drawCollected draws the twelve intervals as balls, their middle at
// (cx, cy): lit for those the game has brought so far, and beating for
// those that came in this run.
func drawCollected(cx, cy float32, g *Game, now float64) {
	r := float32(ballR)
	gap := r * 1.2
	x := cx - (12*2*r+11*gap)/2 + r
	for s := range 12 {
		px := x + float32(s)*(2*r+gap)
		switch {
		case slices.Contains(g.Fresh, s):
			k := 1 + 0.25*float32(math.Abs(math.Sin(now*5)))
			material.DrawSugarBall(px, cy, r*k, look.Star, true)
		case slices.Contains(g.Collected, s):
			material.DrawSugarBall(px, cy, r, look.Right, true)
		default:
			material.DrawSugarBall(px, cy, r, look.Faint, false)
		}
	}
}

// updateGameOver starts a new run on the first key or tap.
func (b *Board) updateGameOver() Choice {
	again, home := EndButtons()
	switch {
	case b.Frame.Escape() || control.Pressed(home):
		return GoHome
	case b.Frame.Enter() || b.Frame.KeyHit(rl.KeySpace) ||
		control.Pressed(again):
		return Again
	}
	return Stay
}
