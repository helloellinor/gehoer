//go:build js

package game

import (
	"gehoer/internal/look"
	"syscall/js"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// gehoerFasit, for a test that plays the game on the phone: where the
// right answer's button stands, in the phone's own pixels (the canvas
// fills the screen in full screen), as [x, y]; once answered, where «Neste» is, as
// [x, y, "neste"]. Only after gehoerTest is set on the page, so a player
// never has it.
// phonePixels is the phone's pixels per canvas pixel: more than 1 when
// the page draws fewer than the phone has (web/index.html, malKant)
func phonePixels(page js.Value) float32 {
	l := page.Get("document").Call("getElementById", "canvas")
	css := l.Get("clientWidth").Float() / l.Get("width").Float()
	return float32(page.Get("devicePixelRatio").Float() * css)
}

func init() {
	testHook = func(g *Game) {
		page := js.Global()
		answerKey := func(js.Value, []js.Value) any {
			if !page.Get("gehoerTest").Truthy() {
				return nil
			}
			c, k := look.ViewCamera(), phonePixels(page)
			middle := func(r rl.Rectangle) (float32, float32) {
				x := (r.X+r.Width/2)*c.Zoom + c.Offset.X
				y := (r.Y+r.Height/2)*c.Zoom + c.Offset.Y
				return x * k, y * k
			}
			if g.answered {
				x, y := middle(g.phone().next.Rect)
				return []any{x, y, "neste"}
			}
			if g.q.choice < 0 || g.q.choice >= len(g.buttons) {
				return nil
			}
			x, y := middle(g.buttons[g.q.choice].Rect)
			return []any{x, y}
		}
		page.Set("gehoerFasit", js.FuncOf(answerKey))
		// gehoerStode: the answers so far and how many were right, and
		// the time Go took over each frame since last asked, in ms
		state := func(js.Value, []js.Value) any {
			right := 0
			for _, r := range g.results {
				if r {
					right++
				}
			}
			times := make([]any, len(frameTimes))
			for i, t := range frameTimes {
				times[i] = t
			}
			calls := make([]any, len(frameCalls))
			for i, k := range frameCalls {
				calls[i] = k
			}
			frameTimes, frameCalls = frameTimes[:0], frameCalls[:0]
			baked := make([]any, len(look.BakedLog))
			for i, l := range look.BakedLog {
				baked[i] = l
			}
			return []any{len(g.results), right, times, calls, baked}
		}
		page.Set("gehoerStode", js.FuncOf(state))
		puffAlways = func() bool {
			return page.Get("gehoerPuteAlltid").Truthy()
		}
	}
}
