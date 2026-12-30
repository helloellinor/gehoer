package nextstep

import (
	"gehoer/internal/control"
	"gehoer/internal/gamut"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/notation"
	"gehoer/internal/piano"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The scale stands on the staff with a place for each tone, low to the left:
// the way up is to the right. The band lies where the tone is to be found,
// and points the way. Under two tones found stands the step between them.

const (
	noteGap = 72 // from one tone's place to the next
	lead    = 126
	ownW    = lead + 7*noteGap + 66 // the staff these need
)

// staffW is how long the staff is drawn.
func staffW() float32 {
	w, _ := layout.StaffW(ownW)
	return w
}

// greenFor is how long a tone found is green.
const greenFor = 0.9

// Draw draws the staff, the piano and the two controls.
func (p *Page) Draw() {
	p.DrawPageHeader(p.title)
	l := p.Layout()
	if l.Dock.Height > 0 {
		look.DrawShape(l.Dock, l.DockCorners, material.HeadColour())
	}
	p.drawStaff(l.Staff)
	again, mood, next := l.Replay, control.Neutral, control.Disabled
	if p.Question.Missed {
		// as on the exercise screen: the difference, in yellow
		again.Label = "Høyr skilnaden"
		mood, next = control.Indicative, control.Primary
	}
	control.Pressable(p, again, mood)
	control.Pressable(p, l.Next, next)
	p.surface.Draw(l.PianoView)
}

// shown reports whether the tone at place i is on the staff: those stood on
// as the scale is built, or else the one stood on and the one found.
func (p *Page) shown(i int) bool {
	q := &p.Question
	switch {
	case i == q.At:
		return true
	case i == q.Target():
		return q.Missed || q.Found
	case !q.Walk:
		return false
	case q.Down:
		return i > q.At
	}
	return i < q.At
}

// ink is the colour of the tone at place i: gold where the player stands,
// and green as it is found.
func (p *Page) ink(i int) rl.Color {
	q := &p.Question
	fresh := look.Seconds()-p.foundAt < greenFor
	switch {
	case i == q.Target():
		return look.NoteRight
	case i == q.At && q.Walk && fresh && p.foundAt > 0:
		return look.NoteRight
	case i == q.At:
		return look.NoteStar
	}
	return look.StaffInk
}

func note(t gamut.Tone, c rl.Color) notation.Note {
	return notation.Note{Pos: gamut.StaffPos(t.Diatonic), Midi: t.Midi,
		Accidental: t.Accidental, Color: c}
}

// drawStaff draws the scale as far as it is found.
func (p *Page) drawStaff(room rl.Rectangle) {
	q, e, buf := &p.Question, p.Engraver, p.Buffer
	staff := e.BeginStaff(buf, "gClef", staffW(), room, nil)
	defer staff.End()
	head := e.GlyphWidth(notation.WholeNote)
	x := func(i int) float32 { return place(staff.X, i) }
	var notes []notation.Note
	band := notation.NewBand()
	band.CoverHead(x(q.Target()), head)
	for i := range q.Tones {
		if !p.shown(i) {
			continue
		}
		col := p.column(i, x(i), head)
		if len(col) > 1 { // the band round both
			for _, n := range col {
				e.Cover(&band, n, head)
			}
		}
		notes = append(notes, col...)
	}
	left, right := band.Ends()
	area := notation.BandRect(left, right, staff.Y)
	notation.DrawBand(area, look.Unknown)
	if !q.Missed && !q.Found {
		drawWay(area, q.Down)
	}
	for i := range q.top() {
		if p.shown(i) && p.shown(i+1) {
			p.drawStep(i, x(i)+head/2, x(i+1)+head/2, staff.Y)
		}
	}
	e.Notes(buf, notation.WholeNote, notes, staff.Y)
	buf.Execute(p.Renderer)
}

// place is where tone i of the scale stands on a staff that begins at left.
func place(left float32, i int) float32 {
	_, inset := layout.StaffW(ownW)
	return left + inset + lead + float32(i)*noteGap
}

// column is the tone at place i as it is written at x, and after a miss the
// one played, just after the right one. head is how wide a head is.
func (p *Page) column(i int, x, head float32) []notation.Note {
	q := &p.Question
	col := []notation.Note{note(q.Tones[i], p.ink(i))}
	if i != q.Target() || !q.Missed {
		col[0].X = x
		return col
	}
	col = append(col, p.wrongNote())
	if p.Engraver.SetBeside(col, x, head) == 0 {
		notation.SetColumn(col, x, head)
	}
	return col
}

// wrongNote is the tone played wrong, written beside the right one.
func (p *Page) wrongNote() notation.Note {
	q := &p.Question
	near := q.Tones[q.Target()].Diatonic
	return note(gamut.SpellNear(q.Wrong, near), look.NoteWrong)
}

// drawWay draws the way to go in the band: a chevron at its top or foot.
func drawWay(band rl.Rectangle, down bool) {
	const half, rise, stroke = 9, 9, 3.5
	x, y, way := band.X+band.Width/2, band.Y+12, float32(1)
	if down {
		y, way = band.Y+band.Height-12, -1
	}
	tip := rl.NewVector2(x, y)
	for _, side := range [...]float32{-half, half} {
		end := rl.NewVector2(x+side, y+way*rise)
		rl.DrawLineEx(tip, end, stroke, look.Ink)
		rl.DrawCircleV(end, stroke/2, look.Ink)
	}
	rl.DrawCircleV(tip, stroke/2, look.Ink)
}

// drawStep draws the step from place i up, between x0 and x1 under the
// staff, as it is marked in analysis: a half step as a wedge, a whole one
// as a bracket. The augmented second is a wider, deeper bracket. What marks
// the scale is gold.
func (p *Page) drawStep(i int, x0, x1, staffY float32) {
	const thick = 3
	ink := look.Muted
	if p.Question.Marks(i) {
		ink = look.Star
	}
	size := p.Question.Size(i)
	mid := (x0 + x1) / 2
	half := float32(size) * 9
	deep := float32(size) * 4.5
	y := staffY + notation.StaffSpacesToPixels(2.5)
	line := func(ax, ay, bx, by float32) {
		rl.DrawLineEx(rl.NewVector2(ax, ay), rl.NewVector2(bx, by),
			thick, ink)
	}
	if size == 1 {
		line(mid-half, y, mid, y+9)
		line(mid, y+9, mid+half, y)
		return
	}
	line(mid-half, y, mid-half, y+deep)
	line(mid-half-thick/2, y+deep, mid+half+thick/2, y+deep)
	line(mid+half, y+deep, mid+half, y)
}

// stepBox is the box round what drawStep draws under mid.
func (q *Question) stepBox(i int, mid, staffY float32) rl.Rectangle {
	const thick = 3
	size := float32(q.Size(i))
	return rl.NewRectangle(mid-size*9-thick/2,
		staffY+notation.StaffSpacesToPixels(2.5)-thick/2,
		size*18+thick, 9+max(0, size*4.5-9)+thick)
}

// RenderPiano draws the piano's picture for the next frame. It is called
// before the frame is drawn.
func (p *Page) RenderPiano() {
	look.FollowTheme()
	view := p.Layout().PianoView
	board, keys := p.board()
	f := piano.Frame{Rect: view, Board: board, Held: p.held,
		NamesOff: true}
	for _, k := range board.KeysShown(view) {
		f.Colors[k.Pitch] = look.KeyWhite
		if k.Black {
			f.Colors[k.Pitch] = piano.KeyBlack
		}
	}
	p.colourKeys(&f, keys)
	p.surface.Render(&f)
}

// colourKeys colours the key stood on, which is held down, the two to
// choose between, and after a miss the right one and the wrong.
func (p *Page) colourKeys(f *piano.Frame, keys piano.Range) {
	q := &p.Question
	at, to := q.Tones[q.At].Midi, q.Tones[q.Target()].Midi
	switch {
	case q.Missed:
		f.Colors[keys.Key(q.Wrong)] = look.Wrong
		f.Colors[keys.Key(to)] = look.Right
	case q.Found:
		f.Colors[keys.Key(to)] = look.Right
	case !q.Whole:
		for _, m := range q.Keys {
			f.Colors[keys.Key(m)] = look.StarLight
		}
	}
	f.Colors[keys.Key(at)] = look.Star
	f.Lit[keys.Key(at)] = true
}
