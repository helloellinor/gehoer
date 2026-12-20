package game

import (
	"fmt"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/kit"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The lesson list and the settings page are one pattern: rows of the same
// shape, a label on the left and a control at the right end, «Lytt» on a
// lesson and the value on a setting, of the same size. On the Mac the rows
// stand inside the margin, from the same height down; on a phone they fill
// the room under the header.
// under the title, its line and the back button; the list scrolls
const macRowTop, macRowH = 202, 44

// macRowStep is a major third over a row: 55.4
const macRowStep = macRowH * look.MajorThird

// menuRowH is the height of every row in a menu list with fingers: the
// lessons and the settings alike. The list scrolls when they do not fit.
const menuRowH = control.ControlH * look.Semitone // a half step over a control: 105.9

// rowCorners are a menu row's corners.
func rowCorners(r rl.Rectangle) look.Corners {
	if look.Touch {
		return look.ScreenCornersOr(r, control.PanelRound)
	}
	return material.RoundCorners(r, 0.3)
}

// controlSize is the text size in a row's control.
func controlSize() float32 {
	if look.Touch {
		return 22
	}
	return 18
}

// rowControl is the control at the right end of a menu row: the same gap
// all round to the row's edge, as wide as the widest word it can hold.
func rowControl(row rl.Rectangle) (rl.Rectangle, look.Corners) {
	w := float32(0)
	for _, v := range []string{"Lytt", "Nynorsk", "Bokmål", "På", "Av"} {
		w = max(w, kit.MeasureText(v, controlSize()))
	}
	w += 2 * controlSize()
	in := min(14, row.Height*0.18)
	r := rl.NewRectangle(row.X+row.Width-in-w, row.Y+in, w, row.Height-2*in)
	c := rowCorners(row) // concentric with the row's
	for k := range c {
		c[k] = max(look.Small/2, c[k]-in)
	}
	return r, c
}

// listenButton is the «Lytt» button at the right end of a lesson row.
func listenButton(row control.Button) control.Button {
	r, c := rowControl(row.Rect)
	return control.Button{Rect: r, Label: "Lytt", Corners: c, Size: controlSize()}
}

func (g *Game) lessonRows() []control.Button {
	return g.lessonRowsAt(g.List.Off())
}

// pageRow is a row of a lesson list: a lesson (program p, number n),
// or free practice (p = -1).
type pageRow struct{ p, n int }

// pageRows are the open program's lessons; free practice is never a
// row here: it is a card on the group's home.
func (g *Game) pageRows() []pageRow {
	var rows []pageRow
	for n := range g.Programs[g.program].Lessons {
		rows = append(rows, pageRow{p: g.program, n: n})
	}
	return rows
}

// pageTitle is the list's title: the program's heading in its group,
// or the group's title.
func (g *Game) pageTitle() string {
	gr := g.Groups[g.Group]
	for j, p := range gr.Programs {
		// a group of one program: the list bears the group's name
		if p == g.program && len(gr.Programs) > 1 {
			return gr.Headings[j]
		}
	}
	return gr.Title
}

// lessonRowsAt lays out the lesson rows pushed up by off. With fingers
// they are big tiles of one fixed height, as the settings' rows, in one
// column upright and five to a column lying down; the list scrolls
// (scroll.go).
func (g *Game) lessonRowsAt(off float32) []control.Button {
	rows := g.pageRows()
	var out []control.Button
	add := func(x, y, w, h float32, r pageRow) {
		label := "Fri øving"
		if r.p >= 0 {
			label = g.Programs[r.p].Lessons[r.n].Title
		}
		rect := rl.NewRectangle(x, y, w, h)
		out = append(out, control.Button{Rect: rect, Label: label})
	}
	if look.Touch {
		top, gap := menuTop()-off, float32(look.Pad)
		n := len(rows)
		perCol := 5
		if look.Portrait() {
			perCol = n
		}
		cols := (n + perCol - 1) / perCol
		area := menuArea()
		w := (area.Width - float32(cols-1)*gap) / float32(cols)
		h := float32(menuRowH)
		for i, r := range rows {
			c, k := float32(i/perCol), float32(i%perCol)
			add(area.X+c*(w+gap), top+k*(h+gap), w, h, r)
		}
		return out
	}
	for i, r := range rows {
		y := macRowTop - off + float32(i)*macRowStep
		add(look.Margin, y, look.ScreenWidth-2*look.Margin, macRowH, r)
	}
	return out
}

func (g *Game) drawProgram() {
	page := g.pageTitle()
	if look.Touch {
		// the header last, over what has scrolled up under it
		defer g.drawMenuHeader(page, "", true)
		defer coverAboveList()
	} else {
		// the explanation under the title, flush with it, as the question
		// stands under the title of an exercise
		// the title last, over what has scrolled up under it
		defer g.drawEscUnder(look.Margin, macMenuEscY(g.TitleFont))
		ty := macTitleY(g.TitleFont, macMenuTitle)
		defer g.Title(page, look.Margin, ty, macMenuTitle, look.Ink)
		defer coverAboveList()
	}

	rows := g.lessonRows()
	titleSize := float32(20)
	for titleSize > 13 {
		fits := true
		for _, b := range rows {
			if g.TextWidth(b.Label, titleSize) > listenButton(b).Rect.X-(b.Rect.X+60)-16 {
				fits = false
			}
		}
		if fits {
			break
		}
		titleSize--
	}
	pr := g.pageRows()
	for k, b := range rows {
		r := pr[k]
		if r.p < 0 {
			g.drawFreeRow(b, titleSize)
			continue
		}
		p, i := g.Programs[r.p], r.n
		open := g.lessonOpen(r.p, i)
		fill := look.ButtonFill
		over := open && control.Hovered(b) && !control.Hovered(listenButton(b)) &&
			!g.List.Scrolling()
		if over {
			fill = look.HoverFill
		}
		down := over && control.Held(b)
		lc := rowCorners(b.Rect)
		if open {
			material.DrawPuffy(b.Rect, lc, fill, down)
		} else {
			// not yet open: flat and faint, as an empty gjentaking card
			look.DrawShape(b.Rect, lc, look.OffFill)
		}
		if down {
			b.Rect.Y += material.Sink // what stands on the row goes down with it
		}
		ink, muted := look.Ink, look.Muted
		if !open {
			ink, muted = look.Faint, look.Faint
		}
		if look.Touch {
			// number and title, and under them how it went
			// the two lines as one block on the row's middle, from the
			// title's capitals to the status line's baseline
			top := g.CapOffsetIn(g.TextFont, 20)
			bottom := 34 + g.CapOffsetIn(g.TextFont, 16) + g.CapHeight(g.TextFont, 16)
			// the stack of cards reaches a little below the digits
			k := g.questionGlyphK(16)
			bottom += (19*k-g.CapHeight(g.TextFont, 16))/2 + 1.5*k
			y := b.Rect.Y + b.Rect.Height/2 - (top+bottom)/2
			// the number alone on the row's middle
			mid := b.Rect.Y + b.Rect.Height/2 - g.CapOffsetIn(g.TextFont, 20) - g.CapHeight(g.TextFont, 20)/2
			g.Text(fmt.Sprintf("%d", i+1), b.Rect.X+18, mid, 20, muted)
			g.Text(b.Label, b.Rect.X+60, y+(20-titleSize)*look.TextScale()/2, titleSize, ink)
			cy := y + 34 + g.CapOffsetIn(g.TextFont, 16) + g.CapHeight(g.TextFont, 16)/2
			g.lessonFacts(p.ID, i, b.Rect.X+60, cy, 16, true)
			control.Draw(g, listenButton(b), look.Background, look.Ink, false)
			continue
		}
		// the Mac: number and title on the left, how it went on the right,
		// their capitals on the row's middle
		capMid := g.CapOffsetIn(g.TextFont, 20) +
			g.CapHeight(g.TextFont, 20)/2
		y := b.Rect.Y + b.Rect.Height/2 - capMid
		g.Text(fmt.Sprintf("%d", i+1), b.Rect.X+18, y, 20, muted)
		g.Text(b.Label, b.Rect.X+60, y+(20-titleSize)*look.TextScale()/2, titleSize, ink)
		cy := y + g.CapOffsetIn(g.TextFont, 20) + g.CapHeight(g.TextFont, 20)/2
		// what a lesson is and how it went, laid from the right: its
		// cards against the listen button, every row's in one column, and
		// the score, once tried, in a column to the left of them
		cardsX := listenButton(b).Rect.X - 16 - g.questionGlyphW(20) - g.WidthIn(g.DigitFont, "00", 20)
		var questions int
		if i < len(p.Lessons) {
			questions = p.Lessons[i].Questions
		}
		g.questionCount(questions, cardsX, cy, 20)
		if best, tried := g.Progress.BestScore(p.ID, i); tried {
			r := g.CapHeight(g.TextFont, 20) * 0.6
			sx := cardsX - 20 - (2*r + 8 + g.WidthIn(g.DigitFont, "100%", 20))
			c := look.Wrong
			if best >= drill.PassPercent {
				c = look.Right
			}
			material.DrawSugarBall(sx+r, cy, r, c, true)
			g.Digits(fmt.Sprintf("%d%%", best), sx+2*r+8, g.digitsTop(cy, 20), 20, c)
		}
		lb := listenButton(b)
		lfill := look.Background
		if control.Hovered(lb) {
			lfill = rl.White
			if look.Dark {
				lfill = look.HoverOf(look.Background) // its ink is pale in the dark
			}
		}
		control.Draw(g, lb, lfill, look.Ink, false)
	}
}

// drawFreeRow draws free practice's row: always open, its title in
// line with the lessons' titles, on the row's middle; no number, no
// score, nothing to listen to first.
func (g *core) drawFreeRow(b control.Button, titleSize float32) {
	over := control.Hovered(b) && !g.List.Scrolling()
	fill := look.ButtonFill
	if over {
		fill = look.HoverFill
	}
	down := over && control.Held(b)
	if down {
		b.Rect.Y += material.Sink
	}
	material.DrawPuffy(b.Rect, rowCorners(b.Rect), fill, down)
	f := g.TextFont
	y := b.Rect.Y + b.Rect.Height/2 - g.CapOffsetIn(f, titleSize) -
		g.CapHeight(f, titleSize)/2
	g.Text(b.Label, b.Rect.X+60, y, titleSize, look.Ink)
}

// lessonFacts draws, from x on the middle line cy, what a lesson is: its
// questions, as a stack of cards and their number; and once it has been
// tried, how it went: a green ball and the best score when it is passed, a
// red one when not, as the answers are marked. It returns the width; with
// draw false it only measures.
func (g *core) lessonFacts(prog string, i int, x, cy, size float32, draw bool) float32 {
	var questions int
	for _, p := range g.Programs {
		if p.ID == prog {
			questions = p.Lessons[i].Questions
		}
	}
	w := g.questionGlyphW(size) + g.WidthIn(g.DigitFont, fmt.Sprint(questions), size)
	if draw {
		g.questionCount(questions, x, cy, size)
	}
	best, tried := g.Progress.BestScore(prog, i)
	if !tried {
		return w
	}
	c := look.Wrong
	if best >= drill.PassPercent {
		c = look.Right
	}
	r := g.CapHeight(g.TextFont, size) * 0.6
	score := fmt.Sprintf("%d%%", best)
	bx := x + w + size
	if draw {
		material.DrawSugarBall(bx+r, cy, r, c, true)
		g.Digits(score, bx+2*r+8, g.digitsTop(cy, size), size, c)
	}
	return bx + 2*r + 8 + g.WidthIn(g.DigitFont, score, size) - x
}

// questionCount draws how many questions a lesson has: the stack of cards
// the lesson's chip counts them with (drawProgressChip), and the number
// beside it, from x, on the middle line cy.
func (g *core) questionCount(n int, x, cy, size float32) {
	k := g.questionGlyphK(size) // the chip's glyph, as tall as the digits
	cw, ch := 14*k, 19*k
	drawCardStack(x, cy-ch/2+1.5*k, cw, ch, k)
	g.Digits(fmt.Sprint(n), x+g.questionGlyphW(size), g.digitsTop(cy, size), size, look.Faint)
}

// digitsTop is where to draw digits of the given size so their middle is
// on cy. A number after a glyph is always in the digit font.
func (g *core) digitsTop(cy, size float32) float32 {
	return cy - g.CapOffsetIn(g.DigitFont, size) - g.CapHeight(g.DigitFont, size)/2
}

// questionGlyphW is how far from the glyph's left edge its number begins.
func (g *core) questionGlyphW(size float32) float32 {
	k := g.questionGlyphK(size)
	return 14*k + 5*k + 8
}

// questionGlyphK scales the glyph so the front card stands a little
// taller than the digits beside it.
func (g *core) questionGlyphK(size float32) float32 {
	return g.CapHeight(g.TextFont, size) * 1.2 / 19
}
