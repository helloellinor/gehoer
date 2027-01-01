package piano

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A Board is which keys the piano has. The zero Board goes by the shape of
// the view it is drawn in: one octave or two from a c (Octaves).
type Board struct {
	// First is the white key it begins on, counted from a c: 0 to 6.
	First int
	// Whites is how many white keys it has, 0 for the zero Board's. All
	// its keys must lie within 24 half steps.
	Whites int
	// Angle is how steeply it is seen from above, in degrees; 0 for as
	// steeply as the other pianos.
	Angle float32
}

// whitePitches are the half steps from a c up to each white key.
var whitePitches = [7]int{0, 2, 4, 5, 7, 9, 11}

// in is the board b as it is in a view of the given shape.
func (b Board) in(aspect float32) Board {
	if b.Whites == 0 {
		b.First, b.Whites = 0, Whites(Octaves(aspect))
	}
	return b
}

// wide is how wide the case is: as the white keys.
func (b Board) wide() float32 { return float32(b.Whites) }

// whitePitch is how many half steps its white key i is above the c.
func (b Board) whitePitch(i int) int {
	at := b.First + i
	return 12*(at/7) + whitePitches[at%7]
}

// keysOf is the part of a Board that tells which keys it has.
type keysOf struct{ first, whites int }

func (b Board) keysOf() keysOf { return keysOf{b.First, b.Whites} }

var boardKeys = map[keysOf][]Key{}

// Keys are the keys of the board, white ones first. The pitch of each is
// counted from the lowest one. They are lent: change none.
func (b Board) Keys() []Key {
	if b.First == 0 && b.Whites%7 == 0 {
		return OctaveKeys[b.Whites/7]
	}
	keys, ok := boardKeys[b.keysOf()]
	if !ok {
		keys = b.cut()
		boardKeys[b.keysOf()] = keys
	}
	return keys
}

// cut takes the board's keys out of a longer keyboard.
func (b Board) cut() (keys []Key) {
	lowest, highest := b.whitePitch(0), b.whitePitch(b.Whites-1)
	for _, k := range KeysFor((b.First + b.Whites + 6) / 7) {
		if k.Pitch < lowest || k.Pitch > highest {
			continue
		}
		// past the end keys no black key is left to give way to
		if k.Pitch == lowest {
			k.BX0 = k.X0
		}
		if k.Pitch == highest {
			k.BX1 = k.X1
		}
		k.Pitch -= lowest
		for _, x := range [...]*float32{&k.X0, &k.X1, &k.BX0, &k.BX1} {
			*x -= float32(b.First)
		}
		keys = append(keys, k)
	}
	return keys
}

// Range is the tones on the board, when c is the tone of the c it is
// counted from.
func (b Board) Range(c int) Range {
	return Range{c + b.whitePitch(0), c + b.whitePitch(b.Whites-1)}
}

// Camera looks at the keys from in front and a little above, as when
// sitting at a piano: the keys run back into the screen, narrowing towards
// the back. It stands as near as it can with the whole piano, case and all,
// inside a surface of the given shape, so nothing of it is cut off.
func (b Board) Camera(aspect float32) rl.Camera3D {
	b = b.in(aspect)
	if b.Angle == 0 {
		b.Angle = look.ReadDial("klaver.vinkel", 20, 4, 60)
	}
	// asked several times a frame, for a shape or two of piano: kept
	key := cameraKey{b, aspect, look.ReadDial("klaver.linse", 10, 2, 60)}
	if cam, ok := cameras[key]; ok {
		return cam
	}
	if len(cameras) > 16 { // a window being resized
		cameras = map[cameraKey]rl.Camera3D{}
	}
	cameras[key] = findCamera(b, aspect, key.lens)
	return cameras[key]
}

type cameraKey struct {
	board        Board
	aspect, lens float32
}

var cameras = map[cameraKey]rl.Camera3D{}

// Between is the view in which the drawn piano, rail to wood, fills
// top to bottom. Worked out once for each place: it asks the camera many
// times, and the piano's place is asked for many times a frame.
func (b Board) Between(x, w, top, bottom, scale float32) rl.Rectangle {
	key := placeKey{b, x, w, top, bottom, scale}
	if r, ok := places[key]; ok {
		return r
	}
	r := b.ViewTo(x, w, top, bottom, scale)
	for i := 0; i < 6; i++ {
		d := b.Drawn(r)
		if d.Height <= 0 {
			break
		}
		r.Height *= (bottom - top) / d.Height
		r.Y += top - b.Drawn(r).Y
	}
	if len(places) > 64 {
		places = map[placeKey]rl.Rectangle{}
	}
	places[key] = r
	return r
}

// placeKey is what a place for a piano is worked out from.
type placeKey struct {
	board                    Board
	x, w, top, bottom, scale float32
}

var places, views = map[placeKey]rl.Rectangle{}, map[placeKey]rl.Rectangle{}

// frontY is where the bottom of the case's front is drawn on
// the canvas, when the piano is drawn into r; scale is how many pixels a
// canvas unit is.
func (b Board) frontY(r rl.Rectangle, scale float32) float32 {
	w, h := int32(r.Width*scale), int32(r.Height*scale)
	if w <= 0 || h <= 0 {
		return r.Y + r.Height
	}
	cam := b.Camera(float32(w) / float32(h))
	// the case's near bottom corner: its lowest point
	p := rl.GetWorldToScreenEx(rl.NewVector3(-caseSide, -caseFoot,
		caseLip), cam, w, h)
	return r.Y + p.Y/scale
}

// ViewTo grows the view under top so the drawn front edge of the
// piano lands on bottom, not the edge of the picture. The picture is a whole
// number of pixels, so it hangs on scale, how many there are to a canvas
// unit.
func (b Board) ViewTo(x, w, top, bottom, scale float32) rl.Rectangle {
	// the phone's layout asks for it many times a frame, and each answer
	// asks the camera over and over: worked out once for each place
	key := placeKey{b, x, w, top, bottom, scale}
	if r, ok := views[key]; ok {
		return r
	}
	if len(views) > 64 {
		views = map[placeKey]rl.Rectangle{}
	}
	r := b.viewFit(x, w, top, bottom, scale)
	views[key] = r
	return r
}

func (b Board) viewFit(x, w, top, bottom, scale float32) rl.Rectangle {
	// the height of the view whose drawn front lands on bottom: the camera
	// changes with the view's shape, so it is searched for
	lo, hi := float32(1), 4*(bottom-top)
	for range 30 {
		mid := (lo + hi) / 2
		if b.frontY(rl.NewRectangle(x, top, w, mid), scale) > bottom {
			hi = mid
		} else {
			lo = mid
		}
	}
	return rl.NewRectangle(x, top, w, lo)
}

// Drawn is where the piano drawn into r actually lands on the canvas:
// the corners of its case and keys, seen through its camera. The view r
// has room round the model, more on one side than another; a frame round
// the piano goes round this. The layout asks for it many times a frame,
// and each answer asks the camera a dozen times: worked out once for each r.
func (b Board) Drawn(r rl.Rectangle) rl.Rectangle {
	key := drawnKey{b, r}
	if d, ok := drawns[key]; ok {
		return d
	}
	if len(drawns) > 64 {
		drawns = map[drawnKey]rl.Rectangle{}
	}
	d := b.drawnFit(r)
	drawns[key] = d
	return d
}

type drawnKey struct {
	board Board
	view  rl.Rectangle
}

var drawns = map[drawnKey]rl.Rectangle{}

func (b Board) drawnFit(r rl.Rectangle) rl.Rectangle {
	if r.Width <= 0 || r.Height <= 0 {
		return r
	}
	const H = trialHeight
	W := int32(H * r.Width / r.Height)
	aspect := float32(W) / H
	x0, y0, x1, y1 := onScreen(b.Camera(aspect), b.in(aspect), W)
	// what falls outside the view is cut off, and so not drawn
	x0, y0, x1, y1 = max(x0, 0), max(y0, 0), min(x1, float32(W)), min(y1, H)
	k := r.Height / H
	return rl.NewRectangle(r.X+x0*k, r.Y+y0*k, (x1-x0)*k, (y1-y0)*k)
}

// The same for the zero Board, which goes by the view's shape.

// Camera is Board.Camera for the zero Board.
func Camera(aspect float32) rl.Camera3D { return Board{}.Camera(aspect) }

// Between is Board.Between for the zero Board.
func Between(x, w, top, bottom, scale float32) rl.Rectangle {
	return Board{}.Between(x, w, top, bottom, scale)
}

// ViewTo is Board.ViewTo for the zero Board.
func ViewTo(x, w, top, bottom, scale float32) rl.Rectangle {
	return Board{}.ViewTo(x, w, top, bottom, scale)
}

// Drawn is Board.Drawn for the zero Board.
func Drawn(r rl.Rectangle) rl.Rectangle { return Board{}.Drawn(r) }

// KeyAt is Board.KeyAt for the zero Board.
func KeyAt(pt rl.Vector2, r rl.Rectangle, w, h int32) int {
	return Board{}.KeyAt(pt, r, w, h)
}

// KeysShown is Board.KeysShown for the zero Board.
func KeysShown(r rl.Rectangle) []Key { return Board{}.KeysShown(r) }
