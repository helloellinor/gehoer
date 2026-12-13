//go:build js

package game

import (
	"syscall/js"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// gehoerFasit, for a test that plays the game on the phone: where the
// right answer's button stands, in the phone's own pixels (the canvas
// fills the screen in full screen), as [x, y]; once answered, where «Neste» is, as
// [x, y, "neste"]. Only after gehoerTest is set on the page, so a player
// never has it.
// telefonPikslar is the phone's pixels per canvas pixel: more than 1 when
// the page draws fewer than the phone has (web/index.html, malKant)
func telefonPikslar(page js.Value) float32 {
	l := page.Get("document").Call("getElementById", "canvas")
	css := l.Get("clientWidth").Float() / l.Get("width").Float()
	return float32(page.Get("devicePixelRatio").Float() * css)
}

func init() {
	testHook = func(g *Game) {
		page := js.Global()
		fasit := func(js.Value, []js.Value) any {
			if !page.Get("gehoerTest").Truthy() {
				return nil
			}
			c, k := viewCamera(), telefonPikslar(page)
			midt := func(r rl.Rectangle) (float32, float32) {
				x := (r.X+r.Width/2)*c.Zoom + c.Offset.X
				y := (r.Y+r.Height/2)*c.Zoom + c.Offset.Y
				return x * k, y * k
			}
			if g.answered {
				x, y := midt(g.phone().next.rect)
				return []any{x, y, "neste"}
			}
			if g.q.choice < 0 || g.q.choice >= len(g.buttons) {
				return nil
			}
			x, y := midt(g.buttons[g.q.choice].rect)
			return []any{x, y}
		}
		page.Set("gehoerFasit", js.FuncOf(fasit))
		// gehoerStode: the answers so far and how many were right, and
		// the time Go took over each frame since last asked, in ms
		stode := func(js.Value, []js.Value) any {
			rett := 0
			for _, r := range g.results {
				if r {
					rett++
				}
			}
			tider := make([]any, len(rammeTider))
			for i, t := range rammeTider {
				tider[i] = t
			}
			kall := make([]any, len(rammeKall))
			for i, k := range rammeKall {
				kall[i] = k
			}
			rammeTider, rammeKall = rammeTider[:0], rammeKall[:0]
			bakt := make([]any, len(baktLogg))
			for i, l := range baktLogg {
				bakt[i] = l
			}
			return []any{len(g.results), rett, tider, kall, bakt}
		}
		page.Set("gehoerStode", js.FuncOf(stode))
		puffAlways = func() bool {
			return page.Get("gehoerPuteAlltid").Truthy()
		}
	}
}
