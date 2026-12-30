package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/gamut"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/staff"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The bridge to internal/staff, which draws the staff of the question's
// screen: what it is to show now, and where it stands.

// staffShown is what the staff is to show now. It must not ask where
// anything stands: the layout asks it first, for the staff's width.
func (g *Game) staffShown() staff.View {
	v := staff.View{Kit: &g.Kit, Now: look.Seconds(),
		Question: g.q.Question, Round: g.q.round(), Traits: g.q.traits,
		Revealed: g.q.revealed(), Yours: g.q.wrongTones(),
		Compare: g.comparison.parts}
	g.q.staff.fit(&v)
	if b := &g.q.bonus; b.Open() {
		v.Naming, v.Typed, v.Left = true, b.Typed, b.Left(v.Now)
	}
	return v
}

// staffNow is the same, with where the staff stands.
func (g *Game) staffNow() staff.View {
	v := g.staffShown()
	if g.q.traits.Signature {
		v.SignPlace = g.q.signPlace()
	}
	var area rl.Rectangle
	v.Length, area = g.staffRoom()
	v.Room = g.staffIn(area)
	if look.Touch {
		v.Panel = g.phoneLayoutNow().Panel
	} else {
		v.WordsBeside = g.macLayoutNow().WordsBeside
	}
	if w := g.wordsPlace().Room; !v.WordsBeside &&
		w.Y > v.Room.Y+v.Room.Height/2 {
		v.WordsEnd = w.X + w.Width
	}
	v.Keys = g.pianoRange()
	return v
}

// wrongTones are the tones of the answer given, once it is known to be
// wrong; nil otherwise.
func (qn *question) wrongTones() []gamut.Tone {
	if !qn.revealed() || qn.chosen < 0 || qn.right() ||
		qn.chosen >= len(qn.lesson.Choices) {
		// the last: an answer left from a lesson with more choices
		return nil
	}
	return qn.shapeTones(qn.chosen)
}

// staffWidth is the length of the staff: room for the clef and the notes.
func (g *Game) staffWidth() float32 {
	if g.Screen == commons.ScreenStep || g.Screen == commons.ScreenKeySig {
		return layout.PageStaffW // it has a page of its own
	}
	return g.staffShown().Width()
}

// staffRoom is how long the exercise's staff is, and on a phone the area
// it fills.
func (g *Game) staffRoom() (width float32, area rl.Rectangle) {
	width = g.staffWidth()
	if look.Touch {
		l := g.phoneLayoutNow()
		width += l.StaffSnap // its end on a key's line (snapStaffEnd)
		area = l.Staff
	}
	return width, area
}

// staffIn is the room a staff stands in: area on a phone, and on the Mac
// the staff's own room, the same on every screen.
func (g *Game) staffIn(area rl.Rectangle) rl.Rectangle {
	if look.Touch {
		return area
	}
	return g.macStaff()
}
