//go:build android || touch

package game

import (
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The exercise screen's parts as the phone draws them; exercise_mac.go has
// the same functions for the Mac, and drawExercise calls them.

// drawExerciseFrame draws the panels and the back button. The feedback text
// lies on the answer panel, so the panels come first.
// escButton: the phone has its back button in the header.
func (g *core) escButton() control.Button { return control.Button{} }

func (g *Game) drawExerciseFrame(now float64) {
	l := g.phone()
	round := look.Corners{control.PanelRound, control.PanelRound, control.PanelRound, control.PanelRound}
	look.DrawShape(l.dock, l.dockCorners, material.HeadColour())
	g.drawGoldRim(l.panel, round, now) // a gold question
	look.DrawShape(l.panel, round, look.ButtonFill)

	look.DrawShape(l.head.panel, l.head.corners, material.HeadColour())
	back := backButton
	back.OnPanel = true
	control.Draw(g, back, look.ButtonFill, look.Ink, true)
}

// lessonTitle is the lesson's title; its program and number go on the line
// under it.
func (g *Game) lessonTitle() string { return g.lesson.Title }

// styleLabel names the mode button.
func (g *Game) styleLabel() string { return drill.StyleNames[g.style] }

// drawExerciseHead draws, beside the back button, the title, and under it
// the question and how it goes; the chips at the right. It gives where the
// header's text ends, for the feedback board beside it.
func (g *Game) drawExerciseHead(title, subtitle string, now float64) (textEnd float32) {
	titleFont := g.titleFont
	hd := header(g.mode == modeFree)
	x := hd.titleX
	// the title steps down until it fits: upright, the width of the
	// screen; lying down, the room left of the feedback board and chips
	room := look.ScreenWidth - look.Pad - x
	// in the game the title is the level, and its balls cling to the
	// right end of the title's row, as tall as its capitals
	if look.Portrait() {
		// ink in line with the back button's edge, in every mode;
		// «Lytt»'s bubble starts at the edge itself
		x = hd.back.Rect.X
		if g.mode != modeListen {
			x -= g.inkLeft(titleFont, title, titleSize)
		}
		room = look.ScreenWidth - look.Pad - x
	}
	var pr, pw float32
	if g.mode == modeBlitz {
		pr = g.capHeight(titleFont, titleSize) / 2
		pw = rightPerLevel*3*pr - pr
	}
	if !look.Portrait() {
		// left of the feedback board, which stands left of the chips
		room = g.chipsLeft(hd) - x - 2*look.Pad
	}
	if g.mode == modeListen {
		// «Lytt» as a bubble before the title
		bw := g.listenBubble(x, hd.titleY+titleSize*look.TextScale()/2-titleSize*look.TextScale()/2, titleFont, titleSize)
		x += bw
		room -= bw
	}
	size := float32(titleSize)
	for size > 16 && g.widthIn(titleFont, title, size) > room-pw-look.Pad {
		size--
	}
	{
		// a new level swells from the middle of its line, blue for a moment
		ls, ink := g.levelTitle(size, look.Ink)
		tw := g.widthIn(titleFont, title, size)
		cy := hd.titleY + titleSize*look.TextScale()/2
		g.blitz.titleMid = rl.NewVector2(x+tw/2, cy)
		g.textIn(titleFont, title, x-(g.widthIn(titleFont, title, ls)-tw)/2, cy-ls*look.TextScale()/2, ls, ink)
	}
	if g.mode == modeBlitz {
		cy := hd.titleY + g.capOffsetIn(titleFont, titleSize) + pr
		g.drawLevelPips(x+room-pw, cy, pr)
	}

	switch {
	case g.mode == modeBlitz:
		subtitle = "" // the level is the title
	case g.mode == modeListen:
	case g.mode == modeReview:
		// the cards of the session are balls, not words
	}
	g.text(subtitle, x, hd.titleY+titleSize*look.TextScale()+titleGap, subSize, look.Muted)
	headerSub = subtitle

	if g.mode != modeListen {
		star := g.starChipRect(hd.stars)
		g.drawStarChip(hd.stars)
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
	return hd.titleX + max(g.widthIn(titleFont, title, size), g.textWidth(subtitle, subSize))
}

// feedbackSpot is where the feedback goes. Where the layout gives it a board
// of its own, the board floats in the header from the end of its text to
// the chips, and is drawn here.
func (g *Game) feedbackSpot(textEnd float32) (x, y float32) {
	l := g.phone()
	if !l.feedOwn || !(g.answered || g.mode == modeListen || g.minorKey) {
		return l.feedbackX, l.feedbackY
	}
	hd := header(g.mode == modeFree)
	right := g.starChipRect(hd.stars).X - look.Pad
	if g.mode != modeListen {
		right = g.chipsLeft(hd) - look.Pad
	}
	w := max(520, right-(textEnd+look.Pad))
	board := rl.NewRectangle(right-w, hd.back.Rect.Y, w, hd.back.Rect.Height)
	material.DrawPuffy(board, look.Corners{look.Small, look.Small, look.Small, look.Small}, look.KeyFill, false)
	return board.X + board.Width/2, board.Y + (board.Height-(feedSize+lineSize)*look.TextScale()-lineGap)/2
}

// drawTimer shows the time left as a band round the answer panel.
func (g *Game) drawTimer(now float64) {
	g.drawTimeBand(g.phone().panel, look.Corners{control.PanelRound, control.PanelRound, control.PanelRound, control.PanelRound}, now)
}

// chipsLeft is the left edge of the chips at the right of the header: the
// stars and the score, then the hearts in the game or the progress in a
// session.
func (g *Game) chipsLeft(hd headerLayout) float32 {
	score := g.scoreChipRect(g.starChipRect(hd.stars))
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
	hd := header(true)
	t := g.tallyChipRect(hd)
	r := rl.NewRectangle(t.X-look.Pad-t.Height, t.Y, t.Height, t.Height)
	if look.Portrait() {
		// upright the row of chips is full up to the camera hole: at the
		// right end of the title's rows, under the stars
		ts := look.TextScale()
		mid := hd.titleY + (titleSize*ts+titleGap+subSize*ts)/2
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
