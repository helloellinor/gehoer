package ladder

import (
	"gehoer/internal/control"
	"gehoer/internal/gamut"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/notation"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Where the pair stands on the staff, as the exercise screen sets an
// interval: the first note so far from the staff's left end, and the
// second so far from the first.
const (
	lead    = 170
	spacing = 130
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
	const width = layout.PageStaffW
	q := &p.Question
	area := layout.LayStaff(rl.NewRectangle(0, top, look.ScreenWidth,
		bottom-top), width)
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
	clef := "gClef"
	if q.Bass {
		clef = "fClef"
	}
	e, buf := p.Engraver, p.Buffer
	staff := e.BeginStaff(buf, clef, width, p.Frame.StaffRoom(area), gold)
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
	notes := make([]notation.Note, 2)
	for k, d := range q.pair() {
		x := staff.X + lead + float32(k)*spacing
		notes[k] = notation.Note{Pos: q.pos(d), X: x, Color: ink}
		band.CoverHead(x, headWidth)
	}
	left, right := band.Ends()
	notation.DrawBand(notation.BandRect(left, right, staff.Y),
		look.Unknown)
	e.Notes(buf, notation.WholeNote, notes, staff.Y)
	buf.Execute(p.Renderer)
}
