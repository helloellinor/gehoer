// Package nextstep is Neste steg: finding the next tone of a scale, up or
// down, by ear.
//
// The tonic sounds low, and a tone of the scale over it. The player finds
// its neighbour on the piano. First the scale is heard and then built from
// the tonic, tone by tone; after that the steps are asked from anywhere in
// it, and at last in other keys. A step that is new gives two keys to
// choose between, a smaller step and a larger; once found, it is asked with
// the whole keyboard open. A wrong tone is heard against the right one,
// which is then to be played, and the step comes back soon.
//
// The rules are in question.go, what is heard and pressed in this file, and
// the drawing in draw.go. It builds on internal/commons, and what it needs
// of the game round it comes in through Frame.
package nextstep

import (
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/notation"
	"gehoer/internal/piano"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Frame is what the page needs from the game around it.
type Frame interface {
	commons.ExerciseFrame
	// Finger is where the finger or the mouse is on the canvas, and
	// whether it is down.
	Finger() (at rl.Vector2, down bool)
}

// Page is the screen: the state every screen shares, the frame the game
// draws round it, and the question that stands on it.
//
// The game keeps one Page and fills in State and Frame once, before the
// first frame.
type Page struct {
	// State is what every screen shares.
	*commons.State
	// Frame is what the game around the page provides.
	Frame Frame
	// Question is the question on the screen.
	Question Question

	title   string
	surface piano.Surface
	held    int     // the key the finger holds down, -1 for none
	down    bool    // the finger was down in the frame before
	foundAt float64 // when the last tone was found
	nextAt  float64 // when the next question comes, 0 for not
	places  layout.Kept[layout.ScaleStepsIn, layout.ScaleSteps]
}

// The beat of what is played, in seconds.
const (
	scaleGap = 0.3  // between the tones of the scale
	toneGap  = 0.55 // from the tonic to the tone stood on
	pairGap  = 0.5  // between tones that are compared
	restGap  = 1.1  // from a tone found to the next question
)

// Start opens the page with a lesson, which has a scale.
func (p *Page) Start(l drill.Lesson) {
	p.title, p.held, p.nextAt, p.foundAt = l.Title, -1, 0, 0
	p.down = true // the press that opened the page is no answer
	p.Screen = commons.ScreenScaleSteps
	p.Question.Begin(l.Scale, p.Progress.Sureness)
	p.playScale()
}

// ---- what is heard ----

// low is the tonic under it all, an octave below the scale.
func (p *Page) low() int { return p.Question.Tones[0].Midi - 12 }

// playScale plays the scale up, and then the question.
func (p *Page) playScale() {
	p.StopTones()
	at := 0.3
	for _, t := range p.Question.Tones {
		p.PlayLater(t.Midi, at)
		at += scaleGap
	}
	p.playFrom(at + 0.3)
}

// playFrom plays the question at a time from now: the low tonic, and over
// it the tone stood on.
func (p *Page) playFrom(at float64) {
	q := &p.Question
	p.PlaySoftLater(p.low(), at)
	p.PlayLater(q.Tones[q.At].Midi, at+toneGap)
}

// ask plays a new question. As the scale is built its tones go on from the
// one just found, and only the tonic is struck under them.
func (p *Page) ask() {
	q := &p.Question
	switch {
	case q.Walk:
		// with the tone found: after it, it would cover it
		p.PlaySoftLater(p.low(), 0)
	case q.NewKey:
		// another key: its triad first
		p.StopTones()
		for _, i := range [...]int{0, 2, 4} {
			p.PlayLater(q.Tones[i].Midi, 0.1)
		}
		p.playFrom(0.1 + 2*toneGap)
	default:
		p.StopTones()
		p.playFrom(0.1)
	}
}

// Replay plays the question again. While the scale is built it runs up to
// the tone stood on, or down, as if it would go on by itself.
func (p *Page) Replay() {
	q := &p.Question
	p.StopTones()
	if q.Missed {
		p.compare(0.1)
		return
	}
	if !q.Walk {
		p.playFrom(0.1)
		return
	}
	p.PlaySoftLater(p.low(), 0.1)
	from, step := 0, 1
	if q.Down {
		from, step = q.top(), -1
	}
	at := 0.1 + toneGap
	for i := from; ; i += step {
		p.PlayLater(q.Tones[i].Midi, at)
		at += scaleGap
		if i == q.At {
			return
		}
	}
}

// compare plays the step missed against the right one, each from the tone
// stood on.
func (p *Page) compare(at float64) {
	q := &p.Question
	from, to := q.Tones[q.At].Midi, q.Tones[q.Target()].Midi
	for i, m := range [...]int{from, q.Wrong, from, to} {
		// a breath between the two
		p.PlayLater(m, at+float64(i)*pairGap+float64(i/2)*0.25)
	}
}

// Resume plays the question again when the player has been away.
func (p *Page) Resume() {
	if !p.Question.Found {
		p.Replay()
	}
}

// ---- what is pressed ----

// Answer takes the tone played, which sounds.
func (p *Page) Answer(midi int) {
	q := &p.Question
	p.Timeline.Clear() // what was still to come gives way
	p.Player.Play(midi)
	if q.Found || !p.open(midi) {
		return
	}
	step := q.Step()
	first, right := q.Answer(midi)
	if first {
		p.Progress.GradeStep(step, right)
		p.Frame.Counted(right)
	}
	switch now := look.Seconds(); {
	case right:
		p.foundAt = now
		p.nextAt = now + restGap
		if end := q.Target(); q.Walk && end > 0 && end < q.top() {
			// the tone found is the one now stood on; at the top
			// and at home the whole scale is seen first
			p.next()
		}
	case first:
		p.compare(0.8)
	}
}

// open reports whether a tone may be the answer: with two keys to choose
// between, one of them; after a miss, any.
func (p *Page) open(midi int) bool {
	q := &p.Question
	return q.Whole || q.Missed || midi == q.Keys[0] || midi == q.Keys[1]
}

// next asks the next question.
func (p *Page) next() {
	p.nextAt = 0
	p.Question.Next(p.Progress.Sureness)
	p.ask()
}

// Waiting reports whether a question is to come by itself.
func (p *Page) Waiting() bool {
	return p.Screen == commons.ScreenScaleSteps && p.nextAt > 0
}

// Update takes a key of the piano, a tap or a key: back, an answer, replay,
// or, after a miss, on.
func (p *Page) Update() {
	p.PumpLater()
	if p.Frame.BackPressed() {
		p.StopTones()
		p.nextAt = 0
		p.Screen = commons.ScreenProgram
		return
	}
	if p.nextAt > 0 && look.Seconds() >= p.nextAt {
		p.next()
	}
	p.updatePiano()
	defer func() { control.OnPiano = false }()
	p.stepKeys()
	l := p.Layout()
	if p.Frame.KeyHit(rl.KeySpace) || control.Pressed(l.Replay) {
		if !p.Question.Found {
			p.Replay()
		}
	}
	if p.Question.Missed && !p.Question.Found &&
		(p.Frame.KeyHit(rl.KeyEnter) || p.Frame.KeyHit(rl.KeyKpEnter) ||
			control.Pressed(l.Next)) {
		q := &p.Question
		p.Answer(q.Tones[q.Target()].Midi) // played for the player
	}
}

// updatePiano reads the fingers on the piano. A key answers as it is
// pressed, also when the finger is up again before the frame; one slid onto
// does nothing.
func (p *Page) updatePiano() {
	at, down := p.Frame.Finger()
	fresh := down && !p.down
	p.down, p.held = down, -1
	if down {
		p.held, _ = p.keyAt(at)
	}
	control.OnPiano = p.held >= 0
	for _, pt := range control.CameDown(at, fresh) {
		if key, tone := p.keyAt(pt); key >= 0 {
			p.surface.Strike(key)
			p.Answer(tone)
		}
	}
}

// keyAt is the key of the piano at a point of the canvas, and its tone. The
// key is -1 where there is none, or a button lies over it.
func (p *Page) keyAt(at rl.Vector2) (key, tone int) {
	l := p.Layout()
	if rl.CheckCollisionPointRec(at, l.Replay.Rect) ||
		rl.CheckCollisionPointRec(at, l.Next.Rect) {
		return -1, 0
	}
	w, h := p.surface.Size()
	board, tones := p.board()
	key = board.KeyAt(at, l.PianoView, w, h)
	return key, tones.Lo + key
}

// stepKeys reads 1, 2 and 3: so many half steps, the way asked.
func (p *Page) stepKeys() {
	_, tones := p.board()
	for i, key := range [...]int32{rl.KeyOne, rl.KeyTwo, rl.KeyThree} {
		if !p.Frame.KeyHit(key) {
			continue
		}
		q := &p.Question
		n := i + 1
		if q.Down {
			n = -n
		}
		tone := q.Tones[q.At].Midi + n
		if tones.Shade(tone) == piano.On {
			p.surface.Strike(tones.Key(tone))
			p.Answer(tone)
		}
	}
}

// How many white keys there are: upright the octave and one over it, which
// is as few as the scale and the keys beside it take.
const fewKeys, manyKeys = 9, 14

// steep is how the keys are seen upright, in degrees: from higher up than
// elsewhere, so they are longer on the screen and easier to hit.
const steep = 34

// board is the piano's keys and the tones they play. They follow the scale:
// they begin on its tonic, so a step up is always to the right and one down
// to the left. A scale with a half step over the tonic is given the key
// under it too, for a whole step down to stand against the half one.
func (q *Question) board(whites int) (piano.Board, piano.Range) {
	low := q.Tones[0].Diatonic
	if q.Size(0) == 1 {
		low--
	}
	b := piano.Board{First: low % 7, Whites: whites}
	return b, b.Range(12 * (low/7 + 1))
}

// board is the piano as the screen is held.
func (p *Page) board() (piano.Board, piano.Range) {
	c := p.Canvas()
	if !look.Touch || c.W > c.H {
		return p.Question.board(manyKeys)
	}
	b, tones := p.Question.board(fewKeys)
	b.Angle = steep
	return b, tones
}

// Layout is where the parts of the page stand now. It is lent: look, and
// change nothing in it.
func (p *Page) Layout() *layout.ScaleSteps {
	in := layout.ScaleStepsIn{Canvas: p.Canvas(), StaffW: staffW}
	in.Board, _ = p.board()
	in.Board.First = 0 // every tonic has the same place
	if look.Touch {
		return p.places.From(in, layout.LayScaleStepsPhone)
	}
	in.Title = layout.MacTitleY(p.TitleFont, layout.MacMenuTitle,
		look.TextScale())
	return p.places.From(in, layout.LayScaleStepsMac)
}

// StaffLines is where the staff's lines stand on the canvas, and PianoDrawn
// where the piano is seen.
func (p *Page) StaffLines() rl.Rectangle {
	return notation.PlaceStaff(staffW, p.Layout().Staff).
		LinesOnCanvas(staffW)
}

// StaffBoxes are the boxes round what words that flash keep clear of: the
// staff's clef, its notes, the steps marked under it, and the piano.
func (p *Page) StaffBoxes() []rl.Rectangle {
	q, e := &p.Question, p.Engraver
	at := notation.PlaceStaff(staffW, p.Layout().Staff)
	ink := []rl.Rectangle{e.ClefBox("gClef", at.ClefX, at.Y)}
	head := e.GlyphWidth(notation.WholeNote)
	for i := range q.Tones {
		if !p.shown(i) {
			continue
		}
		for _, n := range p.column(i, place(at.X, i), head) {
			ink = append(ink, e.NoteBoxes(notation.WholeNote, n,
				at.Y)...)
		}
		if i < q.top() && p.shown(i+1) {
			mid := (place(at.X, i) + place(at.X, i+1) + head) / 2
			ink = append(ink, q.stepBox(i, mid, at.Y))
		}
	}
	for i := range ink {
		ink[i] = at.ToCanvas(ink[i])
	}
	return append(ink, p.PianoDrawn())
}

// StaffSeen changes whenever what is seen on the staff does.
func (p *Page) StaffSeen() [4]int {
	q := &p.Question
	state := 0
	for i, is := range [...]bool{q.Walk, q.Down, q.Missed, q.Found} {
		if is {
			state |= 1 << i
		}
	}
	return [4]int{q.At, state, q.Wrong, q.Tones[0].Midi}
}

// StaffFree is the room round the staff: under the header, down to the
// buttons on the Mac, where the words stand under the piano, and to the
// piano on a phone.
func (p *Page) StaffFree() rl.Rectangle {
	l := p.Layout()
	r, foot := l.Staff, l.Replay.Rect.Y
	if look.Touch {
		hd := layout.LayMenuHeader(p.Canvas(), layout.MenuPageHeader)
		r.Y, foot = hd.Bottom(), min(p.PianoDrawn().Y, l.Dock.Y)
	}
	r.Height = foot - r.Y
	return r
}

// PianoDrawn: see StaffLines.
func (p *Page) PianoDrawn() rl.Rectangle {
	board, _ := p.board()
	return board.Drawn(p.Layout().PianoView)
}

// WordsRoom is the room for words that flash: between the piano and the
// buttons on the Mac, over the staff on a phone.
func (p *Page) WordsRoom() rl.Rectangle {
	l := p.Layout()
	r := l.Staff
	if look.Touch {
		hd := layout.LayMenuHeader(p.Canvas(), layout.MenuPageHeader)
		r.Y = hd.Bottom()
		r.Height = p.StaffLines().Y - r.Y
		return r
	}
	keys := p.PianoDrawn()
	r.Y = keys.Y + keys.Height
	r.Height = l.Replay.Rect.Y - r.Y
	return r
}

// Preview makes up how far the player has come, for screenshots.
func (p *Page) Preview(steps int, missed, sure bool) {
	q := &p.Question
	if sure {
		q.Begin(q.Scale, func(drill.ScaleStep) int { return 1 })
	}
	for range steps {
		p.Answer(q.Tones[q.Target()].Midi)
	}
	p.foundAt = 0
	if missed {
		wrong := q.Keys[0]
		if wrong == q.Tones[q.Target()].Midi {
			wrong = q.Keys[1]
		}
		p.Answer(wrong)
	}
	p.StopTones()
}
