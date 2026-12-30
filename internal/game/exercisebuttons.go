package game

import (
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/layout"
	"gehoer/internal/localization"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// beforeFrame makes ready what the question's screen needs before a frame:
// the answers laid out for the screen as it is, and the piano's picture.
func (g *Game) beforeFrame() {
	g.syncChoiceButtons()
	g.renderPiano()
}

// buttonsKey is all that the answers' places and names hang on.
type buttonsKey struct {
	layout.Canvas // with the camera hole, which moves when the phone turns
	mode          mode
	kind          drill.Kind
	program       int
	lessonNo      int
	group         int
	choices       int
	circle        bool
	editing       bool
	tongue        *localization.Language
	// panel moves aside when a wrong answer makes the staff longer
	panel rl.Rectangle
}

// syncChoiceButtons lays the answers out again when something they hang on
// has changed.
func (g *Game) syncChoiceButtons() {
	k := buttonsKey{
		Canvas:   g.Canvas(),
		mode:     g.q.mode,
		kind:     g.q.kind,
		program:  g.program,
		lessonNo: g.lessonNo,
		group:    g.Group,
		choices:  len(g.q.lesson.Choices),
		circle:   g.q.circle(),
		editing:  g.editing,
		tongue:   g.Tongue,
	}
	if look.Touch {
		k.panel = g.phoneLayoutNow().Panel
	}
	if !Arranging && len(g.buttons) == k.choices && k == g.buttonsCacheKey {
		return
	}
	g.buttons = g.choiceButtons()
	g.buttonsCacheKey = k
}

// choiceButtons makes one button per choice of the lesson, where the layout
// has a place for it.
func (g *Game) choiceButtons() []control.Button {
	var places []rl.Rectangle
	if look.Touch {
		places = g.phoneLayoutNow().Choices
	} else {
		places = g.macLayoutNow().Choices
	}
	out := make([]control.Button, 0, len(places))
	for i, r := range places {
		b := control.Button{Rect: r}
		b.Label, b.Key = g.q.label(g.host(), i)
		if look.Touch {
			b.OnPanel = true
			b.Corners = look.Corners{look.Small, look.Small,
				look.Small, look.Small}
		}
		out = append(out, b)
	}
	if g.q.circle() {
		g.placeCircle(out)
	}
	// all the answers have the text size of the one that needs the smallest
	common := float32(24)
	for _, b := range out {
		if b.Rect.Height < 40 {
			common = min(common, 18)
		}
		for common > 12 && g.WidthIn(g.ButtonFont, b.Label, common) >
			b.Rect.Width-20 {
			common--
		}
	}
	for i := range out {
		out[i].Size = common
	}
	if !look.Touch && len(out) > 0 {
		rs := make([]rl.Rectangle, len(out))
		for i, b := range out {
			rs[i] = b.Rect
		}
		d := moved("svar", look.Union(rs...))
		for i := range out {
			out[i].Rect = shift(out[i].Rect, d)
		}
	}
	return out
}

// nameButtons names the buttons of a degree in the question's own key,
// and on the circle moves them to that key's places.
func (g *Game) nameButtons() {
	for i := range g.buttons {
		g.buttons[i].Label, _ = g.q.label(g.host(), i)
	}
	if g.q.circle() {
		g.placeCircle(g.buttons)
	}
}

func (g *Game) controlButtons() (replay, next, mode control.Button) {
	if look.Touch {
		l := g.phoneLayoutNow()
		return l.Replay, l.Next, l.Mode
	}
	l := g.macLayoutNow()
	d := moved("knappar", look.Union(l.Replay, l.Next, l.Mode))
	replay = control.Button{Rect: shift(l.Replay, d),
		Label: "Spel om att", Key: "mellomrom"}
	next = control.Button{Rect: shift(l.Next, d), Label: "Neste",
		Key: "return"}
	mode = control.Button{Rect: shift(l.Mode, d), Key: "M"}
	return
}
