package game

import (
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The game is laid out on a canvas 800 high (the Mac: 1200 × 800). On a phone
// the short side of the screen is 800 and the long side follows the screen,
// so it fits in any direction the phone is held.

// WindowSize is the size of the window in pixels. The Android build sets it,
// since raylib there does not follow the phone when it turns.
var WindowSize = func() (float32, float32) {
	return float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
}

// FitScreen shapes the canvas to the window. It runs every frame.
func FitScreen() {
	sw, sh := WindowSize()
	if sw <= 0 || sh <= 0 {
		return
	}
	switch {
	case !touch:
		ScreenWidth, ScreenHeight = max(1200, 800*sw/sh), 800
	case sw >= sh:
		ScreenWidth, ScreenHeight = 800*sw/sh, 800
	default:
		ScreenWidth, ScreenHeight = 800, 800*sh/sw
	}
	if touch {
		// in the top left corner, its outer corner alongside the screen's
		backButton = header(false).back
		backButton.onPanel = false
	}
}

func portrait() bool { return ScreenHeight > ScreenWidth }

func viewScale() (scale float32, offset rl.Vector2) {
	sw, sh := WindowSize()
	scale = min(sw/ScreenWidth, sh/ScreenHeight)
	offset = rl.NewVector2((sw-ScreenWidth*scale)/2, (sh-ScreenHeight*scale)/2)
	return
}

func viewCamera() rl.Camera2D {
	scale, offset := viewScale()
	return rl.Camera2D{Offset: offset, Zoom: scale}
}

// beginView draws on the canvas. On a phone the projection is set from the
// real window size, which raylib does not update when the phone turns.
func beginView() {
	if touch {
		w, h := WindowSize()
		rl.Viewport(0, 0, int32(w), int32(h))
		rl.MatrixMode(rl.Projection)
		rl.LoadIdentity()
		rl.Ortho(0, float64(w), float64(h), 0, 0, 1)
		rl.MatrixMode(rl.Modelview)
	}
	rl.BeginMode2D(viewCamera())
}

// mousePos is the pointer (or finger) position on the canvas.
func mousePos() rl.Vector2 {
	p := rl.GetMousePosition()
	scale, offset := viewScale()
	return rl.NewVector2((p.X-offset.X)/scale, (p.Y-offset.Y)/scale)
}

// escape is Esc on a keyboard and the back gesture on a phone.
func escape() bool {
	return rl.IsKeyPressed(rl.KeyEscape) || rl.IsKeyPressed(rl.KeyBack)
}

// textScale makes text larger on a phone, where the canvas is drawn small.
func textScale() float32 {
	if touch {
		return 1.5
	}
	return 1
}

// ---- the exercise screen on a phone ----

const edge = 0 // panels run out to the screen edge

// ScreenCorner is the radius of the screen's rounded corners in window
// pixels; the Android build reads it from the phone.
var ScreenCorner = func() float32 { return 0 }

// corner is the screen corner radius on the canvas.
func corner() float32 {
	scale, _ := viewScale()
	return ScreenCorner() / scale
}

// corners are the radii of a shape's corners: top left, top right, bottom
// right, bottom left.
type corners [4]float32

// fit gives a shape in a screen corner the radius that runs alongside the
// screen's own, and a shape inset by pad inside that one the radius inside it.
func fit(pad float32) float32 {
	return max(12, corner()-edge-pad)
}

// screenCorners gives a rectangle the corner radii that follow the screen's
// rounded corners where it lies near one, and small ones elsewhere.
func screenCorners(r rl.Rectangle) corners { return screenCornersOr(r, small) }

// screenCornersOr is screenCorners with base as the radius away from the screen corners.
func screenCornersOr(r rl.Rectangle, base float32) corners {
	R := corner()
	near := func(dx, dy float32) float32 {
		if dx < R && dy < R {
			return max(base, R-max(dx, dy))
		}
		return base
	}
	right, bottom := ScreenWidth-(r.X+r.Width), ScreenHeight-(r.Y+r.Height)
	return corners{near(r.X, r.Y), near(right, r.Y), near(right, bottom), near(r.X, bottom)}
}

// drawShape fills a rectangle whose corners each have their own radius.
func drawShape(r rl.Rectangle, c corners, color rl.Color) {
	// as in CSS: when two corners on one side would overlap, all shrink alike
	f := min(1, r.Width/max(1, c[0]+c[1]), r.Width/max(1, c[3]+c[2]), r.Height/max(1, c[0]+c[3]), r.Height/max(1, c[1]+c[2]))
	for i := range c {
		c[i] *= f
	}
	centres := [4]rl.Vector2{
		{X: r.X + c[0], Y: r.Y + c[0]},
		{X: r.X + r.Width - c[1], Y: r.Y + c[1]},
		{X: r.X + r.Width - c[2], Y: r.Y + r.Height - c[2]},
		{X: r.X + c[3], Y: r.Y + r.Height - c[3]},
	}
	// the outline, corner by corner, clockwise on the screen from the top left
	start := [4]float64{180, 270, 0, 90}
	var pts []rl.Vector2
	for i, cc := range centres {
		for k := 0; k <= 10; k++ {
			a := (start[i] + float64(k)*9) * math.Pi / 180
			pts = append(pts, rl.NewVector2(cc.X+c[i]*float32(math.Cos(a)), cc.Y+c[i]*float32(math.Sin(a))))
		}
	}
	mid := rl.NewVector2(r.X+r.Width/2, r.Y+r.Height/2)
	for i := range pts {
		a, b := pts[i], pts[(i+1)%len(pts)]
		rl.DrawTriangle(mid, b, a, color)
	}
}

// phoneLayout places the parts of the exercise screen. Panels run out to the
// screen edges: a header along the top with the back button and the stars in
// its two corners, and a dock along the bottom with the piano and the
// controls. Their outer corners are the screen's own; the buttons in the
// corners follow the same curve one gap inside. Nothing is placed under the
// camera hole. Lying down, staff and answers share the band between the
// panels side by side; upright, they stack.
type phoneLayout struct {
	staff                rl.Rectangle
	feedbackX, feedbackY float32
	panel, answers       rl.Rectangle
	feed                 rl.Rectangle // the feedback container
	feedOwn              bool         // the feedback floats in a board of its own
	answerCols           int
	dock                 rl.Rectangle
	dockCorners          corners
	replay, next, mode   button
	piano                rl.Rectangle
	pianoTop             float32      // where the piano's back is
	pianoView            rl.Rectangle // where the 3D piano is drawn: over the dock and past it
	head                 headerLayout
}

// headerLayout is the panel along the top edge.
type headerLayout struct {
	panel          rl.Rectangle
	corners        corners
	back, stars    button
	titleX, titleY float32
}

// one gap everywhere; a shape inside another by pad has the outer radius less pad (panelRound - pad = small)
const pad, small, panelRound, margin2 = 24, 12, 36, 24

// the header text: title, the line under it, and the space between
const titleSize, subSize, titleGap = 32, 20, 8

// headerSub is the line under the header title as last drawn, and
// measureText measures text as drawn; with them the header fits its lines.
var (
	headerSub   string
	measureText func(s string, size float32) float32
)

// subLines is how many lines g.wrapped breaks s into at the given width.
func subLines(s string, size, width float32) int {
	if measureText == nil || s == "" {
		return 1
	}
	n, line := 1, ""
	for _, word := range strings.Fields(s) {
		c := word
		if line != "" {
			c = line + " " + word
		}
		if line != "" && measureText(c, size) > width {
			n++
			c = word
		}
		line = c
	}
	return n
}

// headerH is the height of the header panel lying down.
const headerH = 140

// Cutout is the camera hole in window pixels: left, top, right, bottom; all
// zero when there is none. The Android build reads it from the phone.
var Cutout = func() [4]float32 { return [4]float32{} }

// cutout is the camera hole on the canvas, widened by a gap.
func cutout() (rl.Rectangle, bool) {
	c := Cutout()
	if c[2] <= c[0] || c[3] <= c[1] {
		return rl.Rectangle{}, false
	}
	scale, offset := viewScale()
	return rl.NewRectangle((c[0]-offset.X)/scale-pad, (c[1]-offset.Y)/scale-pad, (c[2]-c[0])/scale+2*pad, (c[3]-c[1])/scale+2*pad), true
}

// clear narrows r so it keeps out of the camera hole, from the side the hole is on.
func clear(r rl.Rectangle) rl.Rectangle {
	c, ok := cutout()
	if !ok || !rl.CheckCollisionRecs(r, c) {
		return r
	}
	if c.X+c.Width/2 < ScreenWidth/2 {
		right := r.X + r.Width
		r.X = max(r.X, c.X+c.Width)
		r.Width = right - r.X
	} else {
		r.Width = min(r.X+r.Width, c.X) - r.X
	}
	return r
}

// header lays out the top panel. Upright, the camera hole sits in the top
// edge between the two corner buttons, and the title has a row below them.
// header lays out the top panel; withMode leaves room for the direction
// button in the top right corner, else the stars take that corner.
func header(withMode bool) headerLayout {
	var h headerLayout
	W := ScreenWidth
	inner := fit(pad)
	rowH := float32(headerH)
	if portrait() {
		if c, ok := cutout(); ok {
			rowH = max(rowH, c.Y+c.Height+pad)
		}
	}
	h.back = button{rect: rl.NewRectangle(pad, pad, 110, rowH-2*pad), label: "‹", corners: corners{inner, small, small, small}, onPanel: true}
	if portrait() || !withMode {
		h.stars = button{rect: rl.NewRectangle(W-pad-160, pad, 160, rowH-2*pad), corners: corners{small, inner, small, small}, onPanel: true}
	}
	if portrait() {
		// under the buttons: the title and up to two lines under it, then the common gap
		// the gap under the buttons is pad; the same gap under the last line
		ts := textScale()
		h.titleX, h.titleY = margin2+28, rowH
		lines := max(1, subLines(headerSub, subSize, W-h.titleX-pad))
		h.panel = rl.NewRectangle(0, 0, W, rowH+titleSize*ts+titleGap+(float32(lines-1)*1.3+1)*subSize*ts+pad)
	} else {
		if withMode {
			h.stars = button{rect: rl.NewRectangle(W-pad-200-pad-150, pad, 150, rowH-2*pad), corners: corners{small, small, small, small}, onPanel: true}
		}
		h.panel = rl.NewRectangle(0, 0, W, rowH)
		h.titleX = h.back.rect.X + h.back.rect.Width + pad
		// the title and the line under it, as one block, centred in the bar
		h.titleY = (rowH - (titleSize+subSize)*textScale() - titleGap) / 2
	}
	h.corners = corners{corner(), corner(), panelRound, panelRound}
	return h
}

func (g *Game) phone() phoneLayout {
	var l phoneLayout
	W, H := ScreenWidth, ScreenHeight
	n := max(1, len(g.lesson.Choices))
	l.head = header(g.free())
	headerBottom := l.head.panel.Y + l.head.panel.Height + pad
	outer, inner := corner(), fit(pad)
	l.dockCorners = corners{panelRound, panelRound, outer, outer}
	if !portrait() {
		const dockH, col = 260, 210
		l.dock = rl.NewRectangle(0, H-dockH, W, dockH)
		y, h := l.dock.Y+pad, float32(dockH-2*pad)
		l.replay = button{rect: rl.NewRectangle(pad, y, col, h), label: "Spel om att", corners: corners{small, small, small, inner}, onPanel: true}
		l.next = button{rect: rl.NewRectangle(W-pad-col, y, col, h), label: "Neste", corners: corners{small, small, inner, small}, onPanel: true}
		px := l.replay.rect.X + col + pad
		l.piano = rl.NewRectangle(px, y, l.next.rect.X-pad-px, h)
		l.mode = button{rect: rl.NewRectangle(W-pad-200, pad, 200, headerH-2*pad), corners: corners{small, fit(pad), small, small}, onPanel: true}
		// the piano stands well back, over the dock's top edge; above it,
		// the staff on the left and the answer panel, with the feedback at
		// its top, on the right
		l.pianoTop = l.dock.Y - 56
		top, bottom := headerBottom, l.pianoTop-pad
		half := (W - 2*margin2 - pad) / 2
		l.panel = clear(rl.NewRectangle(W-margin2-half, top, half, bottom-top))
		l.answerCols = 4
		// the hidden-note band is the staff's full height: keep a clear gap
		// between it and the piano's back edge
		// the gap from the drawn back of the piano up to the panels is the
		// same as from the panels up to the header
		view := pianoViewTo(l.piano.X, l.piano.Width, l.pianoTop, l.piano.Y+l.piano.Height)
		bottom = pianoBackY(view) - pad
		// the right column: the feedback in a container of its own, the
		// answers under it; the staff keeps the whole left column
		// the staff column is only as wide as the staff at full height; the
		// right column gets the rest
		left := min(half, (g.staffWidth()+40)*min(2.2, (bottom-top)/(staffBlockBottom-staffBlockTop)))
		right := W - 2*margin2 - pad - left
		// the feedback floats at the top over the header, above the answers;
		// the answers have the whole right column
		l.feed = rl.NewRectangle(W-margin2-right, pad, right, feedH())
		l.panel = clear(rl.NewRectangle(W-margin2-right, top, right, bottom-top))
		g.placeStaff(&l, clear(rl.NewRectangle(margin2, top, left, bottom-top)))
		l.feedOwn = true
		// many answers lie in two wide rows, so each stays tall enough to tap
		if n > 8 {
			l.answerCols = (n + 1) / 2
		}
	} else {
		const ctrlH = 100
		pianoH := min(440, H*0.26)
		dockH := pad + ctrlH + pad + pianoH + pad
		l.dock = rl.NewRectangle(0, H-dockH, W, dockH)
		y := l.dock.Y + pad
		w := (W - 4*pad) / 3
		l.replay = button{rect: rl.NewRectangle(pad, y, w, ctrlH), label: "Spel om att", corners: corners{small, small, small, small}, onPanel: true}
		l.mode = button{rect: rl.NewRectangle(pad+w+pad, y, w, ctrlH), corners: corners{small, small, small, small}, onPanel: true}
		l.next = button{rect: rl.NewRectangle(pad+2*(w+pad), y, w, ctrlH), label: "Neste", corners: corners{small, small, small, small}, onPanel: true}
		if !g.free() {
			// utan retningsknapp: dei to knappane deler raden, utan hol i midten
			w2 := (W - 3*pad) / 2
			l.replay.rect.Width = w2
			l.next.rect = rl.NewRectangle(pad+w2+pad, y, w2, ctrlH)
		}
		l.piano = rl.NewRectangle(pad, y+ctrlH+pad, W-2*pad, pianoH)
		l.pianoTop = l.piano.Y - pad // the controls lie in the dock above it
		l.answerCols = 3
		rows := float32((n + 2) / 3)
		ph := feedH() + pad + rows*72 + (rows-1)*pad
		l.panel = rl.NewRectangle(margin2, l.dock.Y-pad-ph, W-2*margin2, ph)
		l.feed = rl.NewRectangle(l.panel.X, l.panel.Y, l.panel.Width, feedH()-pad/2)
		g.placeStaff(&l, rl.NewRectangle(margin2, headerBottom, W-2*margin2, l.panel.Y-pad-headerBottom))
	}
	// the feedback at the top of the answer panel, the answers under it
	l.feedbackX, l.feedbackY = l.feed.X+l.feed.Width/2, l.feed.Y+pad
	if l.feedOwn {
		l.answers = rl.NewRectangle(l.panel.X+pad, l.panel.Y+pad, l.panel.Width-2*pad, l.panel.Height-2*pad)
	} else {
		l.answers = rl.NewRectangle(l.panel.X+pad, l.feed.Y+l.feed.Height, l.panel.Width-2*pad, l.panel.Y+l.panel.Height-pad-(l.feed.Y+l.feed.Height))
	}
	l.pianoView = pianoViewTo(l.piano.X, l.piano.Width, l.pianoTop, l.piano.Y+l.piano.Height) // the drawn front edge lines up with the bottom of the buttons
	return l
}

// The staff with its notes, high and low, takes up about y 150 to 370 of
// the canvas.
const staffBlockTop, staffBlockBottom = 156, 364

// staffZoom is how much larger the staff is drawn to fill the area.
func (g *Game) staffZoom(area rl.Rectangle) float32 {
	return min(2.2, area.Height/(staffBlockBottom-staffBlockTop), area.Width/(g.staffWidth()+40))
}

// placeStaff centres the staff and the feedback under it, as one group, in area.
func (g *Game) placeStaff(l *phoneLayout, area rl.Rectangle) {
	h := g.staffZoom(area) * (staffBlockBottom - staffBlockTop)
	l.staff = rl.NewRectangle(area.X, area.Y+(area.Height-h)/2, area.Width, h)
}

// feedH is the height of the feedback container: two lines of text with the
// common gap above and below.
func feedH() float32 { return 2*pad + (feedSize+lineSize)*textScale() + lineGap }

// the feedback's text sizes and the space between its two lines
const feedSize, lineSize, lineGap = 26, 20, 8

// feedLine2 is where the feedback's second line starts.
func feedLine2(y float32) float32 { return y + feedSize*textScale() + lineGap }

// phoneChoices lays the answer buttons out on the answer panel, filling it.
func (g *Game) phoneChoices(n int) []rl.Rectangle {
	l := g.phone()
	cols := l.answerCols
	rows := (n + cols - 1) / cols
	const gap = pad
	h := min(96, (l.answers.Height-float32(rows-1)*gap)/float32(rows))
	top := l.answers.Y + (l.answers.Height-(float32(rows)*h+float32(rows-1)*gap))/2
	w := (l.answers.Width - float32(cols-1)*gap) / float32(cols)
	out := make([]rl.Rectangle, n)
	for i := range out {
		row := i / cols
		inRow := cols
		if row == rows-1 {
			inRow = n - row*cols
		}
		left := l.answers.X + (l.answers.Width-(float32(inRow)*w+float32(inRow-1)*gap))/2
		out[i] = rl.NewRectangle(left+float32(i%cols)*(w+gap), top+float32(row)*(h+gap), w, h)
	}
	return out
}

// shade makes a colour darker (f < 1) or lighter (f > 1).
func shade(c rl.Color, f float32) rl.Color {
	ch := func(v uint8) uint8 { return uint8(min(255, float32(v)*f)) }
	return rl.NewColor(ch(c.R), ch(c.G), ch(c.B), c.A)
}
