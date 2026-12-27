package menus

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/kit"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"slices"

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

// ListenButton is the «Lytt» button at the right end of a lesson row.
func ListenButton(row control.Button) control.Button {
	r, c := rowControl(row.Rect)
	return control.Button{Rect: r, Label: "Lytt", Corners: c,
		Size: controlSize()}
}

// Buttons are the rows of program's lessons as buttons, one for each and
// in their order, where the list stands now. Free practice is never a row
// here: it is a card on the group's home.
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
// column upright. Lying down there are five to a column, or more where so
// many columns would be too narrow for the titles; the list scrolls
// (scroll.go).
func (p *LessonList) buttonsAt(program int, off float32) []control.Button {
	lessons := p.Programs[program].Lessons
	area := p.PageRoom()
	if look.Touch {
		area.Y -= off
		cols := 1
		if !look.Portrait() {
			cols = (len(lessons) + 4) / 5
		}
		rows := touchRows(area, lessons, cols)
		for cols > 1 && titleTooWide(rows, smallestTitle) {
			cols--
			rows = touchRows(area, lessons, cols)
		}
		return rows
	}
	var out []control.Button
	for i, l := range lessons {
		y := area.Y - off + float32(i)*MacRowStep
		rect := rl.NewRectangle(area.X, y, area.Width, MacRowH)
		out = append(out, control.Button{Rect: rect, Label: l.Title})
	}
	return out
}

// touchRows lays the lessons out as tiles from the top of area, in cols
// columns filled one after the other.
func touchRows(area rl.Rectangle, lessons []drill.Lesson,
	cols int) []control.Button {
	h, gap := float32(RowH), float32(look.Pad)
	perCol := (len(lessons) + cols - 1) / cols
	w := (area.Width - float32(cols-1)*gap) / float32(cols)
	out := make([]control.Button, len(lessons))
	for i, l := range lessons {
		c, k := float32(i/perCol), float32(i%perCol)
		out[i] = control.Button{Label: l.Title, Rect: rl.NewRectangle(
			area.X+c*(w+gap), area.Y+k*(h+gap), w, h)}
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
	size := rowTitleSize(rows)
	for i, b := range rows {
		open := p.LessonOpen(program, i)
		r := lessonRow{b, p.Programs[program], i, size, look.Ink,
			look.Muted}
		if !open {
			r.ink, r.muted = look.Faint, look.Faint
		}
		r.Rect = p.drawRowFace(b, open, r.program.Listens())
		if look.Touch {
			p.drawTouchRow(r)
		} else {
			p.drawMacRow(r)
		}
	}
}

// lessonRow is what stands on one row: lesson number i of program, on the
// button's face where it lies now, its title and its number in their inks.
type lessonRow struct {
	control.Button
	program    drill.Program
	i          int
	titleSize  float32
	ink, muted rl.Color
}

// where a row's number and its title begin, from its left edge
const rowNumberX, rowTitleX = 18, 60

// the largest and the smallest size a row's title is written in
const largestTitle, smallestTitle = 20, 13

// rowTitleSize is the largest size at which every row's title fits before
// its listen button: one size for them all.
func rowTitleSize(rows []control.Button) float32 {
	size := float32(largestTitle)
	for size > smallestTitle && titleTooWide(rows, size) {
		size--
	}
	return size
}

// titleTooWide tells whether any row's title, written in size, would reach
// its listen button.
func titleTooWide(rows []control.Button, size float32) bool {
	return slices.ContainsFunc(rows, func(b control.Button) bool {
		room := ListenButton(b).Rect.X - (b.Rect.X + rowTitleX) - 16
		return kit.MeasureText(b.Label, size) > room
	})
}

// drawRowFace draws the empty row b and gives where it lies now: pressed,
// it sinks, and what stands on it goes down with it. A lesson not yet open
// is flat and faint, as an empty gjentaking card.
func (p *LessonList) drawRowFace(b control.Button,
	open, listens bool) rl.Rectangle {
	r := b.Rect
	if !open {
		look.DrawShape(r, RowCorners(r), look.OffFill)
		return r
	}
	over := control.Hovered(b) && !p.List.Scrolling() &&
		!(listens && control.Hovered(ListenButton(b)))
	fill := look.ButtonFill
	if over {
		fill = look.HoverFill
	}
	down := over && control.Held(b)
	material.DrawPuffy(r, RowCorners(r), fill, down)
	if down {
		r.Y += material.Sink
	}
	return r
}

// drawTouchRow draws a row for fingers: number and title, and under the
// title how it went. The two lines are one block on the row's middle, from
// the title's capitals to the status line's baseline.
func (p *LessonList) drawTouchRow(r lessonRow) {
	const status, lineStep = 16, 34 // the lower line's size, and its place
	f := p.TextFont
	top := p.CapOffsetIn(f, 20)
	bottom := lineStep + p.CapOffsetIn(f, status) + p.CapHeight(f, status)
	// the stack of cards reaches a little below the digits
	k := p.questionGlyphK(status)
	bottom += (19*k-p.CapHeight(f, status))/2 + 1.5*k
	y := r.Rect.Y + r.Rect.Height/2 - (top+bottom)/2
	// the number alone on the row's middle
	mid := r.Rect.Y + r.Rect.Height/2 - p.CapOffsetIn(f, 20) -
		p.CapHeight(f, 20)/2
	questions := r.program.Lessons[r.i].Questions
	_, tried := p.Progress.BestScore(r.program.ID, r.i)
	if questions == 0 && !tried {
		y = mid // the title has no line under it
	}
	p.drawRowTitle(r, mid, y)

	x := r.Rect.X + rowTitleX
	cy := y + lineStep + p.CapOffsetIn(f, status) + p.CapHeight(f, status)/2
	if questions > 0 {
		p.questionCount(questions, x, cy, status)
		x += p.questionGlyphW(status) + status +
			p.WidthIn(p.DigitFont, fmt.Sprint(questions), status)
	}
	p.drawBest(r, x, cy, status)
	if r.program.Listens() {
		control.Draw(p, ListenButton(r.Button), look.Background,
			look.Ink, false)
	}
}

// drawMacRow draws a row for the mouse, all on one line, the capitals on
// the row's middle: number and title on the left; what a lesson is and how
// it went laid from the right, its cards against the listen button, every
// row's in one column, and the score in a column to the left of them.
func (p *LessonList) drawMacRow(r lessonRow) {
	const size = 20
	capMid := p.CapOffsetIn(p.TextFont, size) +
		p.CapHeight(p.TextFont, size)/2
	y := r.Rect.Y + r.Rect.Height/2 - capMid
	p.drawRowTitle(r, y, y)

	cy := y + p.CapOffsetIn(p.TextFont, size) +
		p.CapHeight(p.TextFont, size)/2
	listen := ListenButton(r.Button)
	cardsX := listen.Rect.X - 16 - p.questionGlyphW(size) -
		p.WidthIn(p.DigitFont, "00", size)
	// a lesson that goes on for as long as the player likes has no number
	if n := r.program.Lessons[r.i].Questions; n > 0 {
		p.questionCount(n, cardsX, cy, size)
	}
	p.drawBest(r, cardsX-size-(2*p.ballRadius(size)+8+
		p.WidthIn(p.DigitFont, "100%", size)), cy, size)

	if !r.program.Listens() {
		return
	}
	fill := look.Background
	if control.Hovered(listen) {
		fill = rl.White
		if look.Dark { // its ink is pale in the dark
			fill = look.HoverOf(look.Background)
		}
	}
	control.Draw(p, listen, fill, look.Ink, false)
}

// drawRowTitle draws the row's number with its line's top at numberY, and
// its title: y is where a title of size 20 would begin, and a smaller one
// is on the same middle.
func (p *LessonList) drawRowTitle(r lessonRow, numberY, y float32) {
	p.Text(fmt.Sprint(r.i+1), r.Rect.X+rowNumberX, numberY, 20, r.muted)
	p.Text(r.Label, r.Rect.X+rowTitleX,
		y+(20-r.titleSize)*look.TextScale()/2, r.titleSize, r.ink)
}

// drawBest draws, from x on the middle line cy, how the lesson went, once
// it has been tried: the best score and a ball, green when it is passed and
// red when not, as the answers are marked.
func (p *LessonList) drawBest(r lessonRow, x, cy, size float32) {
	best, tried := p.Progress.BestScore(r.program.ID, r.i)
	if !tried {
		return
	}
	c := look.Wrong
	if best >= drill.PassPercent {
		c = look.Right
	}
	radius := p.ballRadius(size)
	material.DrawSugarBall(x+radius, cy, radius, c, true)
	p.Digits(fmt.Sprintf("%d%%", best), x+2*radius+8,
		p.DigitsTop(cy, size), size, c)
}

// ballRadius is the radius of the ball beside a score of the given size.
func (p *LessonList) ballRadius(size float32) float32 {
	return p.CapHeight(p.TextFont, size) * 0.6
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
