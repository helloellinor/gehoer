package game

import (
	"fmt"
	"slices"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/menus"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The parts of the Mac's game screen, each movable in the layout tool
// (go run ./cmd/layouttool mac): where they stand is worked out in
// maclayout.go, once, and drawn and clicked from the same place.

// macKept is the Mac's layout, and what it was worked out from.
type macKept struct {
	in     macIn
	layout macLayout
}

// widestKept is the width of the widest answer's name, and what it was
// measured for.
type widestKept struct {
	kind    drill.Kind
	tongue  string
	choices []int
	w       float32
}

// macInNow is what the layout depends on, as it is now.
func (g *Game) macInNow() macIn {
	in := macIn{
		canvas:       canvasNow(),
		Choices:      len(g.lesson.Choices),
		Free:         g.mode == modeFree,
		Circle:       g.circle(),
		Widest:       g.widestAnswer(),
		StaffW:       g.staffWidth(),
		Title:        macTitleY(g.TitleFont, macExerciseTitle),
		PianoRoom:    look.ReadDial("mac.piano.luft", 24, 6, 60),
		PianoH:       look.ReadDial("mac.piano.høgd", 190, 60, 300),
		PianoBreadth: look.ReadDial("mac.piano.breidd", 0.85, 0.3, 1),
		StaffMoved:   nudge("notelinjer"),
	}
	in.Beside = in.Circle || g.Screen == commons.ScreenKeySig
	if g.bandCanvas.Height > 0 {
		in.BandBottom = g.bandCanvas.Y + g.bandCanvas.Height
	}
	return in
}

// macLayoutNow is where everything stands for the lesson and the window as
// they are now: phoneLayoutNow's twin. It is lent: look, and change
// nothing in it.
func (g *Game) macLayoutNow() *macLayout {
	if in := g.macInNow(); in != g.mac.in {
		g.mac.in, g.mac.layout = in, layMac(in)
	}
	return &g.mac.layout
}

// widestAnswer is how wide the widest answer's name is at full size, or 0
// when there are so few that nobody asks. It is measured once for a lesson
// and a language.
func (g *Game) widestAnswer() float32 {
	if len(g.lesson.Choices) <= 8 {
		return 0
	}
	k := &g.widest
	if k.kind == g.kind && k.tongue == g.Tongue.Name &&
		slices.Equal(k.choices, g.lesson.Choices) {
		return k.w
	}
	k.kind, k.tongue, k.w = g.kind, g.Tongue.Name, 0
	k.choices = append(k.choices[:0], g.lesson.Choices...)
	for i := range g.lesson.Choices {
		k.w = max(k.w, g.WidthIn(g.ButtonFont,
			g.Tr(g.shapeOf(i).Name), 24))
	}
	return k.w
}

// macStaff is the room of the staff with its notes, high and low, on the
// Mac.
func (g *Game) macStaff() rl.Rectangle {
	l := g.macLayoutNow()
	if !g.mac.in.Beside {
		movable("notelinjer", l.staff)
	}
	return l.staff
}

// The status row stands in the title's line, its right end at the
// margin. What is in it is in exercise_mac.go; here is where the row and
// the star at its end stand, as won stars fly there (starCentre, which
// the phone's build has too).

// macStatusRight is the row's right end, and macStatusMid its middle
// level, that of the title's capitals; both moved as in the layout tool.
func macStatusRight() float32 {
	return look.ScreenWidth - look.Margin + nudges["mac/status"].X
}

func (g *core) macStatusMid() float32 {
	return look.Margin + g.CapHeight(g.TitleFont, macExerciseTitle)/2 +
		nudges["mac/status"].Y
}

// macStarsWidth is how wide the row's star and its number are.
func (g *core) macStarsWidth() float32 {
	n := fmt.Sprint(g.Progress.Stars)
	return 2*menus.MacGlyph + 12 +
		g.WidthIn(g.DigitFont, n, menus.MacDigits)
}

// macStarCentre is the middle of the row's star.
func (g *core) macStarCentre() (x, y float32) {
	return macStatusRight() - g.macStarsWidth() + menus.MacGlyph,
		g.macStatusMid()
}
