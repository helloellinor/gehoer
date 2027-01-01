package piano

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// The wood in front of the keys reaches caseSide past them at each end and
// caseLip out from them, and goes caseFoot down from the keys' bed.
const (
	caseSide = 0.2
	caseLip  = 0.2
	caseFoot = PressTilt + 0.3
)

// Front is the wood in front of the keys on the canvas, when the piano is
// drawn into r: the box inside its ends, which slant. Nothing that moves on
// the piano moves it, so what is written there stands still. It is empty
// when r has no pixels.
func (b Board) Front(r rl.Rectangle) rl.Rectangle {
	w, h := pixels(r)
	if w <= 0 || h <= 0 {
		return rl.Rectangle{}
	}
	key := frontKey{b, r, w}
	if f, ok := fronts[key]; ok {
		return f
	}
	if len(fronts) > 16 { // a window being resized
		clear(fronts)
	}
	f := b.frontIn(r, w, h)
	fronts[key] = f
	return f
}

// Front is Board.Front for the zero Board.
func Front(r rl.Rectangle) rl.Rectangle { return Board{}.Front(r) }

type frontKey struct {
	board Board
	view  rl.Rectangle
	w     int32 // in pixels
}

// fronts holds the last answers: it is asked for every frame.
var fronts = map[frontKey]rl.Rectangle{}

func (b Board) frontIn(r rl.Rectangle, w, h int32) rl.Rectangle {
	aspect := float32(w) / float32(h)
	cam := b.Camera(aspect)
	right := b.in(aspect).wide() + caseSide
	at := func(x, y float32) rl.Vector2 {
		p := rl.GetWorldToScreenEx(rl.NewVector3(x, y, caseLip), cam,
			w, h)
		// the picture is laid over the view (Surface.Draw)
		return rl.NewVector2(r.X+p.X*r.Width/float32(w),
			r.Y+p.Y*r.Height/float32(h))
	}
	topLeft, topRight := at(-caseSide, 0), at(right, 0)
	footLeft, footRight := at(-caseSide, -caseFoot), at(right, -caseFoot)
	x := max(topLeft.X, footLeft.X)
	return rl.NewRectangle(x, topLeft.Y,
		min(topRight.X, footRight.X)-x, footLeft.Y-topLeft.Y)
}
