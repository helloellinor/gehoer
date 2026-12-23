package game

import (
	"gehoer/internal/control"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// pointed is whether the shots below have the pointer on their button.
const pointed = false

// point puts the pointer on the middle of b.
func point(b control.Button) {
	if !pointed {
		return
	}
	scale, offset := look.ViewScale()
	at := rl.NewVector2((b.Rect.X+b.Rect.Width/2)*scale+offset.X,
		(b.Rect.Y+b.Rect.Height/2)*scale+offset.Y)
	look.Pointer = func() rl.Vector2 { return at }
}

// PreviewPointedKey is a key signature answered wrong, the pointer on the
// right key, or on the one answered.
func (g *Game) PreviewPointedKey(right bool) {
	g.PreviewKeySig(0, false, false)
	p := &g.signaturePage
	q := &p.Question
	chosen := (q.Place + 1) % 12
	for !p.Holds(chosen) || chosen == q.Place {
		chosen = (chosen + 1) % 12
	}
	p.Answer(chosen, q.Minor)
	disc := chosen
	if right {
		disc = q.Place
	}
	if q.Minor {
		disc += 12
	}
	point(p.Discs()[disc])
}

// PreviewPointedStar is an answer missed, the pointer on «Høyr skilnaden».
func (g *Game) PreviewPointedStar() {
	g.PreviewGame()
	g.PreviewGameWrong()
	replay, _, _ := g.controlButtons()
	point(replay)
}
