//go:build android || touch

package game

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/effects"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/run"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The exercise screen's parts as the phone draws them; exercise_mac.go has
// the same functions for the Mac, and drawExercise calls them.

// exerciseHead is the exercise's title; the header has its place
// (titlePlace).
type exerciseHead struct{ headTitle string }

// settleHead sets the title for the frame now to be drawn.
func (g *Game) settleHead() {
	if g.Screen == commons.ScreenExercise {
		g.headTitle = g.exerciseTitle()
	}
}

// drawExerciseFrame draws the panels and the back button. The feedback text
// lies on the answer panel, so the panels come first.
func (g *Game) drawExerciseFrame(now float64) {
	l := g.phoneLayoutNow()
	round := look.Corners{control.PanelRound, control.PanelRound, control.PanelRound, control.PanelRound}
	look.DrawShape(l.Dock, l.DockCorners, material.HeadColour())
	look.DrawShape(l.Panel, round, look.ButtonFill)

	look.DrawShape(l.Head.Panel, l.Head.Corners, material.HeadColour())
	control.Draw(g, g.BackButton(), look.ButtonFill, look.Ink, true)
}

// lessonTitle is the lesson's title; its program and number go on the line
// under it.
func (g *Game) lessonTitle() string { return g.lesson.Title }

// styleLabel names the mode button.
func (g *Game) styleLabel() string { return drill.StyleNames[g.style] }

// titlePlace is where the title is written: from x, its middle level at
// mid, at size. In listening «Lytt» stands before it, from bubbleX; in
// the game the level's balls stand after it, from pipsX, of radius pipR.
type titlePlace struct {
	x, mid, size float32
	bubbleX      float32
	pipsX, pipR  float32
}

// titlePlace lays the title out in the header hd.
func (g *Game) titlePlace(title string, hd layout.Header) titlePlace {
	titleFont := g.TitleFont
	x := hd.TitleX
	// the title steps down until it fits: upright, the width of the
	// screen; lying down, the room left of the feedback board and chips
	room := look.ScreenWidth - look.Pad - x
	// in the game the title is the level, and its balls cling to the
	// right end of the title's row, as tall as its capitals
	if look.Portrait() {
		// ink in line with the back button's edge, in every mode;
		// «Lytt»'s bubble starts at the edge itself
		x = hd.Back.Rect.X
		if g.mode != modeListen {
			x -= g.InkLeft(titleFont, title, layout.TitleSize)
		}
		room = look.ScreenWidth - look.Pad - x
	}
	var pr, pw float32
	if g.mode == modeBlitz {
		pr = g.CapHeight(titleFont, layout.TitleSize) / 2
		pw = run.RightPerLevel*3*pr - pr
	}
	if !look.Portrait() {
		// left of the feedback board, which stands left of the chips
		room = g.chipsLeft(hd) - x - 2*look.Pad
	}
	bubbleX := x
	if g.mode == modeListen {
		bw := g.listenBubbleWidth(titleFont, layout.TitleSize)
		x += bw
		room -= bw
	}
	size := float32(layout.TitleSize)
	for size > 16 && g.WidthIn(titleFont, title, size) > room-pw-look.Pad {
		size--
	}
	return titlePlace{x: x,
		mid:  hd.TitleY + layout.TitleSize*look.TextScale()/2,
		size: size, bubbleX: bubbleX, pipsX: x + room - pw, pipR: pr}
}

// titleMid is the middle of the title, where a new level's sparks fly
// from.
func (g *Game) titleMid() rl.Vector2 {
	title := g.exerciseTitle()
	p := g.titlePlace(title, g.headerNow(g.mode == modeFree))
	return rl.NewVector2(p.x+g.WidthIn(g.TitleFont, title, p.size)/2, p.mid)
}

// drawExerciseHead draws the title beside the back button, and the chips
// at the right.
func (g *Game) drawExerciseHead(now float64) {
	titleFont, title := g.TitleFont, g.headTitle
	hd := g.headerNow(g.mode == modeFree)
	p := g.titlePlace(title, hd)
	if g.mode == modeListen {
		// «Lytt» as a bubble before the title
		g.listenBubble(p.bubbleX, hd.TitleY, titleFont, layout.TitleSize)
	}
	// a new level swells from the middle of its line, blue for a moment
	ls, ink := g.levelTitle(p.size, look.Ink)
	tw := g.WidthIn(titleFont, title, p.size)
	g.TextIn(titleFont, title,
		p.x-(g.WidthIn(titleFont, title, ls)-tw)/2,
		p.mid-ls*look.TextScale()/2, ls, ink)
	if g.mode == modeBlitz {
		cy := hd.TitleY + p.pipR +
			g.CapOffsetIn(titleFont, layout.TitleSize)
		g.drawLevelPips(p.pipsX, cy, p.pipR)
	}

	if g.mode != modeListen {
		star := g.starChipRect(hd.Stars)
		g.drawStarChip(hd.Stars)
		g.drawScoreChip(star, now)
		if g.mode == modeBlitz {
			g.drawHeartsChip(g.scoreChipRect(star), now)
		}
		if g.mode == modeReview || (g.mode != modeBlitz && g.lesson.Questions > 0) {
			g.drawProgressChip(hd)
		}
		if g.mode == modeFree {
			g.drawTallyChip(hd)
			g.drawEditButton()
		}
	}
}

// feedbackSpot is where the feedback goes: over the staff.
func (g *Game) feedbackSpot() (x, y float32) {
	l := g.phoneLayoutNow()
	return l.FeedbackX, l.FeedbackY
}

// drawTimer shows the time left as a band round the answer panel.
func (g *Game) drawTimer(now float64) {
	const r = control.PanelRound
	g.drawTimeBand(g.phoneLayoutNow().Panel, look.Corners{r, r, r, r}, now)
}

// drawTimeBand shows the clock as the bottom edge of the answer panel.
func (g *Game) drawTimeBand(panel rl.Rectangle, c look.Corners,
	now float64) {
	if g.mode != modeBlitz {
		return
	}
	left, col := g.timeLeft(now)
	track := look.Shade(look.ButtonFill, 0.92)
	if effects.DrawBand(panel, c, 12, float32(left), track, col) {
		return
	}
	look.DrawBand(panel, c, 12, 1, track)
	look.DrawBand(panel, c, 12, float32(left), col)
}

// drawStarChip shows the number of stars on a chip in the header.
func (g *Game) drawStarChip(b control.Button) {
	count := fmt.Sprint(g.Progress.Stars)
	const size, r = 30, 18
	w := g.WidthIn(g.DigitFont, count, size) + 2*r + 12
	b.Rect = g.starChipRect(b)
	// the chip swells when a won star lands in it
	f := effects.Swell(look.Seconds()-g.juice.starLandAt, 0.16)
	chip := control.Button{Rect: effects.Grow(b.Rect, f),
		Corners: b.Corners, OnPanel: true}
	control.Draw(g, chip, look.ButtonFill, look.Ink, false)
	// centred in the part of the box inside its corner curves: a large
	// corner on one side takes room there, so the content moves away
	// from it; how far each curve reaches in at mid-height of the corner
	inL := max(b.Corners[0], b.Corners[3]) * (1 - 0.7071)
	inR := max(b.Corners[1], b.Corners[2]) * (1 - 0.7071)
	x := b.Rect.X + inL + (b.Rect.Width-inL-inR-w)/2
	cy := b.Rect.Y + b.Rect.Height/2
	material.DrawStarOf(x+r, cy, r, g.Progress.Stars)
	g.Digits(count, x+2*r+12, cy-size*look.TextScale()/2, size,
		look.Ink)
}

// heartsChipRect is the box for the lives in the phone's header, left of
// the score.
func (g *Game) heartsChipRect(score rl.Rectangle) rl.Rectangle {
	const r = 15
	w := float32(run.MaxLives*(2*r+10)-10) + 2*18
	if look.Portrait() {
		// upright, beside the back button, away from the camera hole
		back := g.headerNow(false).Back.Rect
		return rl.NewRectangle(back.X+back.Width+look.Pad, score.Y,
			w, score.Height)
	}
	return rl.NewRectangle(score.X-look.Pad-w, score.Y, w, score.Height)
}

func (g *Game) drawHeartsChip(score rl.Rectangle, now float64) {
	r := g.heartsChipRect(score)
	const s = look.Small
	material.DrawPuffy(r, look.Corners{s, s, s, s}, look.KeyFill, false)
	g.drawHearts(r.X+18, r.Y+r.Height/2, 15, now)
}

// chipsLeft is the left edge of the chips at the right of the header: the
// stars and the score, then the hearts in the game or the progress in a
// session.
func (g *Game) chipsLeft(hd layout.Header) float32 {
	score := g.scoreChipRect(g.starChipRect(hd.Stars))
	switch {
	case g.mode == modeBlitz:
		return g.heartsChipRect(score).X
	case g.mode == modeReview || g.lesson.Questions > 0:
		return g.progressChipRect(hd).X
	case g.mode == modeFree && look.Portrait():
		return g.tallyChipRect(hd).X
	case g.mode == modeFree:
		return g.editButton().Rect.X
	}
	return score.X
}

// editButton stands left of the tally in free practice: lit, a tap on an
// answer switches it on or off instead of answering, as a right click
// does on the Mac.
func (g *Game) editButton() control.Button {
	if g.mode != modeFree {
		return control.Button{}
	}
	hd := g.headerNow(true)
	t := g.tallyChipRect(hd)
	r := rl.NewRectangle(t.X-look.Pad-t.Height, t.Y, t.Height, t.Height)
	if look.Portrait() {
		// upright the row of chips is full up to the camera hole: at the
		// right end of the title's rows, under the stars
		ts := look.TextScale()
		mid := hd.TitleY + ((layout.TitleSize+layout.SubtitleSize)*ts+
			layout.TitleGap)/2
		r.X, r.Y = look.ScreenWidth-look.Pad-r.Width, mid-r.Height/2
	}
	const s = look.Small
	return control.Button{Rect: r, Corners: look.Corners{s, s, s, s}, OnPanel: true}
}

// drawEditButton draws the edit button: a pencil, blue while editing.
func (g *Game) drawEditButton() {
	b := g.editButton()
	fill, ink := look.KeyFill, look.Ink
	if g.editing {
		fill, ink = look.Blue, look.White
	}
	down := control.Held(b)
	material.DrawPuffy(b.Rect, b.Corners, fill, down)
	if down {
		b.Rect.Y += material.Sink
	}
	r := b.Rect
	drawPencil(r.X+r.Width/2, r.Y+r.Height/2, r.Height*0.5, ink)
}
