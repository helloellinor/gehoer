//go:build !android && !touch

package game

import (
	"fmt"
	"gehoer/internal/chips"
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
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
	if g.mode != modeFree {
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
		g.TextIn(f, "Strålande!", x-g.InkLeft(f, "Strålande!", 56),
			y-g.CapOffsetIn(f, 56), 56, faint)
	}
}

// exerciseHead is the exercise's title, where and how large it is written,
// and the status row at its right.
type exerciseHead struct {
	headTitle              string
	headX, headY, headSize float32
	status                 chips.Row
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
		h.headX, h.headY, h.headSize = g.titlePlace(h.headTitle)
		g.Esc = layout.EscUnder(g.CapHeight(g.TitleFont, h.headSize))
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
		return g.lesson.Title
	}
	return fmt.Sprintf("%s %d: %s", g.Programs[g.program].Title,
		g.lessonNo+1, g.lesson.Title)
}

// styleLabel names the mode button; a press goes on to the next.
func (g *Game) styleLabel() string { return drill.StyleNames[g.style] }

// titlePlace is where the title is written, and how large: up in the
// corner, stepping down until it ends short of the status at the right.
func (g *Game) titlePlace(title string) (x, y, size float32) {
	f := g.TitleFont
	x = look.Margin
	room := look.ScreenWidth - look.Margin - x
	if g.mode != modeListen {
		room = g.status.Left - x - look.Pad
	}
	// «Lytt» before the title, listening
	bubble := func(size float32) float32 {
		if g.mode != modeListen {
			return 0
		}
		return chips.ListenWidth(&g.Kit, f, size)
	}
	size = layout.MacExerciseTitle
	for size > 20 && bubble(size)+g.WidthIn(f, title, size) > room {
		size--
	}
	y = layout.MacTitleY(f, size, look.TextScale())
	return x + bubble(size), y, size
}

// titleMid is the middle of the title, where a new level's sparks fly
// from.
func (g *Game) titleMid() rl.Vector2 {
	title := g.exerciseTitle()
	x, y, size := g.titlePlace(title)
	return rl.NewVector2(x+g.WidthIn(g.TitleFont, title, size)/2,
		y+size*look.TextScale()/2)
}

// drawExerciseHead draws the title up in the corner, where the back button
// was, and the status at the right.
func (g *Game) drawExerciseHead(now float64) {
	titleFont := g.TitleFont
	title, left, y, size := g.headTitle, g.headX, g.headY, g.headSize
	if g.mode == modeListen {
		chips.DrawListen(&g.Kit, look.Margin, y, titleFont, size)
	}
	// the block the layout tool moves: the title, and the room of a line
	// under it
	block := rl.NewRectangle(left, y, g.WidthIn(titleFont, title, size),
		(size+layout.SubtitleSize)*look.TextScale()+layout.TitleGap)
	translated(moved("tittel", block), func() {
		ls, ink := g.levelTitle(size, look.Ink)
		tw := g.WidthIn(titleFont, title, size)
		g.TextIn(titleFont, title,
			left-(g.WidthIn(titleFont, title, ls)-tw)/2,
			y+(size-ls)*look.TextScale()/2, ls, ink)
		// the back button keeps to the margin, under the bubble
		g.DrawEsc()
	})
	if g.mode != modeListen {
		g.drawStatus(now)
	}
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
	if g.mode != modeBlitz {
		return
	}
	left, c := g.timeLeft(now)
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
