package game

import (
	"gehoer/internal/units"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The game is laid out on a canvas 800 high (the Mac: 1200 × 800). On a phone
// the short side of the screen is 800 and the long side follows the screen,
// so it fits in any direction the phone is held.

// DrawScale is how many real pixels each pixel of WindowSize is. On a Retina
// Mac the window is measured in points and drawn at twice that; where
// WindowSize is already in pixels (the phone, the tools) it is 1.
var DrawScale = func() float32 {
	if sw := rl.GetScreenWidth(); sw > 0 {
		return float32(rl.GetRenderWidth()) / float32(sw)
	}
	return 1
}

// PointScale is how many pixels a pointer point is: 2 on a Retina Mac
// window drawn at full resolution (the layout tool), else 1.
var PointScale = func() float32 { return 1 }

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
	} else {
		backButton = button{} // the Mac has none: Escape goes back, and the corner is the title's
	}
}

func portrait() bool { return ScreenHeight > ScreenWidth }

func viewScale() (scale float32, offset rl.Vector2) {
	sw, sh := WindowSize()
	scale = min(sw/ScreenWidth, sh/ScreenHeight)
	offset = rl.NewVector2((sw-ScreenWidth*scale)/2, (sh-ScreenHeight*scale)/2)
	return
}

// shake moves the picture for a moment after a wrong answer.
var shake rl.Vector2

func viewCamera() rl.Camera2D {
	scale, offset := viewScale()
	offset = rl.NewVector2(offset.X+shake.X*scale, offset.Y+shake.Y*scale)
	return rl.Camera2D{Offset: offset, Zoom: scale}
}

// OwnProjection has the game set the projection from WindowSize every
// frame, as on a phone: in a browser raylib does not always follow the
// canvas when the window changes size. The web build sets it.
var OwnProjection = false

// beginView draws on the canvas. On a phone the projection is set from the
// real window size, which raylib does not update when the phone turns.
func beginView() {
	if touch || OwnProjection {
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
	p = rl.NewVector2(p.X*PointScale(), p.Y*PointScale())
	scale, offset := viewScale()
	return rl.NewVector2((p.X-offset.X)/scale, (p.Y-offset.Y)/scale)
}

// escape is Esc on a keyboard and the back gesture on a phone.
func escape() bool {
	return keyHit(rl.KeyEscape) || keyHit(rl.KeyBack) || frameBack
}

// The back gesture of a phone, and the browser's back. Back, set where
// there is one, tells whether one has come since the last frame; it goes
// back a screen, as Esc does. WantBack tells the platform whether there is
// a screen to go back from: on the home screen there is none, and the
// gesture leaves the game, as it leaves any app or page.
var (
	Back      func() bool
	WantBack  func(bool)
	frameBack bool // a back came this frame
	wantsBack bool // what WantBack was last told
)

// readBack takes this frame's back, before the screens look for it.
func readBack() { frameBack = Back != nil && Back() }

// offerBack tells the platform, after the frame, whether the game now has
// a screen to go back from. A back taken is told again: the browser has
// used up its step.
func (g *core) offerBack() {
	if WantBack == nil {
		return
	}
	// a group's own home goes back to the home screen
	want := g.screen != screenHome || g.homeGroup >= 0 || g.atPerformance
	if want != wantsBack || frameBack {
		wantsBack = want
		WantBack(want)
	}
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

// concentricCorners gives a rectangle corners that run alongside the
// screen's where it lies in a screen corner: as far from the edges as the
// radius is less than the screen's (the same distance on both edges, or it
// cannot be concentric); base elsewhere.
func concentricCorners(r rl.Rectangle, base float32) corners {
	R := corner()
	near := func(dx, dy float32) float32 {
		if dx < R && dy < R {
			return max(4, R-max(dx, dy))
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
	pts := shapePts[:0]
	for i, cc := range centres {
		for _, u := range cornerArcs[i] {
			pts = append(pts, rl.NewVector2(cc.X+c[i]*u[0], cc.Y+c[i]*u[1]))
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
	drawFan(fan, color)
	shapePts, shapeTris = pts, fan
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
	staffSnap            float32 // added to the staff's width (staff units), so its end sits on a key's line
	feedbackX, feedbackY float32
	panel, answers       rl.Rectangle
	feed                 rl.Rectangle // the feedback container
	feedOwn              bool         // the feedback floats in a board of its own
	feedPanel            bool         // upright: the feedback on a panel of its own, above the answers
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
	subX, subY     float32 // the line under the title, where it stands apart (menuHeader)
}

// one gap everywhere; a shape inside another by pad has the outer radius less pad (panelRound - pad = small)
const pad, small, margin2 = 24, 12, 24

// panelRound is a fifth over pad: 35.96
const panelRound = pad * fifth

// the header text: title, the line under it, and the space between
const titleSize, subSize, titleGap = 32, 20, 8

// menuTitleSize is a menu page's title when no line stands under it: it
// takes the room the line would have had.
const menuTitleSize = labelSize * minorSixth // a minor sixth: 44.4

// headTitleSize is the size of the header's title this frame.
func headTitleSize() float32 {
	if headerBig {
		return menuTitleSize
	}
	return titleSize
}

// headerSub is the line under the header title as last drawn, and
// measureText measures text as drawn; with them the header fits its lines.
var (
	headerSub   string
	headerNoSub bool // the header has the title alone, no line under it
	headerBig   bool // a menu page with the title alone: the title is larger
	measureText func(s string, size float32) float32
)

// subLines is how many lines g.wrapped breaks s into at the given width.
func subLines(s string, size, width float32) int {
	if measureText == nil {
		return 1
	}
	return max(1, len(wrapLines(s, size, width)))
}

// wrapLines breaks s into lines no wider than width at size, a word at a
// time. A text is asked for every frame, for its height and to be drawn:
// it is broken once, and kept.
func wrapLines(s string, size, width float32) []string {
	key := lineKey{s, size, width, textScale(), langName()}
	if l, ok := wrapped[key]; ok {
		return l
	}
	if len(wrapped) > 256 {
		wrapped = map[lineKey][]string{}
	}
	var lines []string
	line := ""
	for _, word := range strings.Fields(s) {
		c := word
		if line != "" {
			c = line + " " + word
		}
		if line != "" && measureText(c, size) > width {
			lines = append(lines, line)
			c = word
		}
		line = c
	}
	if line != "" {
		lines = append(lines, line)
	}
	wrapped[key] = lines
	return lines
}

// lineKey names a text broken into lines: the text, its size and width,
// and what changes how wide it is drawn: the text scale and the language.
type lineKey struct {
	s               string
	size, width, ts float32
	lang            string
}

var wrapped = map[lineKey][]string{}

// headerH is the height of the header panel lying down.
const headerH = controlH * tritone // a tritone over a control: 141.4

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
	if mid := c.X + c.Width/2; mid > ScreenWidth/4 && mid < ScreenWidth*3/4 {
		return r // a hole in the top or bottom edge, upright or upside down: not at a side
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
		// only a hole in the top edge: upside down it sits at the bottom
		if c, ok := cutout(); ok && c.Y < rowH {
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
		h.panel = rl.NewRectangle(0, 0, W, rowH+headTitleSize()*ts+titleGap+(float32(lines-1)*1.3+1)*subSize*ts+pad)
		if headerNoSub {
			h.panel.Height = rowH + headTitleSize()*ts + pad
		}
	} else {
		if withMode {
			h.stars = button{rect: rl.NewRectangle(W-pad-200-pad-150, pad, 150, rowH-2*pad), corners: corners{small, small, small, small}, onPanel: true}
		}
		h.panel = rl.NewRectangle(0, 0, W, rowH)
		h.titleX = h.back.rect.X + h.back.rect.Width + pad
		// the title and the line under it, as one block, centred in the bar
		h.titleY = (rowH - (titleSize+subSize)*textScale() - titleGap) / 2
		if headerNoSub {
			h.titleY = (rowH - headTitleSize()*textScale()) / 2
		}
	}
	h.corners = corners{corner(), corner(), panelRound, panelRound}
	return h
}

func (g *Game) phone() phoneLayout {
	var l phoneLayout
	W, H := ScreenWidth, ScreenHeight
	n := max(1, len(g.lesson.Choices))
	l.head = header(g.mode == modeFree)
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
		// The answer panel stands as far from every grey surface round it
		// as from the others: the header, the staff's lines, the phone's
		// side and the dock. The piano is not measured from: it fits in
		// under the panel, a little room below it.
		top, bottom := headerBottom, l.dock.Y-pad
		l.pianoTop = bottom
		half := (W - 2*margin2 - pad) / 2
		l.answerCols = 4
		// the right column: the feedback in a container of its own, the
		// answers under it; the staff keeps the whole left column
		// the staff column is only as wide as the staff at full height; the
		// right column gets the rest
		left := min(half, (g.staffWidth()+40)*min(2.2, (bottom-top)/(staffBlockBottom-staffBlockTop)))
		right := W - 2*margin2 - pad - left
		// the feedback is lines on the stave, at the top of its column; the
		// answers have the whole panel
		// the staff's column keeps a little room each side of its lines
		// (about 17 at the staff's scale beyond its lines); the panel reaches into that on its
		// side, so it stands as far from the lines' end as it does from
		// the header
		reach := 17 * min(2.2, (bottom-top)/(staffBlockBottom-staffBlockTop))
		l.panel = clear(rl.NewRectangle(W-margin2-right-reach, top, right+reach, bottom-top))
		// lying down, height is scarce: the staff keeps all of its column,
		// and the feedback lines lie over the top of it, on the stave
		staffCol := clear(rl.NewRectangle(margin2, top, left, bottom-top))
		g.placeStaff(&l, staffCol)
		l.feed = rl.NewRectangle(staffCol.X, staffCol.Y-pad/2, staffCol.Width, feedH())
		l.feedPanel = true
		// many answers lie in two wide rows, so each stays tall enough to tap
		if n > 8 {
			l.answerCols = (n + 1) / 2
		}
	} else {
		// upright: the piano on top in the dock, the drawn case filling its
		// room rail to wood, so no gap stands over it; the controls under it
		// along the bottom of the screen, where the thumbs are, their outer
		// corners running along the screen's
		const ctrlH = 100
		pianoH := min(440, H*0.26)
		// over the piano, room for the gold frame of the bonus round as well
		// (drawBonusFrame), so it stands a whole gap below the answers
		top := float32(pad + bonusFrameRoom)
		dockH := top + pianoH + pad + ctrlH + pad
		l.dock = rl.NewRectangle(0, H-dockH, W, dockH)
		y := H - pad - ctrlH
		row := func(x, w float32) rl.Rectangle { return rl.NewRectangle(x, y, w, ctrlH) }
		w := (W - 4*pad) / 3
		l.replay = button{rect: row(pad, w), label: "Spel om att", onPanel: true}
		l.mode = button{rect: row(pad+w+pad, w), onPanel: true}
		l.next = button{rect: row(pad+2*(w+pad), w), label: "Neste", onPanel: true}
		if g.mode != modeFree {
			// utan retningsknapp: dei to knappane deler raden, utan hol i midten
			w2 := (W - 3*pad) / 2
			l.replay.rect.Width = w2
			l.next.rect = row(pad+w2+pad, w2)
		}
		for _, b := range []*button{&l.replay, &l.mode, &l.next} {
			b.corners = screenCorners(b.rect)
		}
		l.piano = rl.NewRectangle(pad, l.dock.Y+top, W-2*pad, pianoH)
		l.pianoView = pianoBetween(l.piano.X, l.piano.Width, l.piano.Y, l.piano.Y+l.piano.Height)
		// the width may hold the drawn piano lower than its room: the dock
		// shrinks to it, so it stands a gap from the controls as from the top
		if d := pianoDrawn(l.pianoView); d.Height > 0 && d.Height < l.piano.Height {
			short := l.piano.Height - d.Height
			l.dock.Y += short
			l.dock.Height -= short
			l.piano = rl.NewRectangle(l.piano.X, l.piano.Y+short, l.piano.Width, d.Height)
			l.pianoView.Y += l.piano.Y - d.Y // the drawn rail on the room's top
		}
		l.pianoTop = l.piano.Y
		l.answerCols = 3
		// the answers on a panel of their own; above it the feedback, as lines
		// on the paper with no box (as asked, 2026-12-07)
		rows := float32((n + 2) / 3)
		ph := pad + rows*72 + (rows-1)*pad + pad
		if g.circle() {
			// the circle is the panel: as tall as it is wide, when
			// the staff still has room for its one note above it
			room := l.dock.Y - pad - headerBottom - pad
			ph = min(W-2*margin2, room-300)
		}
		l.panel = rl.NewRectangle(margin2, l.dock.Y-pad-ph, W-2*margin2, ph)
		// the staff has all the room above the answers; there are no written
		// lines (only listening names what it plays, over the top of it)
		g.placeStaff(&l, rl.NewRectangle(margin2, headerBottom, W-2*margin2, l.panel.Y-pad-headerBottom))
		l.feed = rl.NewRectangle(margin2, headerBottom-pad/2, W-2*margin2, feedH())
		l.feedPanel = true
	}
	// the feedback at the top of the answer panel, the answers under it
	l.feedbackX, l.feedbackY = l.feed.X+l.feed.Width/2, l.feed.Y+pad
	if l.feedOwn || l.feedPanel {
		l.answers = rl.NewRectangle(l.panel.X+pad, l.panel.Y+pad, l.panel.Width-2*pad, l.panel.Height-2*pad)
	} else {
		l.answers = rl.NewRectangle(l.panel.X+pad, l.feed.Y+l.feed.Height, l.panel.Width-2*pad, l.panel.Y+l.panel.Height-pad-(l.feed.Y+l.feed.Height))
	}
	if portrait() {
		return l // the piano is placed with the dock
	}
	// lying down, a little lower and so a little smaller: room between its
	// rail and the band over the hidden notes, which turns gold
	viewTop := l.pianoTop + pianoRoomLying()
	l.pianoView = pianoViewTo(l.piano.X, l.piano.Width, viewTop, l.piano.Y+l.piano.Height) // the drawn front edge lines up with the bottom of the buttons
	if !portrait() {
		g.snapStaffEnd(&l)
	}
	return l
}

// snapStaffEnd moves the staff's right end a little, onto the nearest line
// between two keys drawn on up towards the piano's vanishing point, so the
// staff seems cast up from the keys. The left end, with the clef, stays.
func (g *Game) snapStaffEnd(l *phoneLayout) {
	v := l.pianoView
	if v.Width <= 0 || v.Height <= 0 || l.staff.Height <= 0 {
		return
	}
	zoom := l.staff.Height / (staffBlockBottom - staffBlockTop)
	mid := float32(staffBlockTop+staffBlockBottom) / 2
	width := g.staffWidth()
	endX := l.staff.X + l.staff.Width/2 + width/2*zoom
	// the staff's middle line, on the canvas
	y := l.staff.Y + l.staff.Height/2 + (300-units.StaffSpacesToPixels(2)-mid)*zoom
	const H = 1000
	aspect := v.Width / v.Height
	W := int32(H * aspect)
	cam := pianoCamera(aspect)
	at := func(x, z float32) rl.Vector2 {
		p := rl.GetWorldToScreenEx(rl.NewVector3(x, keyH, z), cam, W, H)
		return rl.NewVector2(v.X+p.X/float32(W)*v.Width, v.Y+p.Y/H*v.Height)
	}
	best := float32(math.MaxFloat32)
	for i := 0; i <= whites(octaves(aspect)); i++ {
		a, b := at(float32(i), -keyLen), at(float32(i), 0)
		if b.Y == a.Y {
			continue
		}
		x := a.X + (b.X-a.X)*(y-a.Y)/(b.Y-a.Y)
		if math.Abs(float64(x-endX)) < math.Abs(float64(best)) {
			best = x - endX
		}
	}
	if math.Abs(float64(best)) > 200 {
		return // no line near
	}
	l.staffSnap = best / zoom
	l.staff.X += best / 2 // the staff is drawn centred: the left end stays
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

// drawBand fills the bottom edge of a rounded shape, h high, from the left
// up to the share f of its width: a progress bar that is part of the
// container, following its bottom corners.
func drawBand(r rl.Rectangle, c corners, h, f float32, color rl.Color) {
	if f <= 0 {
		return
	}
	bottom, top := r.Y+r.Height, r.Y+r.Height-h
	left, right := r.X, r.X+r.Width
	bl, br := c[3], c[2]
	// the lower edge of the shape at x
	edge := func(x float32) float32 {
		switch {
		case x < left+bl:
			dx := left + bl - x
			return bottom - bl + float32(math.Sqrt(float64(max(0, bl*bl-dx*dx))))
		case x > right-br:
			dx := x - (right - br)
			return bottom - br + float32(math.Sqrt(float64(max(0, br*br-dx*dx))))
		}
		return bottom
	}
	end := left + r.Width*min(1, f)
	const step = 2
	// between the corners the lower edge is straight: there the steps go
	// as one, to the last step short of the right corner
	flatEnd := left + float32(math.Floor(float64((min(right-br, end)-left)/step)))*step
	tris := shapeTris[:0]
	for x, x2 := left, left; x < end; x = x2 {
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
		tris = append(tris, a, d, cc, a, cc, b) // counter-clockwise on screen
	}
	drawTriangles(tris, color)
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
			arcs[i][k] = [2]float32{float32(math.Cos(a)), float32(math.Sin(a))}
		}
	}
	return
}()

// shapePts and shapeTris are kept from shape to shape, so drawing a frame
// makes no new lists. Drawing happens on one thread only.
var shapePts, shapeTris []rl.Vector2

// pianoRoomLying is how much lower the piano stands lying down: room
// between its rail and the band over the hidden notes, which turns gold.
func pianoRoomLying() float32 { return dial("telefon.liggjande.pianoluft", 16, 0, 60) }
