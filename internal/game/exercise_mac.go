//go:build !android && !touch

package game

import (
	"fmt"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// editButton is the pencil at the start of the status row in free
// practice: lit, a click on an answer switches it on or off, as a right
// click does. In a browser the right click may bring up its menu all the
// same (web/index.js). Where it was last drawn (drawMacStatus).
func (g *Game) editButton() control.Button {
	if g.mode != modeFree {
		return control.Button{}
	}
	return control.Button{Rect: macEditRect}
}

// The exercise screen's parts as the Mac draws them; exercise_touch.go has
// the same functions for the phone, and drawExercise calls them.

// drawExerciseFrame: the back button is drawn with the title (escButton). While the
// layout is arranged, the buttons follow what is dragged, and the flash
// spot is shown with a word as large as the largest.
func (g *Game) drawExerciseFrame(now float64) {
	if !Arranging {
		return
	}
	g.buttons = g.choiceButtons()
	x, y, _ := g.flashSpot()
	if !slices.ContainsFunc(g.juice.pops, func(p popup) bool { return p.slot }) {
		faint := look.Muted
		faint.A = 90
		g.TextIn(g.TitleFont, "Strålande!", x-g.InkLeft(g.TitleFont, "Strålande!", 56), y-g.CapOffsetIn(g.TitleFont, 56), 56, faint)
	}
}

// escButton is the small back button under the title, at its left edge,
// with its key, esc, in its corner, as the other buttons show theirs: not
// everyone knows Escape goes back. drawExerciseHead places it.
func (g *core) escButton() control.Button {
	return control.Button{Rect: g.escRect, Label: "‹", Key: "esc"}
}

// lessonTitle is the lesson's title, with its program and number in front.
func (g *Game) lessonTitle() string {
	if g.program < 0 {
		return g.lesson.Title
	}
	return fmt.Sprintf("%s %d: %s", g.programs[g.program].Title, g.lessonNo+1, g.lesson.Title)
}

// styleLabel names the mode button.
func (g *Game) styleLabel() string { return drill.StyleNames[g.style] } // a press goes on to the next

// drawExerciseHead draws the title up in the corner, where the back button
// was, stepping down until it ends short of the status at the right; and
// the status. The Mac has no feedback board, so the text's end is not used.
func (g *Game) drawExerciseHead(title, subtitle string, now float64) (textEnd float32) {
	titleFont := g.TitleFont
	left := float32(look.Margin)
	room := look.ScreenWidth - look.Margin - left
	if g.mode != modeListen {
		room = g.macStatusLeft() - left - look.Pad
	}
	bubble := func(size float32) float32 { // «Lytt» before the title, listening
		if g.mode != modeListen {
			return 0
		}
		return g.listenBubbleWidth(titleFont, size)
	}
	size := float32(macExerciseTitle)
	for size > 20 && bubble(size)+g.WidthIn(titleFont, title, size) > room {
		size--
	}
	y := macTitleY(titleFont, size)
	if g.mode == modeListen {
		g.listenBubble(left, y, titleFont, size)
	}
	escX := left // the back button keeps to the margin, under the bubble
	left += bubble(size)
	block := rl.NewRectangle(left, y, max(g.WidthIn(titleFont, title, size), g.TextWidth(subtitle, 20)), size*look.TextScale()+8+20*look.TextScale())
	translated(moved("tittel", block), func() {
		ls, ink := g.levelTitle(size, look.Ink)
		tw := g.WidthIn(titleFont, title, size)
		g.blitz.titleMid = rl.NewVector2(left+tw/2, y+size*look.TextScale()/2)
		g.TextIn(titleFont, title, left-(g.WidthIn(titleFont, title, ls)-tw)/2, y+(size-ls)*look.TextScale()/2, ls, ink)
		g.Text(subtitle, left, y+size*look.TextScale()+8, 20, look.Muted)
		// the back button escGap under the last ink: the title's
		// capitals, or the line under it when there is one
		under := look.Margin + g.CapHeight(titleFont, size)
		if subtitle != "" {
			sy := y + size*look.TextScale() + 8
			under = sy + g.CapOffsetIn(g.TextFont, 20) +
				g.CapHeight(g.TextFont, 20)
		}
		g.drawEscUnder(escX, under+escGap)
	})
	if g.mode != modeListen {
		g.drawMacStatus(now)
	}
	return 0
}

// feedbackSpot is over the staff, where the flashes are: the piano is
// under it.
func (g *Game) feedbackSpot(float32) (x, y float32) {
	_, fy, _ := g.flashSpot()
	x, _ = g.staffCentre()
	return x, fy - g.CapOffset(26)
}

// drawTimer shows the time left as a bar.
func (g *Game) drawTimer(now float64) { g.drawTimeBar(now) }
