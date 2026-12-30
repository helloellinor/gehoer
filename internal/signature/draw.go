package signature

import (
	"strconv"

	"gehoer/internal/control"
	"gehoer/internal/gamut"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/notation"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Discs are the answers, on the circle: both rings when the key is asked,
// the outer ring alone, named by its signs, when the signs are. The outer
// ring comes first, twelve places from C, then the inner.
func (p *Page) Discs() []control.Button {
	major, minor := p.Tongue.CircleNames()
	circle := &p.Layout().Circle
	out := make([]control.Button, 0, 24)
	for ring := range 2 {
		if ring == 1 && p.Question.ToSign {
			break
		}
		for place, r := range circle.Spots[ring] {
			name := major[place]
			switch {
			case p.Question.ToSign:
				name = signsLabel(gamut.Signs(place))
			case ring == 1:
				name = minor[place]
			}
			out = append(out, control.Button{Rect: r, Label: name,
				Corners: material.RoundCorners(r, 1)})
		}
	}
	return out
}

// signsLabel names n signs: «ingen», «3 kryss», «2 b».
func signsLabel(n int) string {
	switch {
	case n > 0:
		return strconv.Itoa(n) + " kryss"
	case n < 0:
		return strconv.Itoa(-n) + " b"
	}
	return "ingen"
}

// Mood is the look of disc i: its key right, chosen wrong, or not in the
// lesson.
func (p *Page) Mood(i int) control.Mood {
	q := &p.Question
	place := i % 12
	switch {
	case !p.Holds(place):
		return control.Disabled
	case !q.Shown:
		return control.Neutral
	case place == q.Place: // the key and its relative, lit together
		return control.Right
	case place == q.Chosen && (i >= 12) == q.ChoseMinor:
		return control.Wrong
	}
	return control.Neutral
}

// Draw draws the staff, the prompt and the circle.
func (p *Page) Draw() {
	p.DrawPageHeader("Faste forteikn")
	l := p.Layout()
	if l.Panels {
		control.Dock(l.DockH)
	}
	q := &p.Question
	// the staff: the signs, unless they are what is asked
	e, buf := p.Engraver, p.Buffer
	staff := e.BeginStaff(buf, "gClef", layout.PageStaffW,
		p.Frame.StaffRoom(l.Staff), nil)
	if !q.ToSign || q.Shown {
		sign, at := gamut.KeySignature(gamut.Signs(q.Place))
		e.Signature(buf, sign, at, 0, p.signsX(staff), staff.Y,
			look.StaffInk)
	}
	buf.Execute(p.Renderer)
	staff.End()
	// the prompt: the key's name, or only dur or moll
	prompt := "dur"
	if q.Minor {
		prompt = "moll"
	}
	if q.ToSign || q.Shown {
		prompt = p.KeyName()
	}
	// in the ring's middle, never wider than the room inside it
	x, y, room := l.Circle.Middle()
	f, size := p.ButtonFont, float32(44)
	for size > 14 && p.WidthIn(f, prompt, size) > room {
		size--
	}
	p.CentredIn(f, prompt, x, y-size*look.TextScale()/2, size, look.Ink)
	for i, b := range p.Discs() {
		control.Pressable(p, b, p.Mood(i))
	}
	if q.Shown {
		control.Pressable(p, l.Next, control.Primary)
		control.Pressable(p, l.Replay, control.Neutral)
	} else {
		control.Pressable(p, l.Next, control.Disabled)
		control.Pressable(p, l.Replay, control.Disabled)
	}
}

// signsX is where the signature begins, after the clef.
func (p *Page) signsX(s notation.Staff) float32 {
	return s.ClefX + notation.StaffSpacesToPixels(0.6) +
		p.Engraver.GlyphWidth("gClef")
}

// staffPlace is where the staff stands.
func (p *Page) staffPlace() notation.Staff {
	return notation.PlaceStaff(layout.PageStaffW,
		p.Frame.StaffRoom(p.Layout().Staff))
}

// StaffLines is where the staff's lines stand on the canvas.
func (p *Page) StaffLines() rl.Rectangle {
	return p.staffPlace().LinesOnCanvas(layout.PageStaffW)
}

// StaffBoxes are the boxes round the staff's clef and the signs seen on it,
// on the canvas: what words that flash keep clear of.
func (p *Page) StaffBoxes() []rl.Rectangle {
	q, e, at := &p.Question, p.Engraver, p.staffPlace()
	ink := []rl.Rectangle{e.ClefBox("gClef", at.ClefX, at.Y)}
	if !q.ToSign || q.Shown {
		sign, places := gamut.KeySignature(gamut.Signs(q.Place))
		ink = append(ink, e.SignatureBoxes(sign, places, 0,
			p.signsX(at), at.Y)...)
	}
	for i := range ink {
		ink[i] = at.ToCanvas(ink[i])
	}
	return ink
}

// StaffSeen changes whenever what is seen on the staff does.
func (p *Page) StaffSeen() [4]int {
	q := &p.Question
	if q.ToSign && !q.Shown {
		return [4]int{1} // no signs
	}
	return [4]int{0, q.Place}
}

// StaffFree is the room round the staff: upright between the header and the
// circle, lying down beside it, and on the Mac over the controls.
func (p *Page) StaffFree() rl.Rectangle {
	l := p.Layout()
	if !look.Touch {
		s := p.Frame.StaffRoom(rl.Rectangle{})
		s.Height = l.Replay.Rect.Y - s.Y
		return s
	}
	s := l.Staff
	top, foot := s.Y-look.Pad, s.Y+s.Height+look.Pad
	if !look.Portrait() {
		// the staff is in the middle of a higher room
		dock := look.ScreenHeight - l.DockH
		top, foot = top-(dock-foot), dock
	}
	return rl.NewRectangle(s.X+look.Pad, top, s.Width-2*look.Pad,
		foot-top)
}
