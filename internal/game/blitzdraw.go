package game

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// How «Spel» is drawn: the clock, the lives, the level in the title,
// and the screen at the end of a run.

// timeLeft is the share of the clock left, and its colour: blue, then
// yellow, then a beating red.
func (g *Game) timeLeft(now float64) (float64, rl.Color) {
	left := 1.0
	switch {
	case g.answered:
		left = 0
		if !g.blitz.timedOut && g.chosen == g.q.choice {
			left = 1
		}
	case now > g.unlockAt:
		left = max(0, 1-(now-g.unlockAt)/g.timeLimit())
	}
	c := look.Blue // plenty of time: blue; then yellow; then a beating red
	switch {
	case left < 0.25:
		c = look.Wrong
		if !g.answered {
			// it beats in the last part
			c.A = uint8(170 + 85*math.Abs(math.Sin(now*14)))
		}
	case left < 0.5:
		c = look.Star
	}
	return left, c
}

// drawTimeBar (exercise_mac.go) and drawTimeBand (exercise_touch.go)
// draw the clock.

// drawHearts draws the lives from (x, cy) to the right; the one just lost
// swells and fades.
func (g *Game) drawHearts(x, cy, r float32, now float64) float32 {
	b := g.blitz
	for i := 0; i < maxLives; i++ {
		hx := x + r + float32(i)*(2*r+10)
		switch {
		case i < b.lives:
			f := float32(1)
			if i == b.lives-1 && b.lives > 1 {
				f = swell(now-g.juice.gainAt, 0.06)
			}
			material.DrawSugarHeart(hx, cy, r*f, look.Wrong, true)
		case i == b.lives && now-b.lostAt < 0.5:
			// the lost one swells and fades over its empty glass
			material.DrawSugarHeart(hx, cy, r, look.Wrong, false)
			t := float32((now - b.lostAt) / 0.5)
			material.DrawSugar(hx, cy, r*(1+0.8*t), material.SugarKey{Colour: look.Wrong, Filled: true, Heart: true}, rl.NewColor(255, 255, 255, uint8(255*(1-t))))
		default:
			material.DrawSugarHeart(hx, cy, r, look.Wrong, false)
		}
	}
	return maxLives*(2*r+10) - 10
}

// gameOverButtons are the two ways on from the end of a run.
func gameOverButtons() (again, home control.Button) {
	w, h := float32(460), float32(78)
	if look.Touch {
		h = 110
	}
	y := look.ScreenHeight - look.Pad - (h + 16 + h*0.7)
	if look.Touch && look.Portrait() {
		y = look.ScreenHeight * 0.66
	}
	again = control.Button{Rect: rl.NewRectangle((look.ScreenWidth-w)/2, y, w, h), Label: "Ein gong til", Key: "return"}
	home = control.Button{Rect: rl.NewRectangle((look.ScreenWidth-w)/2, y+h+16, w, h*0.7), Label: "Heim", Key: "esc"}
	return
}

func (g *Game) drawGameOver() {
	b := &g.blitz
	again, home := gameOverButtons()
	lines := []string{"Ein gong til?"}
	if !g.juice.record {
		lines = []string{"Godt forsøk!", "Ein gong til?"}
	}
	g.drawBoard("", []boardStat{{fmt.Sprint(b.level + 1), "nivå"}, {fmt.Sprint(b.rights), "rette"}, {fmt.Sprint(g.board.bestRun), "lengste kombo"}},
		func(cx, y float32, now float64) { g.drawCollection(cx, y, 11, b.fresh, now) },
		lines, again.Rect.Y, func() { g.drawEndButtons(again, home, true) })
}

// updateGameOver starts a new run on the first key or tap.
func (g *Game) updateGameOver() {
	again, home := gameOverButtons()
	if look.Seconds()-g.board.at < boardGuard {
		return // not by a tap meant for the last question
	}
	switch {
	case escape() || control.Pressed(home):
		g.Voice.Hush()
		g.Screen = commons.ScreenHome
	case enter() || keyHit(rl.KeySpace) || control.Pressed(again):
		g.startBlitz()
	}
}

// levelTitle is how the level's title is drawn now: its size, larger for a
// moment as a new level is said, and its colour, blue then back to ink.
func (g *Game) levelTitle(size float32, ink rl.Color) (float32, rl.Color) {
	if g.mode != modeBlitz || g.blitz.levelAt == 0 {
		return size, ink
	}
	since := look.Seconds() - g.blitz.levelAt
	if since < 0 || since > 1.2 {
		return size, ink
	}
	// in Knallbra's mood: gold that beats once
	back := float32(math.Max(0, since-0.4) / 0.8)
	gold := look.Mix(moodInk(2, since, 0), ink, back)
	return size * swell(since, moodBeat(2)), gold
}
