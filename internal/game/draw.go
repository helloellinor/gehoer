package game

import (
	"fmt"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/piano"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type button struct {
	Rect    rl.Rectangle
	Label   string
	Key     string
	Corners look.Corners // own radius per corner, for shapes that follow the screen
	OnPanel bool         // lies on a dock or panel: drawn light on the darker panel
	Size    float32      // text size, when a group of buttons shares one; 0 fits the button alone
}

var backButton = button{Rect: rl.NewRectangle(look.Margin, 28, 130, 36), Label: "Attende", Key: ""}

// ---- layout ----

// The lesson list and the settings page are one pattern: rows of the same
// shape, a label on the left and a control at the right end, «Lytt» on a
// lesson and the value on a setting, of the same size. On the Mac the rows
// stand inside the margin, from the same height down; on a phone they fill
// the room under the header.
// under the title, its line and the back button; the list scrolls
const macRowTop, macRowH = 202, 44

// macRowStep is a major third over a row: 55.4
const macRowStep = macRowH * look.MajorThird

// menuRowH is the height of every row in a menu list with fingers: the
// lessons and the settings alike. The list scrolls when they do not fit.
const menuRowH = controlH * look.Semitone // a half step over a control: 105.9

// rowCorners are a menu row's corners.
func rowCorners(r rl.Rectangle) look.Corners {
	if look.Touch {
		return look.ScreenCornersOr(r, panelRound)
	}
	return material.RoundCorners(r, 0.3)
}

// controlSize is the text size in a row's control.
func controlSize() float32 {
	if look.Touch {
		return 22
	}
	return 18
}

// rowControl is the control at the right end of a menu row: the same gap
// all round to the row's edge, as wide as the widest word it can hold.
func rowControl(row rl.Rectangle) (rl.Rectangle, look.Corners) {
	w := float32(0)
	for _, v := range []string{"Lytt", "Nynorsk", "Bokmål", "På", "Av"} {
		w = max(w, measureText(v, controlSize()))
	}
	w += 2 * controlSize()
	in := min(14, row.Height*0.18)
	r := rl.NewRectangle(row.X+row.Width-in-w, row.Y+in, w, row.Height-2*in)
	c := rowCorners(row) // concentric with the row's
	for k := range c {
		c[k] = max(look.Small/2, c[k]-in)
	}
	return r, c
}

// listenButton is the «Lytt» button at the right end of a lesson row.
func listenButton(row button) button {
	r, c := rowControl(row.Rect)
	return button{Rect: r, Label: "Lytt", Corners: c, Size: controlSize()}
}

func (g *Game) lessonRows() []button { return g.lessonRowsAt(scroll.off) }

// pageRow is a row of a lesson list: a lesson (program p, number n),
// or free practice (p = -1).
type pageRow struct{ p, n int }

// pageRows are the open program's lessons; free practice is never a
// row here: it is a card on the group's home.
func (g *Game) pageRows() []pageRow {
	var rows []pageRow
	for n := range g.programs[g.program].Lessons {
		rows = append(rows, pageRow{p: g.program, n: n})
	}
	return rows
}

// pageTitle is the list's title: the program's heading in its group,
// or the group's title.
func (g *Game) pageTitle() string {
	gr := g.groups[g.group]
	for j, p := range gr.Programs {
		// a group of one program: the list bears the group's name
		if p == g.program && len(gr.Programs) > 1 {
			return gr.Headings[j]
		}
	}
	return gr.Title
}

// lessonRowsAt lays out the lesson rows pushed up by off. With fingers
// they are big tiles of one fixed height, as the settings' rows, in one
// column upright and five to a column lying down; the list scrolls
// (scroll.go).
func (g *Game) lessonRowsAt(off float32) []button {
	rows := g.pageRows()
	var out []button
	add := func(x, y, w, h float32, r pageRow) {
		label := "Fri øving"
		if r.p >= 0 {
			label = g.programs[r.p].Lessons[r.n].Title
		}
		rect := rl.NewRectangle(x, y, w, h)
		out = append(out, button{Rect: rect, Label: label})
	}
	if look.Touch {
		top, gap := menuTop()-off, float32(look.Pad)
		n := len(rows)
		perCol := 5
		if look.Portrait() {
			perCol = n
		}
		cols := (n + perCol - 1) / perCol
		area := menuArea()
		w := (area.Width - float32(cols-1)*gap) / float32(cols)
		h := float32(menuRowH)
		for i, r := range rows {
			c, k := float32(i/perCol), float32(i%perCol)
			add(area.X+c*(w+gap), top+k*(h+gap), w, h, r)
		}
		return out
	}
	for i, r := range rows {
		y := macRowTop - off + float32(i)*macRowStep
		add(look.Margin, y, look.ScreenWidth-2*look.Margin, macRowH, r)
	}
	return out
}

const buttonH, buttonGap = 56, 14

// macColumns is how many answers stand in a row on the Mac: four, or,
// when there are more than eight, six or five, if their names still fit
// at full size, so there are two rows, not three, and the piano keeps its
// size.
func (g *Game) macColumns() int {
	n := len(g.lesson.Choices)
	if look.Touch || n <= 8 {
		return 4
	}
	key := fmt.Sprint(g.kind, g.lesson.Choices, g.tongue.Name)
	if key == colsKey {
		return colsWas // asked many times a frame: worked out once a lesson
	}
	colsKey, colsWas = key, g.macColumnsNow()
	return colsWas
}

var (
	colsKey string
	colsWas int
)

func (g *Game) macColumnsNow() int {
	n := len(g.lesson.Choices)
	for _, cols := range []int{6, 5} {
		w := (look.ScreenWidth - 2*look.Margin - float32(cols-1)*buttonGap) / float32(cols)
		fits := true
		for i := 0; i < n && fits; i++ {
			fits = g.widthIn(g.buttonFont, g.tr(g.shapeOf(i).name), 24) <= w-20
		}
		if fits {
			return cols
		}
	}
	return 4
}

// choiceButtons lays out one button per choice of the lesson, four to a row
// (on the Mac maybe more: macColumns).
func (g *Game) choiceButtons() []button {
	h, gap := float32(buttonH), float32(buttonGap)
	n := len(g.lesson.Choices)
	cols := g.macColumns()
	w := (look.ScreenWidth - 2*look.Margin - float32(cols-1)*gap) / float32(cols)
	var out []button
	var phone []rl.Rectangle
	var top float32
	if look.Touch {
		phone = g.phoneChoices(n)
	} else {
		top = g.macAnswersTop()
	}
	for i := 0; i < n; i++ {
		row := i / cols
		inRow := cols
		if row == (n-1)/cols {
			inRow = n - row*cols
		}
		left := (look.ScreenWidth - (float32(inRow)*w + float32(inRow-1)*gap)) / 2
		b := button{
			Rect:  rl.NewRectangle(left+float32(i%cols)*(w+gap), top+float32(row)*(h+gap), w, h),
			Label: g.choiceLabel(i),
			Key:   g.shapeOf(i).key,
		}
		if look.Touch {
			b.Rect, b.OnPanel, b.Corners = phone[i], true, look.Corners{look.Small, look.Small, look.Small, look.Small}
		}
		if g.kind == kindDegree {
			b.Key = fmt.Sprint(g.lesson.Choices[i] + 1) // the degree's number
		} else if g.kind != kindInterval && i < 10 {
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
		for common > 12 && g.widthIn(g.buttonFont, b.Label, common) > b.Rect.Width-20 {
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
		d := moved("svar", union(rs...))
		for i := range out {
			out[i].Rect = shift(out[i].Rect, d)
		}
	}
	return out
}

func (g *Game) controlButtons() (replay, next, mode button) {
	if look.Touch {
		l := g.phone()
		return l.replay, l.next, l.mode
	}
	// on the columns of the answers above: «Neste», the one most pressed,
	// spans the two middle ones; with no direction to choose, the two
	// buttons share the row half and half
	const h, gap = buttonH, buttonGap
	col := (look.ScreenWidth - 2*look.Margin - 3*gap) / 4
	at := func(from, span int) rl.Rectangle {
		return rl.NewRectangle(look.Margin+float32(from)*(col+gap), macControlsY, float32(span)*col+float32(span-1)*gap, h)
	}
	replay = button{Rect: at(0, 1), Label: "Spel om att", Key: "mellomrom"}
	next = button{Rect: at(1, 2), Label: "Neste", Key: "return"}
	mode = button{Rect: at(3, 1), Key: "M"}
	if g.mode != modeFree {
		replay.Rect, next.Rect = at(0, 2), at(2, 2)
	}
	d := moved("knappar", union(replay.Rect, next.Rect, mode.Rect))
	replay.Rect, next.Rect, mode.Rect = shift(replay.Rect, d), shift(next.Rect, d), shift(mode.Rect, d)
	return
}

// ---- text and buttons ----

// textHalo is centred text with a thin edge in the paper's colour, so it
// reads where it lies over the stave.
func (g *kit) textHalo(s string, cx, y, size float32, color rl.Color) {
	for _, d := range [][2]float32{{-2, 0}, {2, 0}, {0, -2}, {0, 2}, {-1.5, -1.5}, {1.5, 1.5}, {-1.5, 1.5}, {1.5, -1.5}} {
		g.textCentered(s, cx+d[0], y+d[1], size, look.Background)
	}
	g.textCentered(s, cx, y, size, color)
}

func (g *kit) text(s string, x, y, size float32, color rl.Color) {
	s = g.tr(s)
	size *= look.TextScale()
	rl.DrawTextEx(g.textFont, s, rl.NewVector2(x, y), size, 0, color)
}

func (g *kit) textWidth(s string, size float32) float32 {
	return measure(g.textFont, g.tr(s), size*look.TextScale())
}

func (g *kit) textCentered(s string, cx, y, size float32, color rl.Color) {
	g.text(s, cx-g.textWidth(s, size)/2, y, size, color)
}

func (g *kit) textRight(s string, right, y, size float32, color rl.Color) {
	g.text(s, right-g.textWidth(s, size), y, size, color)
}

// releasedAt is when the finger last left the screen.
var releasedAt float64

// hovered is the pointer over b. On a phone only while the finger is down,
// and a moment after it lets go, so a short tap shows too and the button
// comes up again after it.
func hovered(b button) bool {
	if Taps != nil {
		// pressed only where a tap the game took came down, while that
		// finger is down or a moment after
		on := lastTapAt > 0 && rl.CheckCollisionPointRec(lastTap, b.Rect) &&
			(rl.IsMouseButtonDown(rl.MouseButtonLeft) || look.Seconds()-lastTapAt < 0.15)
		return on || keyHeld(b.Key)
	}
	if look.Touch {
		if rl.IsMouseButtonReleased(rl.MouseButtonLeft) {
			releasedAt = look.Seconds()
		}
		if !rl.IsMouseButtonDown(rl.MouseButtonLeft) && look.Seconds()-releasedAt > 0.15 {
			return false
		}
	}
	return keyHeld(b.Key) || rl.CheckCollisionPointRec(look.MousePos(), b.Rect)
}

// held tells whether the thing under the pointer is pressed down. On a
// phone the finger on it presses it. On the Mac the pointer over it
// only lights it; it goes down while the mouse button, or its key, is
// held (Sak 164). Everything that can be pressed asks here: buttons,
// cards, rows, the gear (Sak 177).
func held(b button) bool {
	if !hovered(b) {
		return false
	}
	return look.Touch || Taps != nil || keyHeld(b.Key) ||
		rl.IsMouseButtonDown(rl.MouseButtonLeft)
}

// keyHeld reports whether the key a button shows is held down, or was let
// go only a moment ago: the button on the screen goes down with the key on
// the keyboard, as if clicked.
func keyHeld(name string) bool {
	if look.Touch || name == "" {
		return false
	}
	var keys []int32
	switch name {
	case "mellomrom":
		keys = []int32{rl.KeySpace}
	case "return":
		keys = []int32{rl.KeyEnter, rl.KeyKpEnter}
	case "esc":
		keys = []int32{rl.KeyEscape}
	default:
		r := []rune(strings.ToUpper(name))
		if len(r) != 1 || !(r[0] >= 'A' && r[0] <= 'Z' || r[0] >= '0' && r[0] <= '9') {
			return false // two keys together («V 2»): not shown
		}
		keys = []int32{int32(r[0])}
	}
	now := look.Seconds()
	for _, k := range keys {
		if rl.IsKeyDown(k) {
			keyUpAt[k] = now
			return true
		}
		if now-keyUpAt[k] < 0.12 {
			return true
		}
	}
	return false
}

// keyUpAt is when each key was last seen down (keyHeld).
var keyUpAt = map[int32]float64{}

func (g *kit) drawButton(b button, fill, ink rl.Color, active bool) {
	if b.OnPanel && fill == look.ButtonFill {
		fill = look.KeyFill
	}
	over := active && hovered(b)
	if over && (fill == look.ButtonFill || fill == look.KeyFill) {
		fill = look.HoverFill
	} else if over {
		// a coloured one lighter, in its own colour (Sak 164)
		fill = look.Mix(fill, rl.White, 0.2)
	}
	c := b.Corners
	if c == (look.Corners{}) {
		c = material.RoundCorners(b.Rect, 0.25)
	}
	if fill == look.OffFill || fill == look.ButtonFill && !b.OnPanel && look.Touch {
		look.DrawShape(b.Rect, c, fill) // off, or lying flat on the paper
	} else {
		press := active && held(b)
		material.DrawPuffy(b.Rect, c, fill, press)
		if press {
			b.Rect.Y += material.Sink
		}
	}
	if b.Label == "‹" {
		// back: a chevron, drawn, as the text font has none
		cx, cy := b.Rect.X+b.Rect.Width/2, b.Rect.Y+b.Rect.Height/2
		if b.Key != "" && !look.Touch {
			// its key in the corner, as on the other buttons; the chevron
			// a little to the right of it
			g.text(b.Key, b.Rect.X+10, b.Rect.Y+7, 14, look.Muted)
			cx += 14
		}
		// as tall as a label's capitals, its stroke as a letter's
		const half, wide, stroke = 8, 8, 3
		tip := rl.NewVector2(cx-wide/2, cy)
		up := rl.NewVector2(cx+wide/2, cy-half)
		down := rl.NewVector2(cx+wide/2, cy+half)
		rl.DrawLineEx(up, tip, stroke, ink)
		rl.DrawLineEx(tip, down, stroke, ink)
		rl.DrawCircleV(tip, stroke/2, ink)
		return
	}
	size := float32(24)
	if b.Rect.Height < 40 {
		size = 18
	}
	if b.Size > 0 {
		size = b.Size
	}
	// smaller until it fits the button
	for size > 12 && g.widthIn(g.buttonFont, b.Label, size) > b.Rect.Width-20 {
		size--
	}
	g.centredIn(g.buttonFont, b.Label, b.Rect.X+b.Rect.Width/2, b.Rect.Y+(b.Rect.Height-size*look.TextScale())/2, size, ink)
	if b.Key != "" && !look.Touch {
		keyInk := look.Muted
		if ink == rl.White || ink == look.White || ink == look.OnInk || ink == look.OnStar {
			keyInk = ink
			keyInk.A = 190
		}
		if b.Key == "return" {
			drawReturnKey(b.Rect.X+11, b.Rect.Y+8, 13, keyInk)
		} else {
			g.text(b.Key, b.Rect.X+10, b.Rect.Y+7, 14, keyInk)
		}
	}
}

// ---- screens ----

func (g *Game) Draw() {
	look.FollowTheme()
	g.escRect = rl.Rectangle{} // drawn again by the screen that has it
	rl.BeginDrawing()
	rl.ClearBackground(look.Background)
	look.Shake = g.shakeOffset(look.Seconds())
	look.Shake.Y += g.joltOffset(look.Seconds()).Y // a jackpot's jump
	p := pages[g.screen]                           // the screen's own part (screens.go)
	headerBig = look.Touch && p.big
	// no page has a line under its title any more: the title alone
	headerNoSub = look.Touch && p.noSub
	look.BeginView()
	p.draw(g)
	g.drawJuice(look.Seconds()) // over the piano too
	if Arranging {
		g.drawArrange()
	}
	if g.intro != nil && g.intro.drawOver(look.Seconds()) {
		g.intro = nil
	}
	rl.EndMode2D()
	if AfterDraw != nil {
		AfterDraw() // the layout tool's panel, beside the phone
	}
	rl.EndDrawing()
}

// drawMenuHeader draws the top panel of a menu on a phone: the back button
// (when there is somewhere to go back to), the title with a line under it,
// and the stars in the top right corner.
func (g *kit) drawMenuHeader(title, sub string, back bool) {
	headerSub = sub
	h := menuHeader()
	look.DrawShape(h.panel, h.corners, material.HeadColour())
	x := menuArea().X + float32(28)
	if back {
		b := backButton
		b.OnPanel = true
		g.drawButton(b, look.ButtonFill, look.Ink, true)
		x = h.titleX
	}
	right := look.ScreenWidth - look.Pad
	// smaller until it fits beside the back button, never cut off; kept on
	// the same middle
	ts := headTitleSize()
	for ts > 16 && g.widthIn(g.titleFont, g.tr(title), ts) > right-x {
		ts--
	}
	g.title(title, x, h.titleY+(headTitleSize()-ts)*look.TextScale()/2, ts, look.Ink)
	subX, subY := x, h.titleY+headTitleSize()*look.TextScale()+titleGap
	if look.Portrait() {
		subX, subY = h.subX, h.subY
	}
	g.wrapped(sub, subX, subY, subSize, right-subX, look.Muted)
}

// menuHeader is the header of the pages behind the home screen: the lesson
// lists, the statistics, the settings. They show no stars, so upright the
// title stands in the row, beside the back button, and the bar is lower;
// the line under the title runs under both.
func menuHeader() headerLayout {
	h := header(false)
	h.stars = button{}
	if !look.Portrait() {
		return h
	}
	b := h.back.Rect
	ts := look.TextScale()
	h.titleX = b.X + b.Width + look.Pad
	h.titleY = b.Y + (b.Height-headTitleSize()*ts)/2
	h.subX, h.subY = margin2+28, b.Y+b.Height+titleGap
	h.panel.Height = b.Y + b.Height + look.Pad
	if headerSub != "" {
		lines := float32(max(1, subLines(headerSub, subSize, look.ScreenWidth-look.Pad-h.subX)))
		h.panel.Height = h.subY + ((lines-1)*1.3+1)*subSize*ts + look.Pad
	}
	return h
}

// menuArea is the space for the menu tiles under the header. It keeps out of
// the camera hole, and leaves the same margin on the other side, so the grid
// stays centred on the screen.
func menuArea() rl.Rectangle { return menuAreaFrom(menuTop()) }

func menuAreaFrom(top float32) rl.Rectangle {
	full := rl.NewRectangle(margin2, top, look.ScreenWidth-2*margin2, look.ScreenHeight-top-margin2)
	a := clear(full)
	in := max(a.X-full.X, (full.X+full.Width)-(a.X+a.Width))
	return rl.NewRectangle(full.X+in, top, full.Width-2*in, full.Height)
}

// menuTop is where a menu's content begins, under the header panel.
func menuTop() float32 {
	h := menuHeader()
	return h.panel.Y + h.panel.Height + look.Pad
}

// capOffset is how far below the top of a title's line its capitals begin:
// the room above the ink, which a box's inner margin is measured without.
func (g *kit) capOffset(size float32) float32 { return g.capOffsetIn(g.titleFont, size) }

func (g *kit) capOffsetIn(f rl.Font, size float32) float32 {
	scale := size * look.TextScale() / float32(f.BaseSize)
	return float32(rl.GetGlyphInfo(f, 'H').OffsetY) * scale
}

// inkLeft is how far in from where s is drawn its first glyph's ink begins.
func (g *kit) inkLeft(f rl.Font, s string, size float32) float32 {
	for _, c := range g.tr(s) {
		return float32(rl.GetGlyphInfo(f, c).OffsetX) * size * look.TextScale() / float32(f.BaseSize)
	}
	return 0
}

// The Mac has no back button (Escape goes back): a page's title stands up
// in the top left corner, its capitals as far down from the top as the
// margin is in from the left.
// Larger since the back button came closer (Sak 98).
const macExerciseTitle = 46

// macMenuTitle is a major third over the exercise title: 57.96
const macMenuTitle = macExerciseTitle * look.MajorThird

// macTitleY is where to draw a title of the given size so its capitals
// begin at the margin.
func macTitleY(f rl.Font, size float32) float32 {
	return look.Margin - float32(rl.GetGlyphInfo(f, 'H').OffsetY)*size*look.TextScale()/float32(f.BaseSize)
}

// capHeight is how tall a capital stands in font f at the given size.
func (g *kit) capHeight(f rl.Font, size float32) float32 {
	return rl.GetGlyphAtlasRec(f, 'H').Height * size * look.TextScale() / float32(f.BaseSize)
}

// wrapped draws text broken into lines no wider than width.
func (g *kit) wrapped(s string, x, y, size, width float32, color rl.Color) {
	for _, line := range wrapLines(g.tr(s), size, width) {
		g.text(line, x, y, size, color)
		y += size * 1.3 * look.TextScale() // the text is drawn that much larger
	}
}

func (g *Game) drawProgram() {
	page := g.pageTitle()
	if look.Touch {
		// the header last, over what has scrolled up under it
		defer g.drawMenuHeader(page, "", true)
		defer coverAboveList()
	} else {
		// the explanation under the title, flush with it, as the question
		// stands under the title of an exercise
		// the title last, over what has scrolled up under it
		defer g.drawEscUnder(look.Margin, macMenuEscY(g.titleFont))
		ty := macTitleY(g.titleFont, macMenuTitle)
		defer g.title(page, look.Margin, ty, macMenuTitle, look.Ink)
		defer coverAboveList()
	}

	rows := g.lessonRows()
	titleSize := float32(20)
	for titleSize > 13 {
		fits := true
		for _, b := range rows {
			if g.textWidth(b.Label, titleSize) > listenButton(b).Rect.X-(b.Rect.X+60)-16 {
				fits = false
			}
		}
		if fits {
			break
		}
		titleSize--
	}
	pr := g.pageRows()
	for k, b := range rows {
		r := pr[k]
		if r.p < 0 {
			g.drawFreeRow(b, titleSize)
			continue
		}
		p, i := g.programs[r.p], r.n
		open := g.lessonOpen(r.p, i)
		fill := look.ButtonFill
		over := open && hovered(b) && !hovered(listenButton(b)) &&
			!scroll.scrolling()
		if over {
			fill = look.HoverFill
		}
		down := over && held(b)
		lc := rowCorners(b.Rect)
		if open {
			material.DrawPuffy(b.Rect, lc, fill, down)
		} else {
			// not yet open: flat and faint, as an empty gjentaking card
			look.DrawShape(b.Rect, lc, look.OffFill)
		}
		if down {
			b.Rect.Y += material.Sink // what stands on the row goes down with it
		}
		ink, muted := look.Ink, look.Muted
		if !open {
			ink, muted = look.Faint, look.Faint
		}
		if look.Touch {
			// number and title, and under them how it went
			// the two lines as one block on the row's middle, from the
			// title's capitals to the status line's baseline
			top := g.capOffsetIn(g.textFont, 20)
			bottom := 34 + g.capOffsetIn(g.textFont, 16) + g.capHeight(g.textFont, 16)
			// the stack of cards reaches a little below the digits
			k := g.questionGlyphK(16)
			bottom += (19*k-g.capHeight(g.textFont, 16))/2 + 1.5*k
			y := b.Rect.Y + b.Rect.Height/2 - (top+bottom)/2
			// the number alone on the row's middle
			mid := b.Rect.Y + b.Rect.Height/2 - g.capOffsetIn(g.textFont, 20) - g.capHeight(g.textFont, 20)/2
			g.text(fmt.Sprintf("%d", i+1), b.Rect.X+18, mid, 20, muted)
			g.text(b.Label, b.Rect.X+60, y+(20-titleSize)*look.TextScale()/2, titleSize, ink)
			cy := y + 34 + g.capOffsetIn(g.textFont, 16) + g.capHeight(g.textFont, 16)/2
			g.lessonFacts(p.ID, i, b.Rect.X+60, cy, 16, true)
			g.drawButton(listenButton(b), look.Background, look.Ink, false)
			continue
		}
		// the Mac: number and title on the left, how it went on the right,
		// their capitals on the row's middle
		capMid := g.capOffsetIn(g.textFont, 20) +
			g.capHeight(g.textFont, 20)/2
		y := b.Rect.Y + b.Rect.Height/2 - capMid
		g.text(fmt.Sprintf("%d", i+1), b.Rect.X+18, y, 20, muted)
		g.text(b.Label, b.Rect.X+60, y+(20-titleSize)*look.TextScale()/2, titleSize, ink)
		cy := y + g.capOffsetIn(g.textFont, 20) + g.capHeight(g.textFont, 20)/2
		// what a lesson is and how it went, laid from the right: its
		// cards against the listen button, every row's in one column, and
		// the score, once tried, in a column to the left of them
		cardsX := listenButton(b).Rect.X - 16 - g.questionGlyphW(20) - g.widthIn(g.digitFont, "00", 20)
		var questions int
		if i < len(p.Lessons) {
			questions = p.Lessons[i].Questions
		}
		g.questionCount(questions, cardsX, cy, 20)
		if best, tried := g.progress.best(p.ID, i); tried {
			r := g.capHeight(g.textFont, 20) * 0.6
			sx := cardsX - 20 - (2*r + 8 + g.widthIn(g.digitFont, "100%", 20))
			c := look.Wrong
			if best >= PassPercent {
				c = look.Right
			}
			material.DrawSugarBall(sx+r, cy, r, c, true)
			g.digits(fmt.Sprintf("%d%%", best), sx+2*r+8, g.digitsTop(cy, 20), 20, c)
		}
		lb := listenButton(b)
		lfill := look.Background
		if hovered(lb) {
			lfill = rl.White
			if look.Dark {
				lfill = look.HoverOf(look.Background) // its ink is pale in the dark
			}
		}
		g.drawButton(lb, lfill, look.Ink, false)
	}
}

// drawFreeRow draws free practice's row: always open, its title in
// line with the lessons' titles, on the row's middle; no number, no
// score, nothing to listen to first.
func (g *core) drawFreeRow(b button, titleSize float32) {
	over := hovered(b) && !scroll.scrolling()
	fill := look.ButtonFill
	if over {
		fill = look.HoverFill
	}
	down := over && held(b)
	if down {
		b.Rect.Y += material.Sink
	}
	material.DrawPuffy(b.Rect, rowCorners(b.Rect), fill, down)
	f := g.textFont
	y := b.Rect.Y + b.Rect.Height/2 - g.capOffsetIn(f, titleSize) -
		g.capHeight(f, titleSize)/2
	g.text(b.Label, b.Rect.X+60, y, titleSize, look.Ink)
}

// lessonFacts draws, from x on the middle line cy, what a lesson is: its
// questions, as a stack of cards and their number; and once it has been
// tried, how it went: a green ball and the best score when it is passed, a
// red one when not, as the answers are marked. It returns the width; with
// draw false it only measures.
func (g *core) lessonFacts(prog string, i int, x, cy, size float32, draw bool) float32 {
	var questions int
	for _, p := range g.programs {
		if p.ID == prog {
			questions = p.Lessons[i].Questions
		}
	}
	w := g.questionGlyphW(size) + g.widthIn(g.digitFont, fmt.Sprint(questions), size)
	if draw {
		g.questionCount(questions, x, cy, size)
	}
	best, tried := g.progress.best(prog, i)
	if !tried {
		return w
	}
	c := look.Wrong
	if best >= PassPercent {
		c = look.Right
	}
	r := g.capHeight(g.textFont, size) * 0.6
	score := fmt.Sprintf("%d%%", best)
	bx := x + w + size
	if draw {
		material.DrawSugarBall(bx+r, cy, r, c, true)
		g.digits(score, bx+2*r+8, g.digitsTop(cy, size), size, c)
	}
	return bx + 2*r + 8 + g.widthIn(g.digitFont, score, size) - x
}

// questionCount draws how many questions a lesson has: the stack of cards
// the lesson's chip counts them with (drawProgressChip), and the number
// beside it, from x, on the middle line cy.
func (g *core) questionCount(n int, x, cy, size float32) {
	k := g.questionGlyphK(size) // the chip's glyph, as tall as the digits
	cw, ch := 14*k, 19*k
	drawCardStack(x, cy-ch/2+1.5*k, cw, ch, k)
	g.digits(fmt.Sprint(n), x+g.questionGlyphW(size), g.digitsTop(cy, size), size, look.Faint)
}

// digitsTop is where to draw digits of the given size so their middle is
// on cy. A number after a glyph is always in the digit font.
func (g *core) digitsTop(cy, size float32) float32 {
	return cy - g.capOffsetIn(g.digitFont, size) - g.capHeight(g.digitFont, size)/2
}

// questionGlyphW is how far from the glyph's left edge its number begins.
func (g *core) questionGlyphW(size float32) float32 {
	k := g.questionGlyphK(size)
	return 14*k + 5*k + 8
}

// questionGlyphK scales the glyph so the front card stands a little
// taller than the digits beside it.
func (g *core) questionGlyphK(size float32) float32 {
	return g.capHeight(g.textFont, size) * 1.2 / 19
}

func (g *Game) drawExercise() {
	now := look.Seconds()
	defer g.drawBonusFrame(now) // after the piano: its gold frame in the bonus round
	defer g.drawPiano()         // last but one: the piano lies over the buttons
	g.drawExerciseFrame(now)

	// the title alone: no line under it (the buttons, the chips and the
	// sound say what there is to do)
	title, subtitle := g.lessonTitle(), ""
	if g.mode == modeBlitz {
		title = fmt.Sprintf("Nivå %d", g.blitz.level+1) // the game's title is its level
	}
	textEnd := g.drawExerciseHead(title, subtitle, now)

	g.drawStaff()
	if g.circle() {
		g.drawCircleBoard()
	}

	// No written feedback: the voice, the colours, the rings and the flashes
	// say it (as decided, 2026-12-07); listening, too, names what it plays
	// in flashes (showShape). Only V on the Mac shows that a minor interval
	// is coming.
	fx, feedbackY := g.feedbackSpot(textEnd)
	if g.minorKey {
		g.textHalo("vesle ...", fx, feedbackY, 26, look.Muted)
	}

	locked := !g.answered && now < g.unlockAt
	g.drawTimer(now)

	for i, b := range g.buttons {
		fill, ink := look.ButtonFill, look.Ink
		switch {
		case g.answered && i == g.q.choice:
			fill, ink = look.Right, look.White
			if g.chosen == i && g.mode != modeListen {
				b.Rect = grow(b.Rect, swell(now-g.juice.rightAt, 0.12))
			}
		case g.answered && i == g.chosen:
			fill, ink = look.Wrong, look.White
		case !g.enabled[i]:
			fill, ink = look.OffFill, look.Faint
		case locked:
			ink = look.Muted
		}
		g.drawButton(b, fill, ink, g.mode == modeListen || g.editing || (!g.answered && !locked && g.enabled[i]))
	}

	// while the difference is played, the notes on the staff glow as they
	// sound (glowNotes); the answers have no rings of their own

	replay, next, mode := g.controlButtons()
	if g.mode == modeListen {
		replay.Label = "Pause"
		if g.paused {
			replay.Label = "Hald fram"
		}
		g.drawButton(replay, look.ButtonFill, look.Ink, true)
		g.drawButton(next, look.ButtonFill, look.Ink, true)
		return
	}
	if g.missed() {
		// after a wrong answer: the difference again, yellow and named
		replay.Label = "Høyr skilnaden"
		g.drawButton(replay, look.Star, look.OnStar, true) // dark on yellow
	} else if g.silent() && !g.answered {
		// nothing has sounded: there is nothing to play again yet
		g.drawButton(replay, look.OffFill, look.Faint, false)
	} else {
		g.drawButton(replay, look.ButtonFill, look.Ink, true)
	}
	if g.answered {
		if g.lastQuestion() {
			next.Label = "Sjå resultatet"
		}
		if g.bonus.state == bonusPending {
			next.Label = "Hopp over bonus"
		}
		g.drawButton(next, look.InkFill, look.OnInk, true)
	} else {
		g.drawButton(next, look.OffFill, look.Faint, false)
	}
	if g.mode == modeFree {
		mode.Label = g.styleLabel()
		g.drawButton(mode, look.ButtonFill, look.Ink, true)
	}
}

func (g *Game) drawResult() { g.drawLessonBoard() }

// labelSize is the text size of the typed tone name.
const labelSize = 28

// drawLabel writes a tone name in the foot of the band, under the staff and
// under the lowest ledger line a note can need, so nothing but notes stands
// on the staff.
func (g *kit) drawLabel(word string, band rl.Rectangle, color rl.Color) {
	if word == "" {
		return
	}
	g.textCentered(word, band.X+band.Width/2, band.Y+band.Height-labelSize-12, labelSize, color)
}

func (g *Game) drawReviewDone() {
	if g.reviewBoard() {
		g.drawReviewBoard()
		return
	}
	if look.Touch {
		g.drawButton(backButton, look.ButtonFill, look.Ink, true)
	}
	if g.cards.count() == 0 {
		g.textCentered("Ingen kort enno", look.ScreenWidth/2, 280, 40, look.Ink)
		g.textCentered("Kvart intervall, kvar akkord og kvar skala du møter i ein leksjon, blir eit kort her.", look.ScreenWidth/2, 350, 22, look.Muted)
		return
	}
	g.textCentered("Ferdig for no", look.ScreenWidth/2, 260, 40, look.Ink)
	if g.total > 0 {
		// the words turned before the numbers go in: «av» is «of» here
		done := fmt.Sprintf(g.tr("%d av %d rette i denne økta."),
			g.right, g.total)
		g.textCentered(done, look.ScreenWidth/2, 330, 26, look.Ink)
	}
	if soonest, ok := g.cards.soonest(); ok {
		g.textCentered("Neste kort er klart "+inWords(soonest)+".", look.ScreenWidth/2, 380, 22, look.Muted)
	}
}

// drawStarOf draws the star by a count of n stars: empty while there are
// none, as a ball is a ring until it is won.
func drawStarOf(cx, cy, r float32, n int) {
	material.DrawSugarStar(cx, cy, r*1.12, n > 0)
}

// drawStarChip shows the number of stars on a chip in the header.
// starChipRect is the star box fitted to what is in it, with the common gap
// on each side and room for its corner curve; its right edge stays put.
func (g *core) starChipRect(b button) rl.Rectangle {
	w := g.widthIn(g.digitFont, fmt.Sprint(g.progress.Stars), 30) + 2*18 + 12
	right := b.Rect.X + b.Rect.Width
	r := b.Rect
	r.Width = w + 2*look.Pad + max(b.Corners[1], b.Corners[2])*(1-0.7071)
	r.X = right - r.Width
	return r
}

func (g *Game) drawStarChip(b button) {
	count := fmt.Sprint(g.progress.Stars)
	const size, r = 30, 18
	w := g.widthIn(g.digitFont, count, size) + 2*r + 12
	b.Rect = g.starChipRect(b)
	// the chip swells when a won star lands in it
	f := swell(look.Seconds()-g.juice.starLandAt, 0.16)
	g.drawButton(button{Rect: grow(b.Rect, f), Corners: b.Corners, OnPanel: true}, look.ButtonFill, look.Ink, false)
	// centred in the part of the box inside its corner curves: a large
	// corner on one side takes room there, so the content moves away from it
	inL := max(b.Corners[0], b.Corners[3]) * (1 - 0.7071) // how far each curve reaches in at mid-height of the corner
	inR := max(b.Corners[1], b.Corners[2]) * (1 - 0.7071)
	x := b.Rect.X + inL + (b.Rect.Width-inL-inR-w)/2
	cy := b.Rect.Y + b.Rect.Height/2
	drawStarOf(x+r, cy, r, g.progress.Stars)
	g.digits(count, x+2*r+12, cy-size*look.TextScale()/2, size, look.Ink)
}

// macMenuEscY is where a Mac menu page's back button stands: escGap
// under the title's capitals, the same on every page.
func macMenuEscY(f rl.Font) float32 {
	capH := rl.GetGlyphAtlasRec(f, 'H').Height * macMenuTitle *
		look.TextScale() / float32(f.BaseSize)
	return look.Margin + capH + escGap
}

// escGap is the air between the ink above the back button and its top.
const escGap = 16

// listenBubble draws «Lytt» before a title whose text is drawn at y in
// font f at size, its left edge at x, and gives how much room it takes
// with the gap after it. It is drawn as a chosen setting is in Kommunikator
// (Prikkord): the word in the dot font, in a frame of dots round
// its letters, the same air on every side; in the ink's colour, white in
// the dark.
func (g *core) listenBubble(x, y float32, f rl.Font, size float32) float32 {
	ts, dot, w, h := g.listenBubbleSize(f, size)
	mid := y + g.capOffsetIn(f, size) + g.capHeight(f, size)/2
	frame := rl.NewRectangle(x+dot/2, mid-h/2+dot/2, w-dot, h-dot)
	drawDotFrame(frame, dot, dot, look.Ink)
	// the letters' ink in the middle of the frame
	df := g.digitFont
	top := mid - (g.capHeight(df, ts)+g.descent(df, "Lytt", ts))/2
	g.textIn(df, "Lytt", x+dot*1.5-g.inkLeft(df, "Lytt", ts), top-g.capOffsetIn(df, ts), ts, look.Ink)
	return w + g.capHeight(f, size)*0.5
}

// listenBubbleSize is the text size, the dots' spacing, and the width and
// height of the «Lytt» frame before a title in font f at size.
func (g *core) listenBubbleSize(f rl.Font, size float32) (ts, dot, w, h float32) {
	df := g.digitFont
	// its capitals as tall as the title's: the word stands as large as it
	ts = size * g.capHeight(f, size) / max(1, g.capHeight(df, size))
	dot = g.capHeight(df, ts) * 0.3
	inkW := g.widthIn(df, "Lytt", ts) - g.inkLeft(df, "Lytt", ts)
	inkH := g.capHeight(df, ts) + g.descent(df, "Lytt", ts)
	// a dot's air round the letters, then the dots, half a dot each side
	return ts, dot, inkW + 3*dot, inkH + 3*dot
}

// listenBubbleWidth is the room the frame takes, with the gap after it.
func (g *Game) listenBubbleWidth(f rl.Font, size float32) float32 {
	_, _, w, _ := g.listenBubbleSize(f, size)
	return w + g.capHeight(f, size)*0.5
}

// descent is how far the letters of s in font f reach below the baseline.
func (g *kit) descent(f rl.Font, s string, size float32) float32 {
	base := float32(rl.GetGlyphInfo(f, 'H').OffsetY) + rl.GetGlyphAtlasRec(f, 'H').Height
	low := base
	for _, r := range g.tr(s) {
		low = max(low, float32(rl.GetGlyphInfo(f, r).OffsetY)+rl.GetGlyphAtlasRec(f, r).Height)
	}
	return (low - base) * size * look.TextScale() / float32(f.BaseSize)
}

// drawDotFrame draws a rounded frame of round dots along r's edge, step
// apart, its corners of the given radius.
func drawDotFrame(r rl.Rectangle, step, radius float32, color rl.Color) {
	radius = min(radius, r.Width/2, r.Height/2)
	straightW, straightH := r.Width-2*radius, r.Height-2*radius
	arc := float32(math.Pi) / 2 * radius
	total := 2*straightW + 2*straightH + 4*arc
	n := max(4, int(total/step+0.5))
	step = total / float32(n) // the dots evenly round, none doubled where it closes
	at := func(d float32) rl.Vector2 {
		// along the top, round the top right corner, down the right, and so on
		segs := []float32{straightW, arc, straightH, arc, straightW, arc, straightH, arc}
		for i, l := range segs {
			if d > l {
				d -= l
				continue
			}
			t := d / max(l, 0.0001)
			cx := [4]float32{r.X + r.Width - radius, r.X + r.Width - radius, r.X + radius, r.X + radius}
			cy := [4]float32{r.Y + radius, r.Y + r.Height - radius, r.Y + r.Height - radius, r.Y + radius}
			switch i {
			case 0:
				return rl.NewVector2(r.X+radius+t*straightW, r.Y)
			case 2:
				return rl.NewVector2(r.X+r.Width, r.Y+radius+t*straightH)
			case 4:
				return rl.NewVector2(r.X+r.Width-radius-t*straightW, r.Y+r.Height)
			case 6:
				return rl.NewVector2(r.X, r.Y+r.Height-radius-t*straightH)
			default:
				k := i / 2
				a := float64(-math.Pi/2 + float64(k)*math.Pi/2 + float64(t)*math.Pi/2)
				return rl.NewVector2(cx[k]+radius*float32(math.Cos(a)), cy[k]+radius*float32(math.Sin(a)))
			}
		}
		return rl.NewVector2(r.X+radius, r.Y)
	}
	for i := range n {
		rl.DrawCircleV(at(float32(i)*step), step/4, color)
	}
}

// escH is the height of the Mac's small back button.
const escH = escGap * look.MajorTenth // a third over the octave: 40.3

// drawEscUnder draws the Mac's small back button at x, y, under a title
// and its line, with its key, esc, in its corner: not everyone knows
// Escape goes back. A press on it is taken as Escape (escButton).
func (g *core) drawEscUnder(x, y float32) {
	g.escRect = rl.NewRectangle(x, y, 90, escH)
	g.drawButton(button{Rect: g.escRect, Label: "‹", Key: "esc"}, look.ButtonFill, look.Ink, true)
}

// drawReturnKey draws the Return symbol of a Mac keyboard: an arrow that
// goes down and then points left.
func drawReturnKey(x, y, size float32, color rl.Color) {
	const thick = 1.5
	right, mid := x+size, y+size*0.6
	rl.DrawLineEx(rl.NewVector2(right, y), rl.NewVector2(right, mid), thick, color)
	rl.DrawLineEx(rl.NewVector2(right, mid), rl.NewVector2(x, mid), thick, color)
	rl.DrawLineEx(rl.NewVector2(x, mid), rl.NewVector2(x+size*0.3, mid-size*0.28), thick, color)
	rl.DrawLineEx(rl.NewVector2(x, mid), rl.NewVector2(x+size*0.3, mid+size*0.28), thick, color)
}

// The gold frame of the bonus round: its gap round the piano, its line, and
// the room the two take beside it (the phone's layout keeps it over the piano).
const (
	bonusFrameGap   = look.Pad / 2
	bonusFrameThick = 6
	bonusFrameRoom  = bonusFrameGap + bonusFrameThick
)

// drawBonusFrame lights the piano in gold during the bonus round: that is
// where the hidden tone is played.
func (g *Game) drawBonusFrame(now float64) {
	if g.bonus.state != bonusPending || g.juice.starWon {
		return // once a star is won in a run, the bonus is known: no hint
	}
	// round what is drawn of the piano, the same gap on every side
	p := piano.Drawn(g.pianoRect())
	pulse := float32(0.5 + 0.5*math.Sin(now*4))
	// the gap as small as the screen's edge needs, where the piano comes
	// near it (lying down it reaches almost to the bottom): the frame, its
	// line drawn outside it, is never cut off
	const thick = bonusFrameThick
	gap := float32(bonusFrameGap)
	if room := look.ScreenHeight - (p.Y + p.Height) - thick - 1; room < gap {
		gap = max(3, room)
	}
	r := rl.NewRectangle(p.X-gap, p.Y-gap, p.Width+2*gap, p.Height+2*gap)
	c := look.Star
	c.A = uint8(150 + 100*pulse)
	rl.DrawRectangleRoundedLinesEx(r, 0.08, 8, thick-2+2*pulse, c)
}
