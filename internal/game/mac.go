package game

import (
	"slices"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/menus"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The parts of the Mac's game screen, each movable in the layout tool
// (go run ./cmd/layouttool mac): where they stand is worked out in
// layout.LayMac, once, and drawn and clicked from the same place.

// widestKept is the width of the widest answer's name, and what it was
// measured for.
type widestKept struct {
	kind    drill.Kind
	tongue  string
	choices []int
	w       float32
}

// macInNow is what the layout depends on, as it is now.
func (g *Game) macInNow() layout.MacIn {
	in := layout.MacIn{
		Canvas:  g.Canvas(),
		Choices: len(g.q.lesson.Choices),
		Free:    g.q.mode == modeFree,
		Circle:  g.q.circle(),
		Widest:  g.widestAnswer(),
		StaffW:  g.staffWidth(),
		Title: layout.MacTitleY(g.TitleFont, layout.MacExerciseTitle,
			look.TextScale()),
		PianoRoom:    look.ReadDial("mac.piano.luft", 24, 6, 60),
		PianoH:       look.ReadDial("mac.piano.høgd", 190, 60, 300),
		PianoBreadth: look.ReadDial("mac.piano.breidd", 0.85, 0.3, 1),
		StaffMoved:   nudge("notelinjer"),
	}
	in.Beside = in.Circle || g.Screen == commons.ScreenKeySig
	if band := g.band.Canvas; band.Height > 0 {
		in.BandBottom = band.Y + band.Height
	}
	return in
}

// macLayoutNow is where everything stands for the lesson and the window as
// they are now: phoneLayoutNow's twin. It is lent: look, and change
// nothing in it.
func (g *Game) macLayoutNow() *layout.Mac {
	return g.mac.From(g.macInNow(), layout.LayMac)
}

// widestAnswer is how wide the widest answer's name is at full size. It is
// measured once for a lesson and a language.
func (g *Game) widestAnswer() float32 {
	k := &g.widest
	if k.kind == g.q.kind && k.tongue == g.Tongue.Name &&
		slices.Equal(k.choices, g.q.lesson.Choices) {
		return k.w
	}
	k.kind, k.tongue, k.w = g.q.kind, g.Tongue.Name, 0
	k.choices = append(k.choices[:0], g.q.lesson.Choices...)
	for i := range g.q.lesson.Choices {
		name, _ := g.q.label(g.host(), i)
		k.w = max(k.w, g.LabelWidth(name, 24))
	}
	return k.w
}

// macStaff is the room of the staff with its notes, high and low, on the
// Mac.
func (g *Game) macStaff() rl.Rectangle {
	in := g.macInNow()
	l := g.mac.From(in, layout.LayMac)
	if !in.Beside {
		movable("notelinjer", l.Staff)
	}
	return l.Staff
}

// The status row (chips.Row) stands in the title's line, its right end at
// the margin. Here is where the row and the star at its end stand, as won
// stars fly there (starCentre, which the phone's build has too).

// macStatusRight is the row's right end, and macStatusMid its middle
// level, that of the title's capitals; both moved as in the layout tool.
func macStatusRight() float32 {
	return look.ScreenWidth - look.Margin + nudges["mac/status"].X
}

func (g *core) macStatusMid() float32 {
	return look.Margin + g.CapHeight(g.TitleFont, layout.MacExerciseTitle)/2 +
		nudges["mac/status"].Y
}

// macStatusBottom is where the row's highest parts end.
func (g *core) macStatusBottom() float32 { return g.macStatusMid() + 25 }

// macStarCentre is the middle of the row's star.
func (g *Game) macStarCentre() (x, y float32) {
	return macStatusRight() - g.chips().RowStarsWidth() + menus.MacGlyph,
		g.macStatusMid()
}
