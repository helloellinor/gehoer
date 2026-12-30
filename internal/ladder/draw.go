package ladder

import (
	"gehoer/internal/control"
	"gehoer/internal/gamut"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/notation"
	"gehoer/internal/quiz"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Draw draws the question, or the revealed ladder.
func (p *Page) Draw() {
	p.DrawPageHeader("Tonestige")
	l := p.Layout()
	if l.Panels {
		control.Dock(l.DockH)
		control.Panel(l.Answers)
	}
	p.drawStaff(l.Top, l.Bottom)
	if p.Question.Shown {
		control.Pressable(p, l.Half, p.Mood(true))
		control.Pressable(p, l.Whole, p.Mood(false))
		control.Pressable(p, l.Next, control.Primary)
	} else {
		control.Pressable(p, l.Half, control.Neutral)
		control.Pressable(p, l.Whole, control.Neutral)
		control.Pressable(p, l.Next, control.Disabled)
	}
	control.Pressable(p, l.Replay, control.Neutral)
}

// drawStaff draws the asked pair on the game's own staff, in top..bottom,
// with the band round it. After the answer the pair turns right or wrong,
// and the lines a half step touches (E, B, F) gold.
func (p *Page) drawStaff(top, bottom float32) {
	width, _ := layout.StaffW(layout.PageStaffW)
	q := &p.Question
	// the places on the staff where a half step starts (E or H), from
	// just below the bottom line to just above the top one
	var halves []int
	for d := q.Low - 14; d <= q.Low+14; d++ {
		at := q.pos(d)
		if gamut.HalfAbove(d) && at >= -1 && at <= 8 {
			halves = append(halves, at)
		}
	}
	gold := func(l int) rl.Color {
		for _, at := range halves { // a line a half step touches
			if q.Shown && (2*l == at || 2*l == at+1) {
				return look.NoteStar
			}
		}
		return look.StaffInk
	}
	e, buf := p.Engraver, p.Buffer
	staff := e.BeginStaff(buf, q.clef(), width, p.staffRoom(top, bottom),
		gold)
	defer staff.End()
	if q.Shown {
		// the half steps are gaps, not lines: a gold strip from the
		// lower place to the upper, E–F and H–C
		for _, at := range halves {
			hi := notation.PosY(staff.Y, at+1)
			lo := notation.PosY(staff.Y, at)
			strip := rl.NewRectangle(staff.X, hi, width, lo-hi)
			gold := look.Star
			gold.A = 110
			rl.DrawRectangleRec(strip, gold)
		}
	}
	ink := look.StaffInk
	if q.Shown {
		ink = look.NoteWrong
		if q.SaidHalf == q.IsHalf() {
			ink = look.NoteRight
		}
	}
	// the band round the pair, as the exercise staff pads it
	headWidth := e.GlyphWidth(notation.WholeNote)
	band := notation.NewBand()
	notes := q.notes(staff.X, ink)
	for _, n := range notes {
		band.CoverHead(n.X, headWidth)
	}
	left, right := band.Ends()
	notation.DrawBand(notation.BandRect(left, right, staff.Y),
		look.Unknown)
	e.Notes(buf, notation.WholeNote, notes, staff.Y)
	buf.Execute(p.Renderer)
}

// staffRoom is the room the staff stands in, between top and bottom.
func (p *Page) staffRoom(top, bottom float32) rl.Rectangle {
	return p.Frame.StaffRoom(layout.LayStaff(rl.NewRectangle(0, top,
		look.ScreenWidth, bottom-top), layout.PageStaffW))
}

// clef is the glyph of the question's clef.
func (q *Question) clef() string {
	if q.Bass {
		return "fClef"
	}
	return "gClef"
}

// notes are the pair on a staff that begins at staffX, set as the exercise
// screen sets an interval.
func (q *Question) notes(staffX float32, ink rl.Color) []notation.Note {
	notes := make([]notation.Note, 2)
	_, inset := layout.StaffW(layout.PageStaffW)
	for k, d := range q.pair() {
		x := staffX + inset + layout.StaffLead + float32(k)*quiz.PairGap
		notes[k] = notation.Note{Pos: q.pos(d), X: x, Color: ink}
	}
	return notes
}

// staffPlace is where the staff stands.
func (p *Page) staffPlace() notation.Staff {
	l := p.Layout()
	width, _ := layout.StaffW(layout.PageStaffW)
	return notation.PlaceStaff(width, p.staffRoom(l.Top, l.Bottom))
}

// StaffLines is where the staff's lines stand on the canvas.
func (p *Page) StaffLines() rl.Rectangle {
	width, _ := layout.StaffW(layout.PageStaffW)
	return p.staffPlace().LinesOnCanvas(width)
}

// StaffBoxes are the boxes round the staff's clef and its notes on the
// canvas: what words that flash keep clear of.
func (p *Page) StaffBoxes() []rl.Rectangle {
	q, e, at := &p.Question, p.Engraver, p.staffPlace()
	ink := []rl.Rectangle{e.ClefBox(q.clef(), at.ClefX, at.Y)}
	for _, n := range q.notes(at.X, look.StaffInk) {
		ink = append(ink, e.NoteBoxes(notation.WholeNote, n, at.Y)...)
	}
	for i := range ink {
		ink[i] = at.ToCanvas(ink[i])
	}
	return ink
}

// StaffSeen changes whenever what is seen on the staff does.
func (p *Page) StaffSeen() [4]int {
	q := &p.Question
	first := q.pair()[0]
	if q.Bass {
		first = -first
	}
	return [4]int{q.Asked, first, q.Low}
}

// StaffFree is the room round the staff, between the header and the
// answers.
func (p *Page) StaffFree() rl.Rectangle {
	l := p.Layout()
	return rl.NewRectangle(look.Pad, l.Top-look.Pad,
		look.ScreenWidth-2*look.Pad, l.Bottom-l.Top+2*look.Pad)
}
