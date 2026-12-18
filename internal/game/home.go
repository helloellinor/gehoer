package game

import (
	"fmt"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/kit"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The home screen: its header with the name, and the cards under it.

// homeCards are the programs followed by free practice, repetition and statistics.
func (g *core) homeCards() []control.Button {
	h, gap := float32(176), float32(22)
	cols := 2
	if look.Touch && look.Portrait() {
		cols = 1
	} else if look.Touch && g.topGroups()+4 > 6 {
		cols = 3 // lying down: more than three rows would squeeze the text
	}
	w := (look.ScreenWidth - 2*look.Margin - 30*float32(cols-1)) / float32(cols)
	top, left, colGap := g.homeTop(), float32(look.Margin), float32(30) // under the staff and its room
	if !look.Touch && g.topGroups()+4 > 6 {
		cols = 3 // three rows fit the window
	}
	sub := g.homeGroup >= 0 || g.atPerformance
	if sub && !(look.Touch && look.Portrait()) {
		cols = 3 // a group's own home: its cards in one row
	}
	w = (look.ScreenWidth - 2*look.Margin - 30*float32(cols-1)) / float32(cols)
	labels := g.homeLabels()
	cells := len(labels)
	if !look.Touch {
		// the rows fit between the staff's room and the margin at the foot
		rows := float32((cells + cols - 1) / cols)
		h = min(h, (look.ScreenHeight-look.Margin-top-(rows-1)*gap)/rows)
	}
	var cards []control.Button
	if look.Touch {
		// all on one screen under the header, out to the edges
		top, left, colGap, gap = g.homeTop(), margin2, look.Pad, look.Pad
		area := g.homeArea()
		left = area.X
		// the last row as far from the bottom edge as the cards are from the
		// side, so the bottom corners can be concentric with the screen's
		height := func(cols int) float32 {
			rows := float32((cells + cols - 1) / cols)
			return min(260, (look.ScreenHeight-top-area.X-(rows-1)*gap)/rows)
		}
		w = (area.Width - colGap*float32(cols-1)) / float32(cols)
		h = height(cols)
	}
	cell := func(i int) rl.Rectangle {
		return rl.NewRectangle(left+float32(i%cols)*(w+colGap), top+float32(i/cols)*(h+gap), w, h)
	}
	for i, l := range labels {
		cards = append(cards, control.Button{Rect: cell(i), Label: l})
	}
	return cards
}

// drawGroupHeader is a group's home's header: its title and the way
// back, as a menu page has them.
func (g *core) drawGroupHeader() {
	title := "Yting" // the Yting home: Samling and Tal
	if !g.atPerformance {
		title = g.groups[g.homeGroup].Title
	}
	if look.Touch {
		g.drawMenuHeader(title, "", true)
		return
	}
	ty := macTitleY(g.TitleFont, macMenuTitle)
	g.Title(title, look.Margin, ty, macMenuTitle, look.Ink)
	g.drawEscUnder(look.Margin, macMenuEscY(g.TitleFont))
}

// topGroups is how many groups have a card on the home screen: all
// but the pages of a group (Subs), which stand last.
func (g *core) topGroups() int {
	n := 0
	for _, gr := range g.groups {
		if gr.Under == 0 {
			n++
		}
	}
	return n
}

// homeLabels are the titles of the home cards: on the home screen the
// game, gjentaking, the groups and Yting; on a group's own home
// its programs, under their headings, and free practice.
func (g *core) homeLabels() []string {
	if g.atPerformance {
		return []string{"Samling", "Tal"}
	}
	if g.homeGroup >= 0 {
		gr := g.groups[g.homeGroup]
		var labels []string
		for _, s := range gr.Subs { // its pages, not its programs
			labels = append(labels, g.groups[s].Title)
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
	for _, gr := range g.groups[:g.topGroups()] {
		labels = append(labels, gr.Title)
	}
	return append(labels, "Yting")
}

// homeHeader is the header of the home screen: as tall as the name needs,
// with the same room above and below it as the buttons have above them.
func (g *core) homeHeader() (h headerLayout, nameTop float32) {
	h = header(false)
	// the same room round the name on every side: as far down from the top
	// to the clef's ink as in from the left to it, and as much again under
	// the staff's lowest line (studio rule: corner concentricity)
	size := kit.GehorSize()
	above := g.GehorAbove(size)
	ink := g.GehorParts(0, 0, size, g.LogoFont, g.ClefFont).Ink // from (x, baseline)
	L := g.logoX() + ink.X
	base := h.panel.Y + L - ink.Y
	if look.Touch {
		// on a phone the staff has the same margin above its top line as
		// under its bottom line, upright and lying down
		sp := g.GehorSpace(size)
		rise := -ink.Y - 4*sp
		name := "heim.notelinjer.marg.liggjande"
		if look.Portrait() {
			name = "heim.notelinjer.marg.ståande"
		}
		// tight: the clef's rise and half a gap over the top line, as much
		// under the bottom one
		m := look.ReadDial(name, float32(math.Round(float64(rise+look.Pad/2))), 0, 160)
		base = h.panel.Y + m + 4*sp
		nameTop = base - above
		h.panel.Height = base + m - h.panel.Y
		if look.Portrait() {
			// upright: name and staff a bit lower, even gaps
			// over and under; the panel's bottom stays put
			ned := look.ReadDial("heim.logo.ned.ståande", 24, 0, 80)
			base += ned
			nameTop += ned
		}
		if !look.Portrait() {
			// lying down, the buttons rest on the staff's lowest line, as notes do
			dy := base - (h.stars.Rect.Y + h.stars.Rect.Height)
			h.stars.Rect.Y += dy
			h.back.Rect.Y += dy
		}
		return
	}
	if !look.Portrait() {
		// on the Mac the room above is to the staff's top line, not the
		// clef's top: the clef rises into that room, as it does over any
		// staff, and the staff does not float low; a hair higher, half a
		// space: above the window is its title bar, which makes the empty
		// band over the staff look wider, and under it the cards' lips and
		// shade make the gap look narrower
		base = h.panel.Y + L + 3.5*g.GehorSpace(size)
	}
	nameTop = base - above
	h.panel.Height = base + L - h.panel.Y
	if look.Portrait() {
		return
	}
	// lying down, the buttons rest on the staff's lowest line, as notes do
	dy := base - (h.stars.Rect.Y + h.stars.Rect.Height)
	h.stars.Rect.Y += dy
	h.back.Rect.Y += dy
	return
}

// logoX is where the name stands on the home screen: in line with the cards.
func (g *core) logoX() float32 {
	if !look.Touch {
		return look.Margin
	}
	a := menuAreaFrom(look.ScreenHeight / 2) // measured where no camera hole narrows it
	if look.Portrait() {
		return max(a.X, look.Corner()-control.PanelRound) // as homeArea
	}
	return a.X
}

// homeTop is where the cards begin on the home screen.
func (g *core) homeTop() float32 {
	if g.homeGroup >= 0 || g.atPerformance {
		// a group's home: under its title, as a menu's content
		if look.Touch {
			return menuTop()
		}
		return macRowTop
	}
	h, nameTop := g.homeHeader()
	top := h.panel.Y + h.panel.Height + look.Pad
	if !look.Touch {
		// no paper on the Mac: the room under the staff is the gap itself
		top = h.panel.Y + h.panel.Height
	}
	if look.Touch && !look.Portrait() {
		info, _ := g.homeColumn()
		top = max(top, info.Y+info.Height+look.Pad)
	}
	if look.Touch && look.Portrait() {
		// below the clef's tail and the buttons, which hang off the paper
		sp := g.GehorSpace(kit.GehorSize())
		tail := nameTop + (kit.ClefAbove+kit.ClefBelow)*sp
		_, gear := g.homeColumn()
		top = max(top, tail+look.Pad/2, gear.Y+gear.Height+look.Pad)
	}
	return top
}

// homeArea is where the home cards lie: upright narrower than the screen,
// with room on both sides (as asked in Flytt, 2026-12-07).
func (g *core) homeArea() rl.Rectangle {
	a := menuAreaFrom(g.homeTop())
	if look.Touch && look.Portrait() {
		// as far in from the screen's edges as makes the bottom corners
		// concentric with the screen's and as round as the cards' others:
		// the screen's radius less the cards'
		edge := max(a.X, look.Corner()-control.PanelRound)
		a.Width -= 2 * (edge - a.X)
		a.X = edge
	}
	return a
}

func (g *core) drawHome() {
	if g.homeGroup >= 0 || g.atPerformance {
		g.drawGroupHeader()
	} else if look.Touch {
		h, nameTop := g.homeHeader()
		// one radius: the panel's lower corners as round as its upper ones,
		// which follow the screen's, so the staff is cut alike at both ends
		h.corners[2], h.corners[3] = h.corners[0], h.corners[1]
		// no panel behind the name: it stands on the page itself
		x, base := g.logoAt(h, nameTop)
		// the staff the clef sits on runs across the whole top bar
		g.DrawGehorStaff(h.panel, h.corners, x, base, kit.GehorSize(),
			look.Background, false)
		g.DrawGehor(x, base, kit.GehorSize(), look.InkFill)
		g.drawBeta(x, base, kit.GehorSize())
		// the stars and the streak in one chip, the gear by it, as upright
		info, _ := g.homeColumn()
		g.drawInfoChip(info)
	} else {
		_, nameTop := g.homeHeader()
		base := nameTop + g.GehorAbove(kit.GehorSize())
		// the staff runs from the window's edge to just short of the status
		end := g.macHomeStatusLeft() - macGap
		// and it ends as a piece does, with a final barline
		g.DrawGehorStaff(rl.NewRectangle(0, 0, end, look.ScreenHeight), look.Corners{}, look.Margin, base, kit.GehorSize(), look.Background, true)
		g.DrawGehor(look.Margin, base, kit.GehorSize(), look.InkFill)
		g.drawBeta(look.Margin, base, kit.GehorSize())
		g.drawMacHomeStatus()
	}
	if look.Touch && g.homeGroup < 0 && !g.atPerformance {
		g.drawGear()
	}
	g.drawNewer()

	s := g.homeLayout()
	cards, ts, size := s.cards, s.titleSize, s.textSize
	shared := s.sharedInset
	for i, b := range cards {
		fill, ink, statusInk := look.ButtonFill, look.Ink, look.Ink
		if control.Hovered(b) {
			fill = look.HoverFill
		}
		kind, _ := g.homeKind(i)
		off := kind == homeReview && s.reviewOff
		switch {
		case off:
			// nothing to repeat now: flat and faint, it cannot be pressed
			fill, ink, statusInk = look.OffFill, look.Faint, look.Muted
		case kind == homeReview:
			// cards are due: blue, so it is what the eye finds after the game
			fill, ink, statusInk = look.Blue, look.White, look.White
			if control.Hovered(b) {
				fill = look.Shade(look.Blue, 1.15)
			}
		}
		if g.isGame(i) {
			// the game: dark, with its three hearts, so it is what the eye finds first
			fill, ink, statusInk = look.InkFill, look.OnInk, look.StarOnInk
			if control.Hovered(b) {
				fill = look.HoverOf(look.InkFill)
			}
		}
		cc := material.RoundCorners(b.Rect, 0.1)
		if look.Touch {
			cc = look.ConcentricCorners(b.Rect, control.PanelRound)
		}
		if off {
			look.DrawShape(b.Rect, cc, fill)
		} else {
			down := control.Held(b)
			material.DrawPuffy(b.Rect, cc, fill, down)
			if down {
				// pressed, it sinks: what stands on it, the bars along its
				// edge too, is part of it and goes down with it
				b.Rect.Y += material.Sink
			}
		}
		in := shared // every title in line (Sak 220)
		x := b.Rect.X + in
		y := b.Rect.Y + in - g.CapOffset(ts)
		tsOwn := s.titleOwn[i]
		g.Title(b.Label, x, b.Rect.Y+in-g.CapOffset(tsOwn), tsOwn, ink)
		if g.isGame(i) {
			rowY := y + ts*look.TextScale() + 14
			g.drawRankLine(g.progress.XP, x, rowY, 0, size, look.StarOnInk)
			c := look.Corners{8.8, 8.8, 8.8, 8.8} // as DrawRectangleRounded(0.1) draws it
			if look.Touch {
				c = look.ConcentricCorners(b.Rect, control.PanelRound)
			}
			// the track a step toward the text's colour: lighter on the
			// black card, darker on the pale grey one in the dark
			look.DrawBand(b.Rect, c, 14, 1, look.Mix(look.InkFill, look.OnInk, 0.18))
			look.DrawBand(b.Rect, c, 14, rankShare(g.progress.XP), look.Star)
			// the hearts beside the title; the record big on the rank's row,
			// right, for all to see and to beat
			r := 12 * look.TextScale()
			hx := x + g.WidthIn(g.TitleFont, b.Label, ts) + 18
			for k := 0; k < maxLives; k++ {
				material.DrawSugarHeart(hx+r+float32(k)*(2*r+8), y+ts*look.TextScale()/2, r, look.Wrong, true)
			}
			if best := g.progress.Scores["spel"]; best > 0 {
				right := b.Rect.X + b.Rect.Width - in
				num := fmt.Sprint(best)
				nw := g.WidthIn(g.DigitFont, num, 34)
				ny := rowY + (size-34)*look.TextScale()/2
				g.Digits(num, right-nw, ny, 34, look.StarOnInk)
				g.TextRight("rekord", right-nw-12, rowY, size, look.Mix(look.OnInk, look.InkFill, 0.25))
			}
		}
		about, status := s.abouts[i], s.statuses[i]
		if !s.showAbout[i] {
			about = ""
		}
		// the description keeps clear of the status line: on a small card
		// it steps down in size until it fits above it
		aboutY := y + ts*look.TextScale() + cardGap
		statusY := aboutY
		if about != "" {
			statusY += float32(subLines(about, size, b.Rect.Width-2*in))*size*1.3*look.TextScale() + cardGap
		}
		aboutInk := look.Muted
		if kind == homeReview && !off {
			aboutInk = look.White
			aboutInk.A = 200
		}
		g.Wrapped(about, x, aboutY, size, b.Rect.Width-2*in, aboutInk)
		if kind == homeCollection {
			g.drawMedalRow(x, statusY, size, b.Rect.Width-2*in, b.Rect.Y+b.Rect.Height-g.cardBand(i)-in, statusInk) // shown, not told: the medals and their counts
		} else {
			g.Wrapped(status, x, statusY, size, b.Rect.Width-2*in, statusInk) // one size for all the words under a title
		}
		if kind == homeProgram || kind == homeLessons {
			// the share of the lessons passed, as the bottom edge
			cc := material.RoundCorners(b.Rect, 0.1)
			if look.Touch {
				cc = look.ConcentricCorners(b.Rect, control.PanelRound)
			}
			look.DrawBand(b.Rect, cc, 10, 1,
				look.Shade(look.ButtonFill, 0.9))
			look.DrawBand(b.Rect, cc, 10, s.passedRatio[i],
				look.Right)
		}
	}
}

// homeLayout returns the cached home-card geometry, font sizes, and card texts,
// rebuilding only when screen size, navigation state, language, progress, or
// due card status changes.
func (g *core) homeLayout() *homeSnapshot {
	now := drill.Now()
	due := g.cards.DueCount(now)
	bucket := now.Unix() / 5
	if due > 0 {
		bucket = 0
	}
	s := &g.homeSnap
	if !Arranging && s.valid &&
		s.w == look.ScreenWidth && s.h == look.ScreenHeight &&
		s.ts == look.TextScale() && s.portrait == look.Portrait() &&
		s.homeGroup == g.homeGroup &&
		s.atPerformance == g.atPerformance && s.tongue == g.Tongue &&
		s.progVer == g.progress.Version() &&
		s.cardVer == g.cards.Version() &&
		s.cardLen == len(g.cards.Cards) && s.dueCount == due &&
		s.dueBucket == bucket {
		return s
	}
	cards := g.homeCards()
	abouts := make([]string, len(cards))
	statuses := make([]string, len(cards))
	for i := range cards {
		abouts[i], statuses[i] = g.cardText(i)
	}
	fullTs := g.cardTitleSize(cards)
	ts, size, withAbout := fullTs, float32(21), false
	cardH := func(i int, b control.Button, ts, size float32,
		withAb bool) float32 {
		return g.cardContentHText(i, b, ts, size, abouts[i],
			statuses[i], withAb)
	}
	// the room below the title on card i, at the title size ts
	room := func(i int, b control.Button) float32 {
		return b.Rect.Height - g.cardBand(i) + g.CapOffset(ts)
	}
	fits := func(size float32, about bool) bool {
		for i, b := range cards {
			if cardH(i, b, ts, size, about) > room(i, b)-2*28 {
				return false
			}
		}
		return true
	}
	// the descriptions stay, on a small phone too: first the description
	// steps down, then the titles with it, as far as 0.6 of their size;
	// only cards too low even then (a phone's browser with its bars)
	// show the titles and the status alone
	for ; ts >= fullTs*0.6; ts-- {
		for size = 21; size > 12 && !fits(size, true); size-- {
		}
		withAbout = true
		for i, b := range cards {
			with := cardH(i, b, ts, size, true)
			if statuses[i] != "" || with == cardH(i, b, ts, size, false) {
				// no description (the game), or a status line, which comes
				// first: such a card decides for itself (aboutFits)
				continue
			}
			if room(i, b)-with < 2*cardMinMargin {
				withAbout = false
			}
		}
		if withAbout {
			break
		}
	}
	if !withAbout {
		ts, size = fullTs, 15
	}
	// same inner margin on every side of the card, concentric with its
	// corner; on a card too low for it the margin gives way, so the
	// content keeps cardMinMargin clear of the bottom. A card with a
	// status line too keeps its description only where both fit.
	inset := func(i int, b control.Button) (in float32, ab bool) {
		full := cardH(i, b, ts, size, true)
		ab = withAbout && room(i, b)-full >= 2*cardMinMargin
		if statuses[i] == "" {
			ab = withAbout
		}
		left := room(i, b) - cardH(i, b, ts, size, ab)
		return max(cardMinMargin, min(28, left-cardMinMargin)), ab
	}
	// one margin for all cards: the smallest any card needs
	shared := float32(28)
	showAbout := make([]bool, len(cards))
	for i, b := range cards {
		in, ab := inset(i, b)
		shared = min(shared, in)
		showAbout[i] = ab
	}
	// a half card's title steps down in size only where it must; the
	// two halves of one place take the smaller size, so they match
	fitTitle := func(c control.Button) float32 {
		s := ts
		for s > 12 && g.WidthIn(g.TitleFont, c.Label, s) >
			c.Rect.Width-2*shared {
			s--
		}
		return s
	}
	titleOwn := make([]float32, len(cards))
	for i, b := range cards {
		tsOwn := fitTitle(b)
		for j, c := range cards {
			if j != i && c.Rect.Y == b.Rect.Y &&
				c.Rect.Width == b.Rect.Width {
				tsOwn = min(tsOwn, fitTitle(c))
			}
		}
		titleOwn[i] = tsOwn
	}
	passedRatio := make([]float32, len(cards))
	for i := range cards {
		if kind, prog := g.homeKind(i); kind == homeProgram || kind == homeLessons {
			progs := []int{prog}
			if kind == homeProgram {
				progs = g.groups[prog].Programs
			}
			passed, total := 0, 0
			for _, q := range progs {
				passed += g.progress.Passed(g.programs[q])
				total += len(g.programs[q].Lessons)
			}
			if total > 0 {
				passedRatio[i] = float32(passed) /
					float32(total)
			}
		}
	}
	*s = homeSnapshot{
		valid:         true,
		w:             look.ScreenWidth,
		h:             look.ScreenHeight,
		ts:            look.TextScale(),
		portrait:      look.Portrait(),
		homeGroup:     g.homeGroup,
		atPerformance: g.atPerformance,
		tongue:        g.Tongue,
		progVer:       g.progress.Version(),
		cardVer:       g.cards.Version(),
		cardLen:       len(g.cards.Cards),
		dueCount:      due,
		dueBucket:     bucket,
		cards:         cards,
		titleSize:     ts,
		textSize:      size,
		sharedInset:   shared,
		showAbout:     showAbout,
		titleOwn:      titleOwn,
		abouts:        abouts,
		statuses:      statuses,
		passedRatio:   passedRatio,
		reviewOff:     due == 0,
	}
	return s
}

// cardGap is the room between the title, the description and the status.
const cardGap = cardMinMargin * look.MinorThird // a minor third: 14.3

// cardBand is the height of a home card's bar along its bottom edge, if any.
func (g *core) cardBand(i int) float32 {
	switch kind, _ := g.homeKind(i); kind {
	case homeGame:
		return 14
	case homeProgram, homeLessons:
		return 10
	}
	return 0
}

// isGame reports whether home card i is the game's.
func (g *core) isGame(i int) bool {
	k, _ := g.homeKind(i)
	return k == homeGame
}

// cardMinMargin is the least room a home card's content keeps from its edges.
const cardMinMargin = 12

// cardContentH is the height of what stands on home card i.
// withAbout counts the description in.
// about and status are the card's texts (cardText), read once.
func (g *core) cardContentHText(i int, b control.Button,
	titleSize, size float32, about, status string,
	withAbout bool) float32 {
	ts := look.TextScale()
	if g.isGame(i) {
		return titleSize*ts + 14 + size*ts // the game: title and the rank's row
	}
	if !withAbout {
		about = ""
	}
	h := titleSize * ts
	if about != "" {
		h += cardGap + float32(subLines(about, size, b.Rect.Width-2*28))*size*1.3*ts
	}
	if kind, _ := g.homeKind(i); kind == homeCollection {
		return h + cardGap + medalRowScale*size*ts // the medals' row, larger than a line (drawMedalRow)
	}
	if status != "" {
		// one line, or more where a narrow card breaks it
		h += cardGap + size*ts + float32(subLines(status, size, b.Rect.Width-2*28)-1)*size*1.3*ts
	}
	return h
}

// cardTitleSize is one size for the titles of all home cards: 30, or as
// much smaller as the widest title needs on narrow cards (two columns on a
// short phone screen). The game's title has its three hearts beside it.
func (g *core) cardTitleSize(cards []control.Button) float32 {
	size := float32(30)
	for ; size > 18; size-- {
		fits := true
		for i, b := range cards {
			w := g.WidthIn(g.TitleFont, b.Label, size)
			if g.isGame(i) {
				r := 12 * look.TextScale()
				w += 18 + float32(maxLives)*(2*r+8)
			}
			if b.Rect.Width < cards[0].Rect.Width*0.75 {
				continue // a half card fits its own title (drawHome)
			}
			if w > b.Rect.Width-2*28 {
				fits = false
			}
		}
		if fits {
			break
		}
	}
	return size
}

// The home cards, in order: the game, gjentaking (what is learnt stays
// learnt: it comes second), the programs, free practice, statistics.
const (
	homeGame = iota
	homeReview
	homeProgram // a group on the home screen
	homeStats
	homeCollection
	homeLessons     // a program on its group's home
	homeFree        // free practice on a group's home
	homePerformance // on the home screen: opens Samling and Tal
)

// homeKind is what home card i is, and for a group or a program which
// one.
func (g *core) homeKind(i int) (kind, program int) {
	if g.atPerformance {
		if i == 0 {
			return homeCollection, -1
		}
		return homeStats, -1
	}
	if g.homeGroup >= 0 {
		gr := g.groups[g.homeGroup]
		if i < len(gr.Subs) {
			return homeProgram, gr.Subs[i] // a page of its own
		}
		if len(gr.Subs) == 0 && i < len(gr.Programs) {
			return homeLessons, gr.Programs[i]
		}
		return homeFree, -1
	}
	switch n := g.topGroups(); {
	case i == 0:
		return homeGame, -1
	case i == 1:
		return homeReview, -1
	case i-2 < n:
		return homeProgram, i - 2 // a group
	}
	return homePerformance, -1
}

// cardText is the description and the status line of home card i.
func (g *core) cardText(i int) (about, status string) {
	kind, p := g.homeKind(i)
	switch kind {
	case homeGame:
		return // the game card draws its own: rank, record and hearts
	case homeReview:
		about = "Det du har lært, att før du gløymer det."
		total := g.cards.Count()
		switch due := g.cards.DueCount(drill.Now()); {
		case total == 0:
			status = "Ingen kort enno. Ta ein leksjon først."
		case due == 0:
			soonest, _ := g.cards.Soonest()
			status = "Ingenting no. Neste kort " + drill.InWords(soonest) + "."
		default:
			// the count says enough: the card is the call
			about, status = "", fmt.Sprintf("%d kort er klare no", due)
		}
	case homeCollection:
		about = "Medaljene dine."
		status = g.collectionStatus()
	case homeStats:
		about = "Det du forvekslar oftast."
	case homePerformance:
		about = "Medaljene dine og det du forvekslar oftast."
	case homeLessons:
		about = g.programs[p].About
	case homeFree:
		about = drill.FreeAbout[g.groups[g.homeGroup].Kind]
		if g.groups[g.homeGroup].Circle {
			about = drill.CircleFreeAbout
		}
	default:
		about = g.groups[p].About
	}
	return
}
