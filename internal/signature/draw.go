package signature

import (
	"strconv"

	"gehoer/internal/control"
	"gehoer/internal/gamut"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/notation"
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
		after := notation.StaffSpacesToPixels(0.6) +
			e.GlyphWidth("gClef")
		sign, at := gamut.KeySignature(gamut.Signs(q.Place))
		e.Signature(buf, sign, at, 0, staff.ClefX+after, staff.Y,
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
