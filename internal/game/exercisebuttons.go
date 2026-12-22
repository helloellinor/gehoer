package game

import (
	"fmt"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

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
		b := control.Button{
			Rect:  r,
			Label: g.choiceLabel(i),
			Key:   g.shapeOf(i).Key,
		}
		if look.Touch {
			b.OnPanel = true
			b.Corners = look.Corners{look.Small, look.Small,
				look.Small, look.Small}
		}
		if g.kind == drill.KindDegree {
			b.Key = fmt.Sprint(g.lesson.Choices[i] + 1) // the degree's number
		} else if g.kind != drill.KindInterval && i < 10 {
			b.Key = fmt.Sprint((i + 1) % 10)
		}
		out = append(out, b)
	}
	if g.circle() {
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
