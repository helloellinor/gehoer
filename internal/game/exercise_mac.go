//go:build !android && !touch

package game

import (
	"fmt"
	"gehoer/internal/chips"
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/effects"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// editButton is the pencil at the start of the status row in free
// practice: lit, a click on an answer switches it on or off, as a right
// click does.
func (g *Game) editButton() control.Button {
	if g.q.mode != modeFree {
		return control.Button{}
	}
	// the pencil is the row's first
	return control.Button{Rect: chips.PencilRect(g.status.Left,
		g.macStatusMid())}
}

// drawStatus draws the status row, its middle level with the middle of the
// title's capitals.
func (g *Game) drawStatus(now float64) {
	x, cy := g.status.Left, g.macStatusMid()
	// known to the layout tool as it lies before the move
	n := nudges["mac/status"]
	moved("status", rl.NewRectangle(x-n.X, cy-n.Y-24,
		macStatusRight()-x, 48))
	g.chips().DrawRow(&g.status, cy, now)
}

// The exercise screen's parts as the Mac draws them; exercise_touch.go has
// the same functions for the phone, and drawExercise calls them.

// drawExerciseFrame: the back button is drawn with the title
// (EscButton). While the layout is arranged, the flash spot is shown
// with a word as large as the largest.
func (g *Game) drawExerciseFrame(now float64) {
	if !Arranging {
		return
	}
	x, y, _ := g.flashSpot()
	slot := func(p effects.Popup) bool { return p.Slot }
	if !slices.ContainsFunc(g.stage.Popups, slot) {
		faint := look.Muted
		faint.A = 90
		f := g.TitleFont
		const size = layout.PraiseMost
		g.TextIn(f, "Strålande!", x-g.InkLeft(f, "Strålande!", size),
			y-g.CapOffsetIn(f, size), size, faint)
	}
}

// exerciseHead is the exercise's title, where it is written and in which
// lines, and the status row at its right.
type exerciseHead struct {
	headTitle    string
	headX, headY float32
	head         headLines
	status       chips.Row
}

// settleHead places the title of the exercise with its status row and, on
// every screen that has one, the small back button under the title, for the
// frame now to be drawn and the presses of the next.
func (g *Game) settleHead() {
	g.Esc = rl.Rectangle{}
	switch {
	case g.Screen == commons.ScreenExercise:
		// first: the title ends short of it
		g.status = g.chips().LayRow(macStatusRight())
		h := &g.exerciseHead
		h.headTitle = g.exerciseTitle()
		h.headX, h.headY, h.head = g.titlePlace(h.headTitle)
		size := h.head.size
		if len(h.head.lines) > 1 { // as tall as one at full size
			size = layout.MacExerciseTitle
		}
		g.Esc = layout.EscUnder(g.CapHeight(g.TitleFont, size))
	case commons.HeaderOf(g.Screen) == layout.MenuPageHeader,
		// a group's own home is a page as the others
		g.Screen == commons.ScreenHome &&
			(g.HomeGroup >= 0 || g.AtPerformance):
		g.Esc = layout.EscUnder(g.CapHeight(g.TitleFont,
			layout.MacMenuTitle))
	}
}

// lessonTitle is the lesson's title, with its program and number in front.
func (g *Game) lessonTitle() string {
	if g.program < 0 {
		return g.q.lesson.Title
	}
	return fmt.Sprintf("%s %d: %s", g.Programs[g.program].Title,
		g.lessonNo+1, g.q.lesson.Title)
}

// macTitleHigh is the height there is for a title of several lines: one at
// full size, and some of the margin over it.
const macTitleHigh = 50

// titlePlace is where the title is written, and in which lines: up in the
// corner, ending short of the status at the right. Several lines stand about
// the middle of one at full size.
func (g *Game) titlePlace(title string) (x, y float32, h headLines) {
	f := g.TitleFont
	x = look.Margin
	room := look.ScreenWidth - look.Margin - x
	if g.q.mode != modeListen {
		room = g.status.Left - x - look.Pad
	}
	// «Lytt» before the title, listening
	bubble := func(size float32) float32 {
		if g.q.mode != modeListen {
			return 0
		}
		return chips.ListenWidth(&g.Kit, f, size)
	}
	h = g.fitTitle(title, layout.MacExerciseTitle, macTitleHigh,
		func(size float32) float32 { return room - bubble(size) })
	y = layout.MacTitleY(f, h.size, look.TextScale())
	if len(h.lines) > 1 {
		y += (g.CapHeight(f, layout.MacExerciseTitle) -
			g.CapHeight(f, h.size)) / 2
	}
	return x + bubble(h.size), y, h
}

// titleMid is the middle of the title, where a new level's sparks fly
// from.
func (g *Game) titleMid() rl.Vector2 {
	x, y, h := g.titlePlace(g.exerciseTitle())
	return rl.NewVector2(x+h.width(g.TitleFont)/2,
		y+h.size*look.TextScale()/2)
}

// drawExerciseHead draws the title up in the corner, where the back button
// was, and the status at the right.
func (g *Game) drawExerciseHead(now float64) {
	titleFont := g.TitleFont
	left, y, size := g.headX, g.headY, g.head.size
	if g.q.mode == modeListen {
		chips.DrawListen(&g.Kit, look.Margin, y, titleFont, size)
	}
	// the block the layout tool moves: the title, and the room of a line
	// under it
	block := rl.NewRectangle(left, y, g.head.width(titleFont),
		(size+layout.SubtitleSize)*look.TextScale()+layout.TitleGap)
	translated(moved("tittel", block), func() {
		g.head.draw(titleFont, left, y, g.q.levelInk(look.Ink))
		// the back button keeps to the margin, under the bubble
		g.DrawEsc()
	})
	if g.q.mode != modeListen {
		g.drawStatus(now)
	}
}

// scorePlace is where the score stands, how far down the points just won may
// reach under it, and their size: they stand under its box, which is of
// metal from ×2 on.
func (g *Game) scorePlace(now float64) (p chips.ScorePlace,
	foot, size float32) {
	// from the digits, past the edge of the box, and no farther into the
	// strip where words flash than those in small letters leave free
	const under = 35
	p = g.chips().PlaceScore(&g.status, g.macStatusMid(), now)
	return p, p.Box.Y + p.Box.Height + under, 18
}

// feedbackSpot is over the staff, where the flashes are: the piano is
// under it.
func (g *Game) feedbackSpot() (x, y float32) {
	_, fy, _ := g.flashSpot()
	x, _ = g.staffCentre()
	return x, fy - g.CapOffset(26)
}

// drawTimer shows the time left as a bar.
func (g *Game) drawTimer(now float64) { g.drawTimeBar(now) }

// drawTimeBar shows the clock on the Mac, where there is no panel: as the
// bottom edge of the window itself, as on the phone it is the panel's.
func (g *Game) drawTimeBar(now float64) {
	if g.q.mode != modeBlitz {
		return
	}
	left, c := g.q.timeLeft(now)
	const h = 12
	y := look.ScreenHeight - h
	rl.DrawRectangleRec(rl.NewRectangle(0, y, look.ScreenWidth, h),
		look.Shade(look.Background, 0.94))
	if left > 0 {
		w := look.ScreenWidth * float32(left)
		rl.DrawRectangleRec(rl.NewRectangle(0, y, w, h), c)
	}
}

// translated draws what draw draws moved by d (the layout tool's moves).
func translated(d rl.Vector2, draw func()) {
	if d.X == 0 && d.Y == 0 {
		draw()
		return
	}
	rl.DrawRenderBatchActive()
	rl.PushMatrix()
	rl.Translatef(d.X, d.Y, 0)
	draw()
	rl.DrawRenderBatchActive()
	rl.PopMatrix()
}
