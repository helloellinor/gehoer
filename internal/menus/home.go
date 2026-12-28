package menus

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/kit"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/praise"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The home screen: its header with the name, and the cards under it.
// Where a card leads when pressed stays in package game.

// HomeFrame is what the home screen needs from the game around it: what
// is new or due, and the layout tool (cmd/layouttool), which lives in
// game. An interface keeps the dependency one way: game knows menus,
// menus knows only this.
type HomeFrame interface {
	// Arranging reports whether the layout tool is open.
	Arranging() bool
	// Nudged moves a part by what was dragged in the layout tool.
	Nudged(name string, r rl.Rectangle) rl.Rectangle
	// NudgedLogo moves the name, drawn at x on its baseline, by
	// what was dragged in the layout tool.
	NudgedLogo(x, base float32) (float32, float32)
	// WeeklyTestDue reports whether this week's test is due.
	WeeklyTestDue() bool
	// NewerVersion reports whether a newer version of the app is
	// out; NewerBusy, whether it is being fetched.
	NewerVersion() bool
	NewerBusy() bool
}

// Home is the home screen: the name on its staff, the stars and the
// streak, the gear, and the cards. A group's own home (HomeGroup) and
// the Yting home (AtPerformance) are drawn here too.
type Home struct {
	*commons.State
	Frame  HomeFrame
	Medals Medals
	// DailyGoal is how many right answers make the day's goal.
	DailyGoal int
	// Lives is how many hearts the game starts with.
	Lives int

	snap homeSnapshot // the cards' layout, kept between frames

	newerAskedAt float64 // NewerVersion is asked once a second
	newerKnown   bool
}

// Buttons are the home cards: on the home screen the game, repetition,
// the groups and Yting; on a group's own home its pages or programs
// and free practice.
func (p *Home) Buttons() []control.Button {
	labels := p.labels()
	cols := p.cardColumns()
	rows := (len(labels) + cols - 1) / cols

	// the room for the cards, under the staff: on the Mac inside the
	// margins
	top := p.top()
	left, width := float32(look.Margin), look.ScreenWidth-2*look.Margin
	height := look.ScreenHeight - look.Margin - top
	colGap, rowGap, highest := float32(30), float32(22), float32(176)
	if look.Touch {
		// out to the edges, and the last row as far from the bottom
		// edge as the cards are from the side, so the bottom corners
		// can be concentric with the screen's
		area := p.area()
		left, width = area.X, area.Width
		height = look.ScreenHeight - top - area.X
		colGap, rowGap, highest = look.Pad, look.Pad, 260
	}
	w := (width - colGap*float32(cols-1)) / float32(cols)
	h := min(highest, (height-rowGap*float32(rows-1))/float32(rows))

	var cards []control.Button
	for i, l := range labels {
		x := left + float32(i%cols)*(w+colGap)
		y := top + float32(i/cols)*(h+rowGap)
		cards = append(cards, control.Button{Label: l,
			Rect: rl.NewRectangle(x, y, w, h)})
	}
	return cards
}

// cardColumns is how many home cards stand beside one another.
func (p *Home) cardColumns() int {
	ownHome := p.HomeGroup >= 0 || p.AtPerformance
	switch {
	case look.Touch && look.Portrait():
		return 1
	case ownHome:
		return 3 // a group's own home: its cards in one row
	case p.topGroups()+4 > 6:
		return 3 // more than three rows would squeeze the text
	}
	return 2
}

// drawGroupHeader is a group's home's header: its title and the way
// back, as a menu page has them.
func (p *Home) drawGroupHeader() {
	title := "Yting" // the Yting home: Samling and Tal
	if !p.AtPerformance {
		title = p.Groups[p.HomeGroup].Title
	}
	p.DrawPageHeader(title)
}

// topGroups is how many groups have a card on the home screen: all
// but the pages of a group (Subs), which stand last.
func (p *Home) topGroups() int {
	n := 0
	for _, gr := range p.Groups {
		if gr.Under == 0 {
			n++
		}
	}
	return n
}

// labels are the titles of the home cards: on the home screen the
// game, gjentaking, the groups and Yting; on a group's own home
// its programs, under their headings, and free practice.
func (p *Home) labels() []string {
	if p.AtPerformance {
		return []string{"Samling", "Tal"}
	}
	if p.HomeGroup >= 0 {
		gr := p.Groups[p.HomeGroup]
		var labels []string
		for _, s := range gr.Subs { // its pages, not its programs
			labels = append(labels, p.Groups[s].Title)
		}
		if len(gr.Subs) == 0 {
			labels = append(labels, gr.Headings...)
		}
		if gr.Under > 0 {
			return labels // a page: free practice is on its group's
		}
		return append(labels, "Fri øving")
	}
	labels := []string{"Spel", "Gjentaking"}
	for _, gr := range p.Groups[:p.topGroups()] {
		labels = append(labels, gr.Title)
	}
	return append(labels, "Yting")
}

// header is the header of the home screen: as tall as the name needs,
// with the same room above and below it as the buttons have above them.
func (p *Home) header() (h layout.Header, nameTop float32) {
	h = p.TopBar()
	// the same room round the name on every side: as far down from the top
	// to the clef's ink as in from the left to it, and as much again under
	// the staff's lowest line (studio rule: corner concentricity)
	size := kit.GehorSize()
	above := p.GehorAbove(size)
	// from (x, baseline)
	ink := p.GehorParts(0, 0, size, p.LogoFont, p.ClefFont).Ink
	L := p.logoX() + ink.X
	base := h.Panel.Y + L - ink.Y
	if look.Touch {
		// on a phone the staff has the same margin above its top line
		// as under its bottom line, upright and lying down
		sp := p.GehorSpace(size)
		rise := -ink.Y - 4*sp
		name := "heim.notelinjer.marg.liggjande"
		if look.Portrait() {
			name = "heim.notelinjer.marg.ståande"
		}
		// tight: the clef's rise and half a gap over the top line, as
		// much under the bottom one
		tight := float32(math.Round(float64(rise + look.Pad/2)))
		m := look.ReadDial(name, tight, 0, 160)
		base = h.Panel.Y + m + 4*sp
		nameTop = base - above
		h.Panel.Height = base + m - h.Panel.Y
		if look.Portrait() {
			// upright: name and staff a bit lower, even gaps
			// over and under; the panel's bottom stays put
			ned := look.ReadDial("heim.logo.ned.ståande", 24, 0, 80)
			base += ned
			nameTop += ned
		}
		if !look.Portrait() {
			// lying down, the buttons rest on the staff's lowest
			// line, as notes do
			dy := base - (h.Stars.Rect.Y + h.Stars.Rect.Height)
			h.Stars.Rect.Y += dy
			h.Back.Rect.Y += dy
		}
		return
	}
	if !look.Portrait() {
		// on the Mac the room above is to the staff's top line, not
		// the clef's top: the clef rises into that room, as it does
		// over any staff, and the staff does not float low; a hair
		// higher, half a space: above the window is its title bar,
		// which makes the empty band over the staff look wider, and
		// under it the cards' lips and shade make the gap look narrower
		base = h.Panel.Y + L + 3.5*p.GehorSpace(size)
	}
	nameTop = base - above
	h.Panel.Height = base + L - h.Panel.Y
	if look.Portrait() {
		return
	}
	// lying down, the buttons rest on the staff's lowest line, as notes do
	dy := base - (h.Stars.Rect.Y + h.Stars.Rect.Height)
	h.Stars.Rect.Y += dy
	h.Back.Rect.Y += dy
	return
}

// logoX is where the name stands on the home screen: in line with the cards.
func (p *Home) logoX() float32 {
	if !look.Touch {
		return look.Margin
	}
	// measured where no camera hole narrows it
	a := p.Canvas().MenuRoom(look.ScreenHeight / 2)
	if look.Portrait() {
		// as area
		return max(a.X, look.Corner()-control.PanelRound)
	}
	return a.X
}

// logoAt is where the name stands on the home screen: its left edge and
// baseline. In the layout tool its ink is what is dragged.
func (p *Home) logoAt(nameTop float32) (x, base float32) {
	// in line with the cards
	x, base = p.area().X, nameTop+p.GehorAbove(kit.GehorSize())
	return p.Frame.NudgedLogo(x, base)
}

// top is where the cards begin on the home screen.
func (p *Home) top() float32 {
	if p.HomeGroup >= 0 || p.AtPerformance {
		// a group's home: under its title, as a menu's content
		return p.PageRoom().Y
	}
	h, nameTop := p.header()
	top := h.Panel.Y + h.Panel.Height + look.Pad
	if !look.Touch {
		// no paper on the Mac: the room under the staff is the gap
		// itself
		top = h.Panel.Y + h.Panel.Height
	}
	if look.Touch && !look.Portrait() {
		info, _ := p.column()
		top = max(top, info.Y+info.Height+look.Pad)
	}
	if look.Touch && look.Portrait() {
		// below the clef's tail and the buttons, which hang off the
		// paper
		sp := p.GehorSpace(kit.GehorSize())
		tail := nameTop + (kit.ClefAbove+kit.ClefBelow)*sp
		_, gear := p.column()
		top = max(top, tail+look.Pad/2, gear.Y+gear.Height+look.Pad)
	}
	return top
}

// area is where the home cards lie: upright narrower than the screen,
// with room on both sides (as asked in Flytt, 2026-12-07).
func (p *Home) area() rl.Rectangle {
	a := p.Canvas().MenuRoom(p.top())
	if look.Touch && look.Portrait() {
		// as far in from the screen's edges as makes the bottom
		// corners concentric with the screen's and as round as the
		// cards' others: the screen's radius less the cards'
		edge := max(a.X, look.Corner()-control.PanelRound)
		a.Width -= 2 * (edge - a.X)
		a.X = edge
	}
	return a
}

// Draw draws the home screen: its header, then its cards. It changes
// nothing that is saved: the day is turned in update (game's updateHome).
func (p *Home) Draw() {
	switch {
	case p.HomeGroup >= 0 || p.AtPerformance:
		p.drawGroupHeader()
	case look.Touch:
		p.drawTouchHeader()
	default:
		p.drawMacHeader()
	}
	p.drawNewer()

	s := p.layout()
	for i := range s.cards {
		p.drawCard(s, i)
	}
}

// touchName is where the name stands on a phone, and the panel its staff
// runs across.
func (p *Home) touchName() (h layout.Header, x, base float32) {
	h, nameTop := p.header()
	// one radius: the panel's lower corners as round as its upper
	// ones, which follow the screen's, so the staff is cut alike at
	// both ends
	h.Corners[2], h.Corners[3] = h.Corners[0], h.Corners[1]
	x, base = p.logoAt(nameTop)
	return h, x, base
}

// PaintAhead has the header's puffed pictures (the staff, the name and
// the tag) painted beside the app's loading picture, and gives whether
// they are ready: the screen is then drawn without painting any. It is
// for the phone's header; the Mac has no loading picture.
func (p *Home) PaintAhead() (ready bool) {
	if !look.Touch || p.LogoFont.Texture.ID == 0 ||
		p.ClefFont.Texture.ID == 0 {
		return true // drawn straight from the fonts
	}
	h, x, base := p.touchName()
	size := kit.GehorSize()
	tag, text, sp := p.betaTag(x, base, size)
	pictures := []kit.Picture{
		p.StaffPicture(h.Panel, h.Corners, base, size),
		p.TagPicture(kit.Stage, tag, text, sp),
	}
	if p.LogoBig.Texture.ID != 0 && p.ClefBig.Texture.ID != 0 {
		// without the licensed font the name is not puffed
		pictures = append(pictures, p.NamePicture(size, look.InkFill))
	}
	return kit.PaintAhead(pictures...)
}

// drawTouchHeader is the header on a phone: the name on its staff, the
// chip of stars and streak, and the gear.
func (p *Home) drawTouchHeader() {
	h, x, base := p.touchName()
	// no panel behind the name: it stands on the page itself
	// the staff the clef sits on runs across the whole top bar
	p.DrawGehorStaff(h.Panel, h.Corners, x, base, kit.GehorSize(),
		look.Background, false)
	p.DrawGehor(x, base, kit.GehorSize(), look.InkFill)
	p.drawBeta(x, base, kit.GehorSize())
	// the stars and the streak in one chip, the gear by it, as
	// upright
	info, _ := p.column()
	p.drawInfoChip(info)
	p.drawGear()
}

// drawMacHeader is the header on the Mac: the name on its staff, and
// the row of gear, streak and stars at its right end (machome.go).
func (p *Home) drawMacHeader() {
	_, nameTop := p.header()
	base := nameTop + p.GehorAbove(kit.GehorSize())
	// the staff runs from the window's edge to just short of the
	// status
	end := p.macHomeStatusLeft() - MacGap
	// and it ends as a piece does, with a final barline
	p.DrawGehorStaff(rl.NewRectangle(0, 0, end, look.ScreenHeight),
		look.Corners{}, look.Margin, base, kit.GehorSize(),
		look.Background, true)
	p.DrawGehor(look.Margin, base, kit.GehorSize(), look.InkFill)
	p.drawBeta(look.Margin, base, kit.GehorSize())
	p.drawMacHomeStatus()
}

// drawCard draws home card i from the top down: its face, the title,
// what is the game's own, the words, and the bar along its foot.
//
// Every part is given the card's rectangle and its margin, and finds
// its own place from them. The rectangle is the one the face gives
// back, since a pressed card has sunk.
func (p *Home) drawCard(s *homeSnapshot, i int) {
	b := s.cards[i]
	kind, _ := p.Kind(i)
	off := kind == HomeReview && s.reviewOff
	colours := cardColoursOf(kind, off, control.Hovered(b))
	r := drawCardFace(b, colours.fill, off)
	in := s.sharedInset // every title in line (Sak 220)
	own := s.titleOwn[i]
	p.Title(b.Label, r.X+in, r.Y+in-p.CapOffset(own), own, colours.ink)
	if kind == HomeGame {
		p.drawGameParts(s, b.Label, r)
		if s.showStatus[i] {
			p.drawRankRow(s, r)
		}
	}
	p.drawCardWords(s, i, r, colours)
	if s.passedRatio[i] >= 0 {
		// the share of the lessons passed, as the bottom edge
		cc := cardCorners(r)
		look.DrawBand(r, cc, 10, 1, look.Shade(look.ButtonFill, 0.9))
		look.DrawBand(r, cc, 10, s.passedRatio[i], look.Right)
	}
}

// cardColours are what a home card is drawn in: its face, its title, and
// its status line. The description has its own (drawCardWords).
type cardColours struct{ fill, ink, status rl.Color }

// cardColoursOf is the colours of a card of the given kind. Two stand
// out from the others: the game, and the review when cards are due. off
// is the review with none due; hovered, that the pointer is on the card.
func cardColoursOf(kind int, off, hovered bool) cardColours {
	c := cardColours{look.ButtonFill, look.Ink, look.Ink}
	hover := look.HoverFill
	switch {
	case off:
		// nothing to repeat now: flat and faint, it cannot be pressed
		return cardColours{look.OffFill, look.Faint, look.Muted}
	case kind == HomeReview:
		// cards are due: blue, so it is what the eye finds after the
		// game
		c = cardColours{look.Blue, look.OnBlue, look.OnBlue}
		// the logo's blue stays: it gets a rim (drawCardFace)
		hover = look.Blue
	case kind == HomeGame:
		// the game: dark, with its three hearts, so it is what the eye
		// finds first
		c = cardColours{look.GameFill, look.OnInk, look.StarOnInk}
		hover = look.HoverOf(look.GameFill)
	}
	if hovered {
		c.fill = hover
	}
	return c
}

// cardCorners are the corners of a home card at r: on a phone they
// follow the screen's own, where the card lies near one.
func cardCorners(r rl.Rectangle) look.Corners {
	if look.Touch {
		return look.ConcentricCorners(r, control.PanelRound)
	}
	return material.RoundCorners(r, 0.1)
}

// drawCardFace draws the empty card and gives where it lies now:
// pressed, it sinks, and what stands on it, the bars along its edge too,
// is part of it and goes down with it. A card that is off lies flat.
func drawCardFace(b control.Button, fill rl.Color, off bool) rl.Rectangle {
	r := b.Rect
	if off {
		look.DrawShape(r, cardCorners(r), fill)
		return r
	}
	if _, logo := look.OnLogo(fill); logo && control.Hovered(b) {
		control.DrawRim(r, cardCorners(r))
	}
	down := control.Held(b)
	material.DrawPuffy(r, cardCorners(r), fill, down)
	if down {
		r.Y += material.Sink
	}
	return r
}

// drawGameParts is what the game's card always has besides its title: the
// hearts beside it, and the points towards the next rank along the foot.
// label is the title, which the hearts stand after.
func (p *Home) drawGameParts(s *homeSnapshot, label string,
	r rl.Rectangle) {
	ts, in := s.titleSize, s.sharedInset
	x, y := r.X+in, r.Y+in-p.CapOffset(ts)
	c := cardCorners(r)
	// the track a step toward the text's colour: lighter on the black
	// card, darker on the pale grey one in the dark
	track := look.Mix(look.GameFill, look.OnInk, 0.18)
	look.DrawBand(r, c, 14, 1, track)
	share := praise.RankShare(p.Progress.XP)
	look.DrawBand(r, c, 14, share, look.Star)

	heart := 12 * look.TextScale() // its radius
	hx := x + p.WidthIn(p.TitleFont, label, ts) + 18
	hy := y + ts*look.TextScale()/2
	for k := range p.Lives {
		material.DrawSugarHeart(hx+heart+float32(k)*(2*heart+8), hy,
			heart, look.Wrong, true)
	}
}

// drawRankRow is the row under the game's title: the rank, and at the
// right the record, big, for all to see and to beat.
func (p *Home) drawRankRow(s *homeSnapshot, r rl.Rectangle) {
	size, in := s.textSize, s.sharedInset
	rowY := r.Y + p.underTitle(s) + rankGap
	p.DrawRankLine(p.Progress.XP, r.X+in, rowY, 0, size,
		look.StarOnInk)
	if best := p.Progress.Scores["spel"]; best > 0 {
		right := r.X + r.Width - in
		num := fmt.Sprint(best)
		nw := p.WidthIn(p.DigitFont, num, 34)
		ny := rowY + (size-34)*look.TextScale()/2
		p.Digits(num, right-nw, ny, 34, look.StarOnInk)
		// a little softer than the title on the black card; the grey
		// one in the dark leaves no room for it
		soft := look.OnInk
		if !look.Dark {
			soft = look.Mix(look.OnInk, look.GameFill, 0.25)
		}
		p.TextRight("rekord", right-nw-12, rowY, size, soft)
	}
}

// drawCardWords is what stands under home card i's title: the
// description and the status line, each where there is room for it, or
// for the collection its medals. All in one size.
func (p *Home) drawCardWords(s *homeSnapshot, i int, r rl.Rectangle,
	colours cardColours) {
	size, in := s.textSize, s.sharedInset
	x, width := r.X+in, r.Width-2*in
	kind, _ := p.Kind(i)
	if about := s.abouts[i]; about != "" && s.showAbout[i] {
		p.Wrapped(about, x, r.Y+p.underTitle(s)+cardGap, size, width,
			look.Muted)
	}
	if !s.showStatus[i] {
		return
	}
	y := r.Y + p.statusTop(s, i)
	if kind == HomeCollection {
		// shown, not told: the medals and their counts
		foot := r.Y + r.Height - p.cardBand(i) - in
		DrawMedalRow(p.State, p.Medals, x, y, size, width, foot,
			colours.status)
		return
	}
	p.Wrapped(s.statuses[i], x, y, size, width, colours.status)
}

// lineCount is how many lines Wrapped draws s in at the given width: it
// is broken in the language shown, as there.
func (p *Home) lineCount(s string, size, width float32) int {
	if kit.MeasureText == nil {
		return 1
	}
	return max(1, len(kit.WrapLines(p.Tr(s), size, width)))
}

// The buttons of the home header: the stars and the streak, and the
// gear that opens the settings.
// Upright, the stars and the streak are one chip with two rows in the top
// right, and the gear stands under it (as arranged in Flytt, 2026-12-07);
// lying down they stand in the row: streak, gear, stars.

// column is the chip of stars and streak, and the gear under it, upright.
func (p *Home) column() (info, gear rl.Rectangle) {
	h, _ := p.header()
	chipH := h.Back.Rect.Height
	stars := p.WidthIn(p.DigitFont, fmt.Sprint(p.Progress.Stars), 30) +
		2*18 + 12
	streak := p.WidthIn(p.DigitFont,
		fmt.Sprint(max(p.Progress.StreakDays, 10)), 30) + 52
	w := max(stars, streak) + 2*look.Pad
	// up in the top right corner, as far from the top as from the side, its
	// corner round with the screen's (but never up under the status bar)
	ih := chipH * 1.7
	if !look.Portrait() {
		// lying down the header is low: the two side by side, in
		// one row
		w, ih = stars+streak+3*look.Pad, chipH
	}
	top := h.Back.Rect.Y
	if !look.Portrait() {
		// lying down, the chip rests on the staff's second line
		// from the bottom: its lower edge, the green bar, flush with
		// that line's lower edge, so no line shows under the green
		_, nameTop := p.header()
		base := nameTop + p.GehorAbove(kit.GehorSize())
		line := base - p.GehorSpace(kit.GehorSize()) + p.StaffThick()/2
		top = float32(math.Round(float64(line - ih)))
	}
	info = p.Frame.Nudged("info",
		rl.NewRectangle(look.ScreenWidth-look.Pad-w, top, w, ih))
	gear = rl.NewRectangle(look.ScreenWidth-look.Pad-chipH,
		info.Y+info.Height+look.Pad, chipH, chipH)
	if !look.Portrait() {
		// lying down there is no room under it: the gear stands
		// beside it, in the header, at its middle
		gear = rl.NewRectangle(info.X-look.Pad-chipH,
			info.Y+(info.Height-chipH)/2, chipH, chipH)
	}
	gear = p.Frame.Nudged("innstillingar", gear)
	return
}

// GearButton is the gear that opens the settings.
func (p *Home) GearButton() control.Button {
	switch {
	case !look.Touch:
		// drawn with the row, in drawMacHomeStatus
		return control.Button{Rect: p.macGearRect()}
	default:
		_, gear := p.column()
		small := look.Corners{look.Small, look.Small, look.Small,
			look.Small}
		return control.Button{Rect: gear, Corners: small, OnPanel: true}
	}
}

// drawGear draws the gear button: a puffed cog, like the sugar, in ink.
func (p *Home) drawGear() {
	b := p.GearButton()
	// a round button, the cog in it
	k := min(b.Rect.Width, b.Rect.Height) / 2
	b.Corners = look.Corners{k, k, k, k}
	fill := look.KeyFill
	if control.Hovered(b) {
		fill = look.HoverFill
	}
	down := control.Held(b)
	material.DrawPuffy(b.Rect, b.Corners, fill, down)
	if down {
		b.Rect.Y += material.Sink
	}
	r := min(b.Rect.Width, b.Rect.Height) * 0.3
	cog := material.SugarKey{Filled: true, Gear: true,
		Satin: material.HomeMetal}
	material.DrawSugar(b.Rect.X+b.Rect.Width/2, b.Rect.Y+b.Rect.Height/2,
		r, cog, rl.White)
}

// The streak's flame: red, with the yellow at its heart.
var (
	FlameColour     = look.Wrong
	FlameCoreColour = look.Star
)

// drawInfoChip draws the stars and the streak as one chip with two rows;
// its bottom edge is the day's goal.
func (p *Home) drawInfoChip(r rl.Rectangle) {
	prog := p.Progress
	c := look.Corners{look.Small, look.Fit(look.Pad), look.Small,
		look.Small}
	material.DrawPuffy(r, c, look.KeyFill, false)
	rowH := r.Height / 2
	ts := look.TextScale()
	// the stars
	sr := float32(12) * ts
	x, cy := r.X+look.Pad+sr, r.Y+rowH*0.55
	oneRow := !look.Portrait()
	if oneRow {
		cy = r.Y + r.Height/2
	}
	// the same star as the lesson page's chip (game's drawStarChip)
	material.DrawStarOf(x, cy, sr, prog.Stars)
	stars := fmt.Sprint(prog.Stars)
	p.Digits(stars, x+sr+12, cy-30*ts/2, 30, look.Ink)
	// the streak: under the stars, or lying down after them
	fr := float32(12) * ts
	cy = r.Y + rowH*1.35
	if oneRow {
		cy = r.Y + r.Height/2
		x += sr + 12 + p.WidthIn(p.DigitFont, stars, 30) + look.Pad + fr
	}
	flame := material.SugarKey{Colour: FlameColour,
		Filled: prog.PlayedToday(), Flame: true}
	material.DrawSugar(x, cy, fr, flame, rl.White)
	if prog.PlayedToday() {
		heart := material.SugarKey{Colour: FlameCoreColour,
			Filled: true, Flame: true, Core: true}
		material.DrawSugar(x, cy, fr, heart, rl.White)
	}
	ink := look.Ink
	days := fmt.Sprint(prog.StreakDays)
	nx := x + fr + 12
	p.Digits(days, nx, cy-30*ts/2, 30, ink)
	// as thin as the staff it stands on; on a day of catching up it
	// counts to the goal that repairs the streak
	goal := max(p.DailyGoal, prog.RepairGoal(p.DailyGoal))
	done := float32(min(prog.GoalDone, goal)) / float32(goal)
	look.DrawBand(r, c, p.StaffThick(), done, look.Right)
}
