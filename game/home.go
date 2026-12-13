package game

import (
	"fmt"
	"math"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The home screen: its header with the name, and the cards under it.

// homeCards are the programs followed by free practice, repetition and statistics.
func (g *core) homeCards() []button {
	h, gap := float32(176), float32(22)
	cols := 2
	if touch && portrait() {
		cols = 1
	} else if touch && g.topGroups()+4 > 6 {
		cols = 3 // lying down: more than three rows would squeeze the text
	}
	w := (ScreenWidth - 2*margin - 30*float32(cols-1)) / float32(cols)
	top, left, colGap := g.homeTop(), float32(margin), float32(30) // under the staff and its room
	if !touch && g.topGroups()+4 > 6 {
		cols = 3 // three rows fit the window
	}
	sub := g.homeGroup >= 0
	if sub && !(touch && portrait()) {
		cols = 3 // a group's own home: its cards in one row
	}
	w = (ScreenWidth - 2*margin - 30*float32(cols-1)) / float32(cols)
	labels := g.homeLabels()
	// Samling and Tal share one place, each half of it: one row fewer, for
	// the programs; the same on the phone and with a mouse
	cells := len(labels) - 1
	if sub {
		cells = len(labels) // a group's home has no halves
	}
	if !touch {
		// the rows fit between the staff's room and the margin at the foot
		rows := float32((cells + cols - 1) / cols)
		h = min(h, (ScreenHeight-margin-top-(rows-1)*gap)/rows)
	}
	var cards []button
	if touch {
		// all on one screen under the header, out to the edges
		top, left, colGap, gap = g.homeTop(), margin2, pad, pad
		area := g.homeArea()
		left = area.X
		// the last row as far from the bottom edge as the cards are from the
		// side, so the bottom corners can be concentric with the screen's
		height := func(cols int) float32 {
			rows := float32((cells + cols - 1) / cols)
			return min(260, (ScreenHeight-top-area.X-(rows-1)*gap)/rows)
		}
		w = (area.Width - colGap*float32(cols-1)) / float32(cols)
		h = height(cols)
	}
	cell := func(i int) rl.Rectangle {
		return rl.NewRectangle(left+float32(i%cols)*(w+colGap), top+float32(i/cols)*(h+gap), w, h)
	}
	if sub {
		for i, l := range labels {
			cards = append(cards, button{rect: cell(i), label: l})
		}
		return cards
	}
	for i, label := range labels[:cells-1] {
		cards = append(cards, button{rect: cell(i), label: label})
	}
	shared := cell(cells - 1)
	half := (shared.Width - colGap) / 2
	for j, label := range labels[cells-1:] {
		r := shared
		r.X, r.Width = shared.X+float32(j)*(half+colGap), half
		cards = append(cards, button{rect: r, label: label})
	}
	return cards
}

// drawGroupHeader is a group's home's header: its title and the way
// back, as a menu page has them.
func (g *core) drawGroupHeader() {
	title := g.groups[g.homeGroup].Title
	if touch {
		g.drawMenuHeader(title, "", true)
		return
	}
	ty := macTitleY(g.titleFont, macMenuTitle)
	g.title(title, margin, ty, macMenuTitle, colInk)
	g.drawEscUnder(margin, macMenuEscY(g.titleFont))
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
// game, gjentaking, the groups, Samling and Tal; on a group's own home
// its programs, under their headings, and free practice.
func (g *core) homeLabels() []string {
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
	return append(labels, "Samling", "Tal")
}

// homeHeader is the header of the home screen: as tall as the name needs,
// with the same room above and below it as the buttons have above them.
func (g *core) homeHeader() (h headerLayout, nameTop float32) {
	h = header(false)
	// the same room round the name on every side: as far down from the top
	// to the clef's ink as in from the left to it, and as much again under
	// the staff's lowest line (studio rule: corner concentricity)
	size := gehorSize()
	above := g.gehorAbove(size)
	ink := g.gehorParts(0, 0, size, g.logoFont, g.clefFont).ink // from (x, baseline)
	L := g.logoX() + ink.X
	base := h.panel.Y + L - ink.Y
	if touch {
		// on a phone the staff has the same margin above its top line as
		// under its bottom line, upright and lying down
		sp := g.gehorSpace(size)
		rise := -ink.Y - 4*sp
		name := "heim.notelinjer.marg.liggjande"
		if portrait() {
			name = "heim.notelinjer.marg.ståande"
		}
		// tight: the clef's rise and half a gap over the top line, as much
		// under the bottom one
		m := ratt(name, float32(math.Round(float64(rise+pad/2))), 0, 160)
		base = h.panel.Y + m + 4*sp
		nameTop = base - above
		h.panel.Height = base + m - h.panel.Y
		if portrait() {
			// upright: name and staff a bit lower, even gaps
			// over and under; the panel's bottom stays put
			ned := ratt("heim.logo.ned.ståande", 24, 0, 80)
			base += ned
			nameTop += ned
		}
		if !portrait() {
			// lying down, the buttons rest on the staff's lowest line, as notes do
			dy := base - (h.stars.rect.Y + h.stars.rect.Height)
			h.stars.rect.Y += dy
			h.back.rect.Y += dy
		}
		return
	}
	if !portrait() {
		// on the Mac the room above is to the staff's top line, not the
		// clef's top: the clef rises into that room, as it does over any
		// staff, and the staff does not float low; a hair higher, half a
		// space: above the window is its title bar, which makes the empty
		// band over the staff look wider, and under it the cards' lips and
		// shade make the gap look narrower
		base = h.panel.Y + L + 3.5*g.gehorSpace(size)
	}
	nameTop = base - above
	h.panel.Height = base + L - h.panel.Y
	if portrait() {
		return
	}
	// lying down, the buttons rest on the staff's lowest line, as notes do
	dy := base - (h.stars.rect.Y + h.stars.rect.Height)
	h.stars.rect.Y += dy
	h.back.rect.Y += dy
	return
}

// logoX is where the name stands on the home screen: in line with the cards.
func (g *core) logoX() float32 {
	if !touch {
		return margin
	}
	a := menuAreaFrom(ScreenHeight / 2) // measured where no camera hole narrows it
	if portrait() {
		return max(a.X, corner()-panelRound) // as homeArea
	}
	return a.X
}

// homeTop is where the cards begin on the home screen.
func (g *core) homeTop() float32 {
	if g.homeGroup >= 0 {
		// a group's home: under its title, as a menu's content
		if touch {
			return menuTop()
		}
		return macRowTop
	}
	h, nameTop := g.homeHeader()
	top := h.panel.Y + h.panel.Height + pad
	if !touch {
		// no paper on the Mac: the room under the staff is the gap itself
		top = h.panel.Y + h.panel.Height
	}
	if touch && !portrait() {
		info, _ := g.homeColumn()
		top = max(top, info.Y+info.Height+pad)
	}
	if touch && portrait() {
		// below the clef's tail and the buttons, which hang off the paper
		sp := g.gehorSpace(gehorSize())
		tail := nameTop + (clefAbove+clefBelow)*sp
		_, gear := g.homeColumn()
		top = max(top, tail+pad/2, gear.Y+gear.Height+pad)
	}
	return top
}

// homeArea is where the home cards lie: upright narrower than the screen,
// with room on both sides (as asked in Flytt, 2026-12-07).
func (g *core) homeArea() rl.Rectangle {
	a := menuAreaFrom(g.homeTop())
	if touch && portrait() {
		// as far in from the screen's edges as makes the bottom corners
		// concentric with the screen's and as round as the cards' others:
		// the screen's radius less the cards'
		edge := max(a.X, corner()-panelRound)
		a.Width -= 2 * (edge - a.X)
		a.X = edge
	}
	return a
}

func (g *core) drawHome() {
	if g.homeGroup >= 0 {
		g.drawGroupHeader()
	} else if touch {
		h, nameTop := g.homeHeader()
		// one radius: the panel's lower corners as round as its upper ones,
		// which follow the screen's, so the staff is cut alike at both ends
		h.corners[2], h.corners[3] = h.corners[0], h.corners[1]
		// no panel behind the name: it stands on the page itself
		x, base := g.logoAt(h, nameTop)
		// the staff the clef sits on runs across the whole top bar
		g.drawGehorStaff(h.panel, h.corners, x, base, gehorSize(),
			colBackground, false)
		g.drawGehor(x, base, gehorSize(), colInkFill)
		g.drawBeta(x, base, gehorSize())
		// the stars and the streak in one chip, the gear by it, as upright
		info, _ := g.homeColumn()
		g.drawInfoChip(info)
	} else {
		_, nameTop := g.homeHeader()
		base := nameTop + g.gehorAbove(gehorSize())
		// the staff runs from the window's edge to just short of the status
		end := g.macHomeStatusLeft() - macGap
		// and it ends as a piece does, with a final barline
		g.drawGehorStaff(rl.NewRectangle(0, 0, end, ScreenHeight), corners{}, margin, base, gehorSize(), colBackground, true)
		g.drawGehor(margin, base, gehorSize(), colInkFill)
		g.drawBeta(margin, base, gehorSize())
		g.drawMacHomeStatus()
	}
	if touch && g.homeGroup < 0 {
		g.drawGear()
	}
	g.drawNewer()

	// one size for every description: the largest that fits above the
	// status line on every card
	cards := g.homeCards()
	fullTs := g.cardTitleSize(cards)
	ts, size, withAbout := fullTs, float32(21), false
	fits := func(size float32, about bool) bool {
		for i, b := range cards {
			if g.cardContentH(i, b, ts, size, about) > b.rect.Height-2*28+g.capOffset(ts)-g.cardBand(i) {
				return false
			}
		}
		return true
	}
	// the descriptions stay, on a small phone too: first the description
	// steps down, then the titles with it, as far as 0.6 of their size; only cards too low even then (a phone's browser with its bars)
	// show the titles and the status alone
	for ; ts >= fullTs*0.6; ts-- {
		for size = 21; size > 12 && !fits(size, true); size-- {
		}
		withAbout = true
		for i, b := range cards {
			with := g.cardContentH(i, b, ts, size, true)
			if _, status := g.cardText(i); status != "" || with == g.cardContentH(i, b, ts, size, false) {
				// no description (the game), or a status line, which comes
				// first: such a card decides for itself (aboutFits)
				continue
			}
			if b.rect.Height-g.cardBand(i)-with+g.capOffset(ts) < 2*cardMinMargin {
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
	// same inner margin on every side of the card
	// concentric with the card's corner: the title's ink stands as far
	// down from the top edge as in from the left (as in Kommunikator,
	// Kritiskeboks.konsentrisk)
	// on a card too low for it the margin gives way, the same on
	// every side, so the content keeps cardMinMargin clear of the bottom
	// a card with a status line too keeps its description only where
	// both fit
	inset := func(i int, b button) (in float32, ab bool) {
		ab = withAbout && b.rect.Height-g.cardBand(i)-g.cardContentH(i, b, ts, size, true)+g.capOffset(ts) >= 2*cardMinMargin
		if _, status := g.cardText(i); status == "" {
			ab = withAbout
		}
		room := b.rect.Height - g.cardBand(i) - g.cardContentH(i, b, ts, size, ab) + g.capOffset(ts)
		return max(cardMinMargin, min(28, room-cardMinMargin)), ab
	}
	for i, b := range cards {
		fill, ink, statusInk := colButton, colInk, colInk
		if hovered(b) {
			fill = colHover
		}
		kind, prog := g.homeKind(i)
		off := kind == homeReview && !g.reviewReady()
		switch {
		case off:
			// nothing to repeat now: flat and faint, it cannot be pressed
			fill, ink, statusInk = colOff, colFaint, colMuted
		case kind == homeReview:
			// cards are due: blue, so it is what the eye finds after the game
			fill, ink, statusInk = colBlue, colWhite, colWhite
			if hovered(b) {
				fill = shade(colBlue, 1.15)
			}
		}
		if g.isGame(i) {
			// the game: dark, with its three hearts, so it is what the eye finds first
			fill, ink, statusInk = colInkFill, colOnInk, colStarOnInk
			if hovered(b) {
				fill = hoverOf(colInkFill)
			}
		}
		cc := roundCorners(b.rect, 0.1)
		if touch {
			cc = concentricCorners(b.rect, panelRound)
		}
		if off {
			drawShape(b.rect, cc, fill)
		} else {
			down := held(b)
			drawPuffy(b.rect, cc, fill, down)
			if down {
				// pressed, it sinks: what stands on it, the bars along its
				// edge too, is part of it and goes down with it
				b.rect.Y += sink
			}
		}
		in, ab := inset(i, b)
		// the two halves of one place (Samling and Tal) share the smaller
		// margin, so their titles stand in line; whole cards beside them
		// keep their own
		for j, c := range cards {
			if j != i && c.rect.Y == cards[i].rect.Y && c.rect.Width == cards[i].rect.Width && c.rect.Width < cards[0].rect.Width*0.75 {
				o, _ := inset(j, c)
				in = min(in, o)
			}
		}
		x := b.rect.X + in
		y := b.rect.Y + in - g.capOffset(ts)
		// a half card's title steps down in size only where it must, its
		// capitals still standing at the margin; the two halves of one
		// place take the smaller size, so their titles match
		fit := func(c button) float32 {
			s := ts
			for s > 12 && g.widthIn(g.titleFont, c.label, s) > c.rect.Width-2*in {
				s--
			}
			return s
		}
		tsOwn := fit(b)
		for j, c := range cards {
			if j != i && c.rect.Y == cards[i].rect.Y && c.rect.Width == cards[i].rect.Width {
				tsOwn = min(tsOwn, fit(c))
			}
		}
		g.title(b.label, x, b.rect.Y+in-g.capOffset(tsOwn), tsOwn, ink)
		if g.isGame(i) {
			rowY := y + ts*textScale() + 14
			g.drawRankLine(g.progress.XP, x, rowY, 0, size, colStarOnInk)
			c := corners{8.8, 8.8, 8.8, 8.8} // as DrawRectangleRounded(0.1) draws it
			if touch {
				c = concentricCorners(b.rect, panelRound)
			}
			// the track a step toward the text's colour: lighter on the
			// black card, darker on the pale grey one in the dark
			drawBand(b.rect, c, 14, 1, mix(colInkFill, colOnInk, 0.18))
			drawBand(b.rect, c, 14, rankShare(g.progress.XP), colStar)
			// the hearts beside the title; the record big on the rank's row,
			// right, for all to see and to beat
			r := 12 * textScale()
			hx := x + g.widthIn(g.titleFont, b.label, ts) + 18
			for k := 0; k < maxLives; k++ {
				drawSugarHeart(hx+r+float32(k)*(2*r+8), y+ts*textScale()/2, r, colWrong, true)
			}
			if best := g.progress.Scores["spel"]; best > 0 {
				right := b.rect.X + b.rect.Width - in
				num := fmt.Sprint(best)
				nw := g.widthIn(g.digitFont, num, 34)
				ny := rowY + (size-34)*textScale()/2
				g.digits(num, right-nw, ny, 34, colStarOnInk)
				g.textRight("rekord", right-nw-12, rowY, size, mix(colOnInk, colInkFill, 0.25))
			}
		}
		about, status := g.cardText(i)
		if !ab {
			about = ""
		}
		// the description keeps clear of the status line: on a small card
		// it steps down in size until it fits above it
		aboutY := y + ts*textScale() + cardGap
		statusY := aboutY
		if about != "" {
			statusY += float32(subLines(about, size, b.rect.Width-2*in))*size*1.3*textScale() + cardGap
		}
		aboutInk := colMuted
		if kind == homeReview && !off {
			aboutInk = colWhite
			aboutInk.A = 200
		}
		g.wrapped(about, x, aboutY, size, b.rect.Width-2*in, aboutInk)
		if kind == homeCollection {
			g.drawMedalRow(x, statusY, size, b.rect.Width-2*in, b.rect.Y+b.rect.Height-g.cardBand(i)-in, statusInk) // shown, not told: the medals and their counts
		} else {
			g.wrapped(status, x, statusY, size, b.rect.Width-2*in, statusInk) // one size for all the words under a title
		}
		if p := prog; kind == homeProgram || kind == homeLessons {
			// the share of the lessons passed, as the bottom edge
			cc := roundCorners(b.rect, 0.1)
			if touch {
				cc = concentricCorners(b.rect, panelRound)
			}
			// a group: the share of all its programs' lessons
			progs := []int{p}
			if kind == homeProgram {
				progs = g.groups[p].Programs
			}
			passed, total := 0, 0
			for _, q := range progs {
				passed += g.progress.passed(g.programs[q])
				total += len(g.programs[q].Lessons)
			}
			drawBand(b.rect, cc, 10, 1, shade(colButton, 0.9))
			drawBand(b.rect, cc, 10,
				float32(passed)/float32(total), colRight)
		}
	}
}

// cardGap is the room between the title, the description and the status.
const cardGap = cardMinMargin * minorThird // a minor third: 14.3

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
func (g *core) cardContentH(i int, b button, titleSize, size float32, withAbout bool) float32 {
	ts := textScale()
	if g.isGame(i) {
		return titleSize*ts + 14 + size*ts // the game: title and the rank's row
	}
	about, status := g.cardText(i)
	if !withAbout {
		about = ""
	}
	h := titleSize * ts
	if about != "" {
		h += cardGap + float32(subLines(about, size, b.rect.Width-2*28))*size*1.3*ts
	}
	if kind, _ := g.homeKind(i); kind == homeCollection {
		return h + cardGap + medalRowScale*size*ts // the medals' row, larger than a line (drawMedalRow)
	}
	if status != "" {
		// one line, or more where a narrow card breaks it
		h += cardGap + size*ts + float32(subLines(status, size, b.rect.Width-2*28)-1)*size*1.3*ts
	}
	return h
}

// cardTitleSize is one size for the titles of all home cards: 30, or as
// much smaller as the widest title needs on narrow cards (two columns on a
// short phone screen). The game's title has its three hearts beside it.
func (g *core) cardTitleSize(cards []button) float32 {
	size := float32(30)
	for ; size > 18; size-- {
		fits := true
		for i, b := range cards {
			w := g.widthIn(g.titleFont, b.label, size)
			if g.isGame(i) {
				r := 12 * textScale()
				w += 18 + float32(maxLives)*(2*r+8)
			}
			if b.rect.Width < cards[0].rect.Width*0.75 {
				continue // a half card fits its own title (drawHome)
			}
			if w > b.rect.Width-2*28 {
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
	homeLessons // a program on its group's home
	homeFree    // free practice on a group's home
)

// homeKind is what home card i is, and for a group or a program which
// one.
func (g *core) homeKind(i int) (kind, program int) {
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
	case i-2 == n:
		return homeCollection, -1
	}
	return homeStats, -1
}

// cardText is the description and the status line of home card i.
func (g *core) cardText(i int) (about, status string) {
	kind, p := g.homeKind(i)
	switch kind {
	case homeGame:
		return // the game card draws its own: rank, record and hearts
	case homeReview:
		about = "Det du har lært, att før du gløymer det."
		total := g.cards.count()
		switch due := g.cards.dueCount(time.Now()); {
		case total == 0:
			status = "Ingen kort enno. Ta ein leksjon først."
		case due == 0:
			soonest, _ := g.cards.soonest()
			status = "Ingenting no. Neste kort " + inWords(soonest) + "."
		default:
			// the count says enough: the card is the call
			about, status = "", fmt.Sprintf("%d kort er klare no", due)
		}
	case homeCollection:
		about = "Medaljene dine."
		status = g.collectionStatus()
	case homeStats:
		about = "Det du forvekslar oftast."
	case homeLessons:
		about = g.programs[p].About
	case homeFree:
		about = freeAbout[g.groups[g.homeGroup].Kind]
		if g.groups[g.homeGroup].Circle {
			about = circleFreeAbout
		}
	default:
		about = g.groups[p].About
	}
	return
}
