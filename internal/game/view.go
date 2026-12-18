package game

import (
	"gehoer/internal/control"
	"gehoer/internal/look"
	"gehoer/internal/piano"
	"gehoer/internal/units"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// FitScreen shapes the canvas to the window. It runs every frame.
func FitScreen() {
	sw, sh := look.WindowSize()
	if sw <= 0 || sh <= 0 {
		return
	}
	switch {
	case !look.Touch:
		look.ScreenWidth, look.ScreenHeight = max(1200, 800*sw/sh), 800
	case sw >= sh:
		look.ScreenWidth, look.ScreenHeight = 800*sw/sh, 800
	default:
		look.ScreenWidth, look.ScreenHeight = 800, 800*sh/sw
	}
	if look.Touch {
		// in the top left corner, its outer corner alongside the screen's
		backButton = header(false).back
		backButton.OnPanel = false
	} else {
		backButton = control.Button{} // the Mac has none: Escape goes back, and the corner is the title's
	}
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
	dockCorners          look.Corners
	replay, next, mode   control.Button
	piano                rl.Rectangle
	pianoTop             float32      // where the piano's back is
	pianoView            rl.Rectangle // where the 3D piano is drawn: over the dock and past it
	head                 headerLayout
}

// headerLayout is the panel along the top edge.
type headerLayout struct {
	panel          rl.Rectangle
	corners        look.Corners
	back, stars    control.Button
	titleX, titleY float32
	subX, subY     float32 // the line under the title, where it stands apart (menuHeader)
}

// margin2 is a second margin, as wide as look.Pad.
const margin2 = 24

// panelRound is a fifth over pad: 35.96
const panelRound = look.Pad * look.Fifth

// the header text: title, the line under it, and the space between
const titleSize, subSize, titleGap = 32, 20, 8

// menuTitleSize is a menu page's title when no line stands under it: it
// takes the room the line would have had.
const menuTitleSize = labelSize * look.MinorSixth // a minor sixth: 44.4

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
	key := lineKey{s, size, width, look.TextScale()}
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
// and the text scale, which changes how wide it is drawn. The language
// changes it too: toggleLang empties wrapped.
type lineKey struct {
	s               string
	size, width, ts float32
}

var wrapped = map[lineKey][]string{}

// headerH is the height of the header panel lying down.
const headerH = controlH * look.Tritone // a tritone over a control: 141.4

// Cutout is the camera hole in window pixels: left, top, right, bottom; all
// zero when there is none. The Android build reads it from the phone.
var Cutout = func() [4]float32 { return [4]float32{} }

// cutout is the camera hole on the canvas, widened by a gap.
func cutout() (rl.Rectangle, bool) {
	c := Cutout()
	if c[2] <= c[0] || c[3] <= c[1] {
		return rl.Rectangle{}, false
	}
	scale, offset := look.ViewScale()
	return rl.NewRectangle((c[0]-offset.X)/scale-look.Pad, (c[1]-offset.Y)/scale-look.Pad, (c[2]-c[0])/scale+2*look.Pad, (c[3]-c[1])/scale+2*look.Pad), true
}

// clear narrows r so it keeps out of the camera hole, from the side the hole is on.
func clear(r rl.Rectangle) rl.Rectangle {
	c, ok := cutout()
	if !ok || !rl.CheckCollisionRecs(r, c) {
		return r
	}
	if mid := c.X + c.Width/2; mid > look.ScreenWidth/4 && mid < look.ScreenWidth*3/4 {
		return r // a hole in the top or bottom edge, upright or upside down: not at a side
	}
	if c.X+c.Width/2 < look.ScreenWidth/2 {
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
	W := look.ScreenWidth
	inner := look.Fit(look.Pad)
	rowH := float32(headerH)
	if look.Portrait() {
		// only a hole in the top edge: upside down it sits at the bottom
		if c, ok := cutout(); ok && c.Y < rowH {
			rowH = max(rowH, c.Y+c.Height+look.Pad)
		}
	}
	h.back = control.Button{Rect: rl.NewRectangle(look.Pad, look.Pad, 110, rowH-2*look.Pad), Label: "‹", Corners: look.Corners{inner, look.Small, look.Small, look.Small}, OnPanel: true}
	if look.Portrait() || !withMode {
		h.stars = control.Button{Rect: rl.NewRectangle(W-look.Pad-160, look.Pad, 160, rowH-2*look.Pad), Corners: look.Corners{look.Small, inner, look.Small, look.Small}, OnPanel: true}
	}
	if look.Portrait() {
		// under the buttons: the title and up to two lines under it, then the common gap
		// the gap under the buttons is pad; the same gap under the last line
		ts := look.TextScale()
		h.titleX, h.titleY = margin2+28, rowH
		lines := max(1, subLines(headerSub, subSize, W-h.titleX-look.Pad))
		h.panel = rl.NewRectangle(0, 0, W, rowH+headTitleSize()*ts+titleGap+(float32(lines-1)*1.3+1)*subSize*ts+look.Pad)
		if headerNoSub {
			h.panel.Height = rowH + headTitleSize()*ts + look.Pad
		}
	} else {
		if withMode {
			h.stars = control.Button{Rect: rl.NewRectangle(W-look.Pad-200-look.Pad-150, look.Pad, 150, rowH-2*look.Pad), Corners: look.Corners{look.Small, look.Small, look.Small, look.Small}, OnPanel: true}
		}
		h.panel = rl.NewRectangle(0, 0, W, rowH)
		h.titleX = h.back.Rect.X + h.back.Rect.Width + look.Pad
		// the title and the line under it, as one block, centred in the bar
		h.titleY = (rowH - (titleSize+subSize)*look.TextScale() - titleGap) / 2
		if headerNoSub {
			h.titleY = (rowH - headTitleSize()*look.TextScale()) / 2
		}
	}
	h.corners = look.Corners{look.Corner(), look.Corner(), panelRound, panelRound}
	return h
}

func (g *Game) phone() phoneLayout {
	var l phoneLayout
	W, H := look.ScreenWidth, look.ScreenHeight
	n := max(1, len(g.lesson.Choices))
	l.head = header(g.mode == modeFree)
	headerBottom := l.head.panel.Y + l.head.panel.Height + look.Pad
	outer, inner := look.Corner(), look.Fit(look.Pad)
	l.dockCorners = look.Corners{panelRound, panelRound, outer, outer}
	if !look.Portrait() {
		const dockH, col = 260, 210
		l.dock = rl.NewRectangle(0, H-dockH, W, dockH)
		y, h := l.dock.Y+look.Pad, float32(dockH-2*look.Pad)
		l.replay = control.Button{Rect: rl.NewRectangle(look.Pad, y, col, h), Label: "Spel om att", Corners: look.Corners{look.Small, look.Small, look.Small, inner}, OnPanel: true}
		l.next = control.Button{Rect: rl.NewRectangle(W-look.Pad-col, y, col, h), Label: "Neste", Corners: look.Corners{look.Small, look.Small, inner, look.Small}, OnPanel: true}
		px := l.replay.Rect.X + col + look.Pad
		l.piano = rl.NewRectangle(px, y, l.next.Rect.X-look.Pad-px, h)
		l.mode = control.Button{Rect: rl.NewRectangle(W-look.Pad-200, look.Pad, 200, headerH-2*look.Pad), Corners: look.Corners{look.Small, look.Fit(look.Pad), look.Small, look.Small}, OnPanel: true}
		// the piano stands well back, over the dock's top edge; above it,
		// the staff on the left and the answer panel, with the feedback at
		// its top, on the right
		// The answer panel stands as far from every grey surface round it
		// as from the others: the header, the staff's lines, the phone's
		// side and the dock. The piano is not measured from: it fits in
		// under the panel, a little room below it.
		top, bottom := headerBottom, l.dock.Y-look.Pad
		l.pianoTop = bottom
		half := (W - 2*margin2 - look.Pad) / 2
		l.answerCols = 4
		// the right column: the feedback in a container of its own, the
		// answers under it; the staff keeps the whole left column
		// the staff column is only as wide as the staff at full height; the
		// right column gets the rest
		left := min(half, (g.staffWidth()+40)*min(2.2, (bottom-top)/(staffBlockBottom-staffBlockTop)))
		right := W - 2*margin2 - look.Pad - left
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
		l.feed = rl.NewRectangle(staffCol.X, staffCol.Y-look.Pad/2, staffCol.Width, feedH())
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
		top := float32(look.Pad + bonusFrameRoom)
		dockH := top + pianoH + look.Pad + ctrlH + look.Pad
		l.dock = rl.NewRectangle(0, H-dockH, W, dockH)
		y := H - look.Pad - ctrlH
		row := func(x, w float32) rl.Rectangle { return rl.NewRectangle(x, y, w, ctrlH) }
		w := (W - 4*look.Pad) / 3
		l.replay = control.Button{Rect: row(look.Pad, w), Label: "Spel om att", OnPanel: true}
		l.mode = control.Button{Rect: row(look.Pad+w+look.Pad, w), OnPanel: true}
		l.next = control.Button{Rect: row(look.Pad+2*(w+look.Pad), w), Label: "Neste", OnPanel: true}
		if g.mode != modeFree {
			// utan retningsknapp: dei to knappane deler raden, utan hol i midten
			w2 := (W - 3*look.Pad) / 2
			l.replay.Rect.Width = w2
			l.next.Rect = row(look.Pad+w2+look.Pad, w2)
		}
		for _, b := range []*control.Button{&l.replay, &l.mode, &l.next} {
			b.Corners = look.ScreenCorners(b.Rect)
		}
		l.piano = rl.NewRectangle(look.Pad, l.dock.Y+top, W-2*look.Pad, pianoH)
		l.pianoView = piano.Between(l.piano.X, l.piano.Width, l.piano.Y, l.piano.Y+l.piano.Height)
		// the width may hold the drawn piano lower than its room: the dock
		// shrinks to it, so it stands a gap from the controls as from the top
		if d := piano.Drawn(l.pianoView); d.Height > 0 && d.Height < l.piano.Height {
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
		ph := look.Pad + rows*72 + (rows-1)*look.Pad + look.Pad
		if g.circle() {
			// the circle is the panel: as tall as it is wide, when
			// the staff still has room for its one note above it
			room := l.dock.Y - look.Pad - headerBottom - look.Pad
			ph = min(W-2*margin2, room-300)
		}
		l.panel = rl.NewRectangle(margin2, l.dock.Y-look.Pad-ph, W-2*margin2, ph)
		// the staff has all the room above the answers; there are no written
		// lines (only listening names what it plays, over the top of it)
		g.placeStaff(&l, rl.NewRectangle(margin2, headerBottom, W-2*margin2, l.panel.Y-look.Pad-headerBottom))
		l.feed = rl.NewRectangle(margin2, headerBottom-look.Pad/2, W-2*margin2, feedH())
		l.feedPanel = true
	}
	// the feedback at the top of the answer panel, the answers under it
	l.feedbackX, l.feedbackY = l.feed.X+l.feed.Width/2, l.feed.Y+look.Pad
	if l.feedOwn || l.feedPanel {
		l.answers = rl.NewRectangle(l.panel.X+look.Pad, l.panel.Y+look.Pad, l.panel.Width-2*look.Pad, l.panel.Height-2*look.Pad)
	} else {
		l.answers = rl.NewRectangle(l.panel.X+look.Pad, l.feed.Y+l.feed.Height, l.panel.Width-2*look.Pad, l.panel.Y+l.panel.Height-look.Pad-(l.feed.Y+l.feed.Height))
	}
	if look.Portrait() {
		return l // the piano is placed with the dock
	}
	// lying down, a little lower and so a little smaller: room between its
	// rail and the band over the hidden notes, which turns gold
	viewTop := l.pianoTop + pianoRoomLying()
	l.pianoView = piano.ViewTo(l.piano.X, l.piano.Width, viewTop, l.piano.Y+l.piano.Height) // the drawn front edge lines up with the bottom of the buttons
	if !look.Portrait() {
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
	cam := piano.Camera(aspect)
	at := func(x, z float32) rl.Vector2 {
		p := rl.GetWorldToScreenEx(rl.NewVector3(x, piano.KeyH, z), cam, W, H)
		return rl.NewVector2(v.X+p.X/float32(W)*v.Width, v.Y+p.Y/H*v.Height)
	}
	best := float32(math.MaxFloat32)
	for i := 0; i <= piano.Whites(piano.Octaves(aspect)); i++ {
		a, b := at(float32(i), -piano.KeyLen), at(float32(i), 0)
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
func feedH() float32 { return 2*look.Pad + (feedSize+lineSize)*look.TextScale() + lineGap }

// the feedback's text sizes and the space between its two lines
const feedSize, lineSize, lineGap = 26, 20, 8

// phoneChoices lays the answer buttons out on the answer panel, filling it.
func (g *Game) phoneChoices(n int) []rl.Rectangle {
	l := g.phone()
	cols := l.answerCols
	rows := (n + cols - 1) / cols
	const gap = look.Pad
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

// pianoRoomLying is how much lower the piano stands lying down: room
// between its rail and the band over the hidden notes, which turns gold.
func pianoRoomLying() float32 { return look.ReadDial("telefon.liggjande.pianoluft", 16, 0, 60) }
