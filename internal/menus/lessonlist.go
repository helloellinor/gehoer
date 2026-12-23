package menus

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The lesson list: a program's lessons as rows of the shape every menu
// list has (rows.go), each with its number, its title, how it went,
// and «Lytt» at its right end. Which program is open is the game's (it
// is the exercise's too), so it is handed to each call.

// LessonList is the page of a program's lessons: the state every
// screen shares, and the frame the game draws round it.
//
// The game keeps one LessonList and fills in its fields once, before
// the first frame.
type LessonList struct {
	// State is what every screen shares: the kit, the programs and
	// the progress through them, the group open, the list that
	// scrolls. It is embedded, so p.Programs and p.Text reach it
	// directly.
	*commons.State
}

// LessonRow is a row of a lesson list: lesson Lesson of program
// Program, or free practice (Program = -1).
type LessonRow struct{ Program, Lesson int }

// ListenButton is the «Lytt» button at the right end of a lesson row.
func ListenButton(row control.Button) control.Button {
	r, c := rowControl(row.Rect)
	return control.Button{Rect: r, Label: "Lytt", Corners: c,
		Size: controlSize()}
}

// Rows are the lessons of program; free practice is never a row here:
// it is a card on the group's home.
func (p *LessonList) Rows(program int) []LessonRow {
	var rows []LessonRow
	for n := range p.Programs[program].Lessons {
		rows = append(rows, LessonRow{Program: program, Lesson: n})
	}
	return rows
}

// Buttons are the rows of program's lessons as buttons, where the list
// stands now; one for each of Rows.
func (p *LessonList) Buttons(program int) []control.Button {
	return p.buttonsAt(program, p.List.Off())
}

// title is the list's title: the program's heading in its group, or
// the group's title.
func (p *LessonList) title(program int) string {
	gr := p.Groups[p.Group]
	for j, q := range gr.Programs {
		// a group of one program: the list bears the group's name
		if q == program && len(gr.Programs) > 1 {
			return gr.Headings[j]
		}
	}
	return gr.Title
}

// buttonsAt lays out the lesson rows pushed up by off. With fingers
// they are big tiles of one fixed height, as the settings' rows, in one
// column upright and five to a column lying down; the list scrolls
// (scroll.go).
func (p *LessonList) buttonsAt(program int, off float32) []control.Button {
	rows := p.Rows(program)
	var out []control.Button
	add := func(x, y, w, h float32, r LessonRow) {
		label := "Fri øving"
		if r.Program >= 0 {
			label = p.Programs[r.Program].Lessons[r.Lesson].Title
		}
		rect := rl.NewRectangle(x, y, w, h)
		out = append(out, control.Button{Rect: rect, Label: label})
	}
	area := p.PageRoom()
	if look.Touch {
		top, gap := area.Y-off, float32(look.Pad)
		n := len(rows)
		perCol := 5
		if look.Portrait() {
			perCol = n
		}
		cols := (n + perCol - 1) / perCol
		w := (area.Width - float32(cols-1)*gap) / float32(cols)
		h := float32(RowH)
		for i, r := range rows {
			c, k := float32(i/perCol), float32(i%perCol)
			add(area.X+c*(w+gap), top+k*(h+gap), w, h, r)
		}
		return out
	}
	for i, r := range rows {
		y := area.Y - off + float32(i)*MacRowStep
		add(area.X, y, area.Width, MacRowH, r)
	}
	return out
}

// Scroll keeps the list of program's lessons where the finger or the
// wheel has moved it, once a frame while the page is open.
func (p *LessonList) Scroll(program int) {
	rows := p.buttonsAt(program, 0)
	h := control.RowsHeight(rows) + look.Pad
	p.List.Update(fmt.Sprint("program", p.Group), h, listArea(p.State))
}

// Draw draws the list of program's lessons; the title last, over what
// has scrolled up under it.
func (p *LessonList) Draw(program int) {
	defer p.DrawPageHeader(p.title(program))
	defer coverAboveList(p.State)

	rows := p.Buttons(program)
	titleSize := float32(20)
	for titleSize > 13 {
		fits := true
		for _, b := range rows {
			room := ListenButton(b).Rect.X - (b.Rect.X + 60) - 16
			if p.TextWidth(b.Label, titleSize) > room {
				fits = false
			}
		}
		if fits {
			break
		}
		titleSize--
	}
	pr := p.Rows(program)
	for k, b := range rows {
		r := pr[k]
		if r.Program < 0 {
			p.drawFreeRow(b, titleSize)
			continue
		}
		prog, i := p.Programs[r.Program], r.Lesson
		open := p.LessonOpen(r.Program, i)
		fill := look.ButtonFill
		over := open && control.Hovered(b) &&
			!control.Hovered(ListenButton(b)) && !p.List.Scrolling()
		if over {
			fill = look.HoverFill
		}
		down := over && control.Held(b)
		lc := RowCorners(b.Rect)
		if open {
			material.DrawPuffy(b.Rect, lc, fill, down)
		} else {
			// not yet open: flat and faint, as an empty
			// gjentaking card
			look.DrawShape(b.Rect, lc, look.OffFill)
		}
		if down {
			// what stands on the row goes down with it
			b.Rect.Y += material.Sink
		}
		ink, muted := look.Ink, look.Muted
		if !open {
			ink, muted = look.Faint, look.Faint
		}
		if look.Touch {
			// number and title, and under them how it went:
			// the two lines as one block on the row's middle,
			// from the title's capitals to the status line's
			// baseline
			f := p.TextFont
			top := p.CapOffsetIn(f, 20)
			bottom := 34 + p.CapOffsetIn(f, 16) +
				p.CapHeight(f, 16)
			// the stack of cards reaches a little below the
			// digits
			k := p.questionGlyphK(16)
			bottom += (19*k-p.CapHeight(f, 16))/2 + 1.5*k
			y := b.Rect.Y + b.Rect.Height/2 - (top+bottom)/2
			// the number alone on the row's middle
			mid := b.Rect.Y + b.Rect.Height/2 -
				p.CapOffsetIn(f, 20) - p.CapHeight(f, 20)/2
			p.Text(fmt.Sprintf("%d", i+1), b.Rect.X+18, mid, 20,
				muted)
			p.Text(b.Label, b.Rect.X+60,
				y+(20-titleSize)*look.TextScale()/2,
				titleSize, ink)
			cy := y + 34 + p.CapOffsetIn(f, 16) +
				p.CapHeight(f, 16)/2
			p.lessonFacts(prog.ID, i, b.Rect.X+60, cy, 16, true)
			control.Draw(p, ListenButton(b), look.Background,
				look.Ink, false)
			continue
		}
		// the Mac: number and title on the left, how it went on
		// the right, their capitals on the row's middle
		capMid := p.CapOffsetIn(p.TextFont, 20) +
			p.CapHeight(p.TextFont, 20)/2
		y := b.Rect.Y + b.Rect.Height/2 - capMid
		p.Text(fmt.Sprintf("%d", i+1), b.Rect.X+18, y, 20, muted)
		p.Text(b.Label, b.Rect.X+60,
			y+(20-titleSize)*look.TextScale()/2, titleSize, ink)
		cy := y + p.CapOffsetIn(p.TextFont, 20) +
			p.CapHeight(p.TextFont, 20)/2
		// what a lesson is and how it went, laid from the right:
		// its cards against the listen button, every row's in one
		// column, and the score, once tried, in a column to the
		// left of them
		cardsX := ListenButton(b).Rect.X - 16 - p.questionGlyphW(20) -
			p.WidthIn(p.DigitFont, "00", 20)
		var questions int
		if i < len(prog.Lessons) {
			questions = prog.Lessons[i].Questions
		}
		p.questionCount(questions, cardsX, cy, 20)
		if best, tried := p.Progress.BestScore(prog.ID, i); tried {
			r := p.CapHeight(p.TextFont, 20) * 0.6
			sx := cardsX - 20 -
				(2*r + 8 + p.WidthIn(p.DigitFont, "100%", 20))
			c := look.Wrong
			if best >= drill.PassPercent {
				c = look.Right
			}
			material.DrawSugarBall(sx+r, cy, r, c, true)
			p.Digits(fmt.Sprintf("%d%%", best), sx+2*r+8,
				p.DigitsTop(cy, 20), 20, look.Ink)
		}
		lb := ListenButton(b)
		lfill := look.Background
		if control.Hovered(lb) {
			lfill = rl.White
			if look.Dark {
				// its ink is pale in the dark
				lfill = look.HoverOf(look.Background)
			}
		}
		control.Draw(p, lb, lfill, look.Ink, false)
	}
}

// drawFreeRow draws free practice's row: always open, its title in
// line with the lessons' titles, on the row's middle; no number, no
// score, nothing to listen to first.
func (p *LessonList) drawFreeRow(b control.Button, titleSize float32) {
	over := control.Hovered(b) && !p.List.Scrolling()
	fill := look.ButtonFill
	if over {
		fill = look.HoverFill
	}
	down := over && control.Held(b)
	if down {
		b.Rect.Y += material.Sink
	}
	material.DrawPuffy(b.Rect, RowCorners(b.Rect), fill, down)
	f := p.TextFont
	y := b.Rect.Y + b.Rect.Height/2 - p.CapOffsetIn(f, titleSize) -
		p.CapHeight(f, titleSize)/2
	p.Text(b.Label, b.Rect.X+60, y, titleSize, look.Ink)
}

// lessonFacts draws, from x on the middle line cy, what a lesson is: its
// questions, as a stack of cards and their number; and once it has been
// tried, how it went: a green ball and the best score when it is passed, a
// red one when not, as the answers are marked. It returns the width; with
// draw false it only measures.
func (p *LessonList) lessonFacts(prog string, i int, x, cy, size float32,
	draw bool) float32 {
	var questions int
	for _, q := range p.Programs {
		if q.ID == prog {
			questions = q.Lessons[i].Questions
		}
	}
	w := p.questionGlyphW(size) +
		p.WidthIn(p.DigitFont, fmt.Sprint(questions), size)
	if draw {
		p.questionCount(questions, x, cy, size)
	}
	best, tried := p.Progress.BestScore(prog, i)
	if !tried {
		return w
	}
	c := look.Wrong
	if best >= drill.PassPercent {
		c = look.Right
	}
	r := p.CapHeight(p.TextFont, size) * 0.6
	score := fmt.Sprintf("%d%%", best)
	bx := x + w + size
	if draw {
		material.DrawSugarBall(bx+r, cy, r, c, true)
		p.Digits(score, bx+2*r+8, p.DigitsTop(cy, size), size,
			look.Ink)
	}
	return bx + 2*r + 8 + p.WidthIn(p.DigitFont, score, size) - x
}

// questionCount draws how many questions a lesson has: the stack of cards
// the lesson's chip counts them with (DrawProgress in internal/chips), and
// the number beside it, from x, on the middle line cy.
func (p *LessonList) questionCount(n int, x, cy, size float32) {
	k := p.questionGlyphK(size) // the chip's glyph, as tall as the digits
	cw, ch := 14*k, 19*k
	DrawCardStack(x, cy-ch/2+1.5*k, cw, ch, k)
	p.Digits(fmt.Sprint(n), x+p.questionGlyphW(size), p.DigitsTop(cy, size),
		size, look.Faint)
}

// questionGlyphW is how far from the glyph's left edge its number begins.
func (p *LessonList) questionGlyphW(size float32) float32 {
	k := p.questionGlyphK(size)
	return 14*k + 5*k + 8
}

// questionGlyphK scales the glyph so the front card stands a little
// taller than the digits beside it.
func (p *LessonList) questionGlyphK(size float32) float32 {
	return p.CapHeight(p.TextFont, size) * 1.2 / 19
}

// Preview passes program's first lesson and fails its second, so the list
// shows both marks, for screenshots. Nothing is saved.
func (p *LessonList) Preview(program int) {
	id := p.Programs[program].ID
	p.Progress.Best[drill.LessonKey(id, 0)] = 90
	p.Progress.Best[drill.LessonKey(id, 1)] = 60
}

// DrawCardStack draws the glyph for questions: two cards, one behind
// the other, the front one's top left corner at (x, y), each cw by ch;
// k scales the step between them and their corners. The exercise's
// chip counts its questions with it too.
func DrawCardStack(x, y, cw, ch, k float32) {
	corners := look.Corners{3 * k, 3 * k, 3 * k, 3 * k}
	look.DrawShape(rl.NewRectangle(x+5*k, y-3*k, cw, ch), corners,
		look.Faint)
	material.DrawPuffy(rl.NewRectangle(x, y, cw, ch), corners, look.Blue,
		false)
}
