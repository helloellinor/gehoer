package look

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The game is laid out on a canvas 800 high (the Mac: 1200 × 800). On a
// phone the short side of the screen is 800 and the long side follows the
// screen, so it fits in any direction the phone is held.

// The canvas is ScreenHeight tall. ScreenWidth is 1200 on the Mac and
// wider on a wide phone screen, so the layout uses the whole screen (the
// game's FitScreen sets both).
var ScreenWidth float32 = 1200

// ScreenHeight is 800, and taller when a phone is held upright.
var ScreenHeight float32 = 800

// Display is how the platform shows the game: its theme, and the size and
// shape of its window. It is part of game.Platform, which game.New hands
// on to SetDisplay. A nil field is raylib's own way, or none, as said by
// the function of the same name below; the rest of the game asks that
// function and never needs to know who answered.
type Display struct {
	// DarkMode reports whether the system asks for the dark theme; nil
	// is always light. Read once a frame (FollowTheme).
	DarkMode func() bool
	// DrawScale is how many real pixels each pixel of WindowSize is;
	// nil is raylib's render size over its screen size, as on a Retina
	// Mac. Where WindowSize is in pixels already, it is 1.
	DrawScale func() float32
	// PointScale is how many pixels a pointer point is; nil is 1. Only
	// the layout tool gives it: its window is drawn at full resolution,
	// and on a Retina Mac the mouse still moves in points, half as many.
	PointScale func() float32
	// WindowSize is the size of the window in pixels; nil is raylib's
	// screen size. Android gives it, since raylib there does not
	// follow the phone when it turns.
	WindowSize func() (float32, float32)
	// ScreenCorner is the radius of the screen's rounded corners in
	// window pixels; nil is square corners.
	ScreenCorner func() float32
}

// display is the Display now in use.
var display Display

// SetDisplay puts d in place, whole, and returns the one before, so a
// test can put that back. A field d leaves nil goes back to raylib's own
// way, whatever stood there before.
func SetDisplay(d Display) (old Display) {
	old, display = display, d
	return old
}

// DrawScale is how many real pixels each pixel of WindowSize is. On a
// Retina Mac the window is measured in points and drawn at twice that;
// where WindowSize is already in pixels (the phone, the tools) it is 1.
func DrawScale() float32 {
	if display.DrawScale != nil {
		return display.DrawScale()
	}
	if sw := rl.GetScreenWidth(); sw > 0 {
		return float32(rl.GetRenderWidth()) / float32(sw)
	}
	return 1
}

// PointScale is how many pixels a pointer point is: 2 on a Retina Mac
// window drawn at full resolution (the layout tool), else 1.
func PointScale() float32 {
	if display.PointScale != nil {
		return display.PointScale()
	}
	return 1
}

// WindowSize is the size of the window in pixels.
func WindowSize() (width, height float32) {
	if display.WindowSize != nil {
		return display.WindowSize()
	}
	return float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
}

// Portrait tells whether the canvas stands upright.
func Portrait() bool { return ScreenHeight > ScreenWidth }

// ViewScale is how the canvas lies in the window: its scale, and where
// its top left corner is.
func ViewScale() (scale float32, offset rl.Vector2) {
	sw, sh := WindowSize()
	scale = min(sw/ScreenWidth, sh/ScreenHeight)
	offset = rl.NewVector2((sw-ScreenWidth*scale)/2,
		(sh-ScreenHeight*scale)/2)
	return
}

// Shake moves the picture for a moment after a wrong answer.
var Shake rl.Vector2

// ViewCamera is the camera that draws the canvas into the window.
func ViewCamera() rl.Camera2D {
	scale, offset := ViewScale()
	offset = rl.NewVector2(offset.X+Shake.X*scale, offset.Y+Shake.Y*scale)
	return rl.Camera2D{Offset: offset, Zoom: scale}
}

// BeginView draws on the canvas. On a phone the projection is set from
// the real window size, which raylib does not update when the phone turns.
func BeginView() {
	if Touch {
		w, h := WindowSize()
		rl.Viewport(0, 0, int32(w), int32(h))
		rl.MatrixMode(rl.Projection)
		rl.LoadIdentity()
		rl.Ortho(0, float64(w), float64(h), 0, 0, 1)
		rl.MatrixMode(rl.Modelview)
	}
	rl.BeginMode2D(ViewCamera())
}

// Pointer is where the mouse or finger is in the window. cmd/preview
// holds it still, so no button lights up in a picture by chance.
//
// It is a variable for the tools and tests, as Seconds is, and no field
// of Display: no platform has a pointer of its own to give here. What a
// phone knows of its fingers goes by game.Platform's Taps and Finger.
var Pointer = func() rl.Vector2 { return rl.GetMousePosition() }

// MousePos is the pointer (or finger) position on the canvas.
func MousePos() rl.Vector2 {
	p := Pointer()
	p = rl.NewVector2(p.X*PointScale(), p.Y*PointScale())
	scale, offset := ViewScale()
	return rl.NewVector2((p.X-offset.X)/scale, (p.Y-offset.Y)/scale)
}

// TextScale makes text larger on a phone, where the canvas is drawn
// small.
func TextScale() float32 {
	if Touch {
		return 1.5
	}
	return 1
}

// Edge is how far panels stay from the screen edge: they run out to it.
const Edge = 0

// Pad is the one gap everywhere; a shape inside another by Pad has the
// outer radius less Pad (the game's panelRound - Pad = Small).
const Pad, Small = 24, 12

// ButtonH is how tall a button is on the Mac, and ButtonGap the air
// between two that stand side by side.
const ButtonH, ButtonGap = 56, 14

// ScreenCorner is the radius of the screen's rounded corners in window
// pixels; 0 where they are square.
func ScreenCorner() float32 {
	if display.ScreenCorner != nil {
		return display.ScreenCorner()
	}
	return 0
}

// Corner is the screen corner radius on the canvas.
func Corner() float32 {
	scale, _ := ViewScale()
	return ScreenCorner() / scale
}

// Corners are the radii of a shape's corners: top left, top right, bottom
// right, bottom left.
type Corners [4]float32

// Fit gives a shape in a screen corner the radius that runs alongside the
// screen's own, and a shape inset by pad inside that one the radius
// inside it.
func Fit(pad float32) float32 {
	return max(12, Corner()-Edge-pad)
}

// ScreenCorners gives a rectangle the corner radii that follow the
// screen's rounded corners where it lies near one, and small ones
// elsewhere.
func ScreenCorners(r rl.Rectangle) Corners {
	return ScreenCornersOr(r, Small)
}

// ScreenCornersOr is ScreenCorners with base as the radius away from the
// screen corners.
func ScreenCornersOr(r rl.Rectangle, base float32) Corners {
	return CornersIn(r, base, Corner(), ScreenWidth, ScreenHeight)
}

// CornersIn is ScreenCornersOr on a canvas W wide and H high whose own
// corners have the radius R.
func CornersIn(r rl.Rectangle, base, R, W, H float32) Corners {
	return cornersAlong(r, base, base, R, W, H)
}

// ConcentricCorners gives a rectangle corners that run alongside the
// screen's where it lies in a screen corner: as far from the edges as the
// radius is less than the screen's (the same distance on both edges, or it
// cannot be concentric); base elsewhere. Unlike ScreenCornersOr it may
// give less than base in a screen corner, down to 4.
func ConcentricCorners(r rl.Rectangle, base float32) Corners {
	return cornersAlong(r, base, 4, Corner(), ScreenWidth, ScreenHeight)
}

// cornersAlong gives the corners of r that lie in a corner of a canvas,
// W wide and H high with corners of radius R, the radius that runs
// alongside it, but no less than least; its other corners have base.
func cornersAlong(r rl.Rectangle, base, least, R, W, H float32) Corners {
	near := func(dx, dy float32) float32 {
		if dx < R && dy < R {
			return max(least, R-max(dx, dy))
		}
		return base
	}
	right := W - (r.X + r.Width)
	bottom := H - (r.Y + r.Height)
	return Corners{near(r.X, r.Y), near(right, r.Y), near(right, bottom),
		near(r.X, bottom)}
}

// DrawShape fills a rectangle whose corners each have their own radius.
func DrawShape(r rl.Rectangle, c Corners, color rl.Color) {
	// as in CSS: when two corners on one side would overlap, all shrink
	// alike
	f := min(1, r.Width/max(1, c[0]+c[1]), r.Width/max(1, c[3]+c[2]),
		r.Height/max(1, c[0]+c[3]), r.Height/max(1, c[1]+c[2]))
	for i := range c {
		c[i] *= f
	}
	centres := [4]rl.Vector2{
		{X: r.X + c[0], Y: r.Y + c[0]},
		{X: r.X + r.Width - c[1], Y: r.Y + c[1]},
		{X: r.X + r.Width - c[2], Y: r.Y + r.Height - c[2]},
		{X: r.X + c[3], Y: r.Y + r.Height - c[3]},
	}
	// the outline, corner by corner, clockwise on the screen from the top
	// left
	pts := shapePts[:0]
	for i, cc := range centres {
		for _, u := range cornerArcs[i] {
			p := rl.NewVector2(cc.X+c[i]*u[0], cc.Y+c[i]*u[1])
			pts = append(pts, p)
		}
	}
	// a fan round the middle: each triangle is the middle and two outline
	// points, the later one first (mid, pts[i+1], pts[i]), so the outline
	// goes round backwards, closing where it began
	fan := shapeTris[:0]
	fan = append(fan, rl.NewVector2(r.X+r.Width/2, r.Y+r.Height/2), pts[0])
	for i := len(pts) - 1; i >= 0; i-- {
		fan = append(fan, pts[i])
	}
	DrawFan(fan, color)
	shapePts, shapeTris = pts, fan
}

// DrawBand fills the bottom edge of a rounded shape, h high, from the left
// up to the share f of its width: a progress bar that is part of the
// container, following its bottom corners.
func DrawBand(r rl.Rectangle, c Corners, h, f float32, color rl.Color) {
	if f <= 0 {
		return
	}
	bottom, top := r.Y+r.Height, r.Y+r.Height-h
	left, right := r.X, r.X+r.Width
	bl, br := c[3], c[2]
	// arc is how far up a quarter circle of radius rad is, dx in from its
	// end
	arc := func(rad, dx float32) float32 {
		return float32(math.Sqrt(float64(max(0, rad*rad-dx*dx))))
	}
	// the lower edge of the shape at x
	edge := func(x float32) float32 {
		switch {
		case x < left+bl:
			return bottom - bl + arc(bl, left+bl-x)
		case x > right-br:
			return bottom - br + arc(br, x-(right-br))
		}
		return bottom
	}
	end := left + r.Width*min(1, f)
	const step = 2
	// between the corners the lower edge is straight: there the steps go
	// as one, to the last step short of the right corner
	steps := math.Floor(float64((min(right-br, end) - left) / step))
	flatEnd := left + float32(steps)*step
	tris := shapeTris[:0]
	var x2 float32 // where this step ends: set first thing in the loop
	for x := left; x < end; x = x2 {
		x2 = min(x+step, end)
		if x >= left+bl && flatEnd > x2 {
			x2 = flatEnd
		}
		y1, y2 := max(top, edge(x)), max(top, edge(x2))
		if y1 <= top && y2 <= top {
			continue
		}
		a, b := rl.NewVector2(x, top), rl.NewVector2(x2, top)
		cc, d := rl.NewVector2(x2, y2), rl.NewVector2(x, y1)
		tris = append(tris, a, d, cc, a, cc, b) // counter-clockwise
	}
	DrawTriangles(tris, color)
	shapeTris = tris
}

// cornerArcs are the points of each corner's quarter circle, of radius 1:
// eleven of them, 9° apart, clockwise on the screen from the top left. The
// same every time, so worked out once.
var cornerArcs = func() (arcs [4][11][2]float32) {
	start := [4]float64{180, 270, 0, 90}
	for i := range arcs {
		for k := range arcs[i] {
			a := (start[i] + float64(k)*9) * math.Pi / 180
			x, y := math.Cos(a), math.Sin(a)
			arcs[i][k] = [2]float32{float32(x), float32(y)}
		}
	}
	return
}()

// shapePts and shapeTris are kept from shape to shape, so drawing a frame
// makes no new lists. Drawing happens on one thread only.
var shapePts, shapeTris []rl.Vector2
