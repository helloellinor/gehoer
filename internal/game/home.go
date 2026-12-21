package game

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/kit"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/menus"
	"gehoer/internal/praise"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The home screen: its header with the name, and the cards under it.

// homeCards are the programs followed by free practice, repetition and
// statistics.
func (g *core) homeCards() []control.Button {
	h, gap := float32(176), float32(22)
	cols := 2
	if look.Touch && look.Portrait() {
		cols = 1
	} else if look.Touch && g.topGroups()+4 > 6 {
		// lying down: more than three rows would squeeze the text
		cols = 3
	}
	// the width of a card in cols columns
	width := func(cols int) float32 {
		return (look.ScreenWidth - 2*look.Margin -
			30*float32(cols-1)) / float32(cols)
	}
	w := width(cols)
	// under the staff and its room
	top, left, colGap := g.homeTop(), float32(look.Margin), float32(30)
	if !look.Touch && g.topGroups()+4 > 6 {
		cols = 3 // three rows fit the window
	}
	sub := g.HomeGroup >= 0 || g.AtPerformance
	if sub && !(look.Touch && look.Portrait()) {
		cols = 3 // a group's own home: its cards in one row
	}
	w = width(cols)
	labels := g.homeLabels()
	cells := len(labels)
	if !look.Touch {
		// the rows fit between the staff's room and the margin at the
		// foot
		rows := float32((cells + cols - 1) / cols)
		room := look.ScreenHeight - look.Margin - top
		h = min(h, (room-(rows-1)*gap)/rows)
	}
	var cards []control.Button
	if look.Touch {
		// all on one screen under the header, out to the edges
		top, left = g.homeTop(), margin2
		colGap, gap = look.Pad, look.Pad
		area := g.homeArea()
		left = area.X
		// the last row as far from the bottom edge as the cards are
		// from the side, so the bottom corners can be concentric with
		// the screen's
		height := func(cols int) float32 {
			rows := float32((cells + cols - 1) / cols)
			room := look.ScreenHeight - top - area.X
			return min(260, (room-(rows-1)*gap)/rows)
		}
		w = (area.Width - colGap*float32(cols-1)) / float32(cols)
		h = height(cols)
	}
	cell := func(i int) rl.Rectangle {
		return rl.NewRectangle(left+float32(i%cols)*(w+colGap),
			top+float32(i/cols)*(h+gap), w, h)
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
	if !g.AtPerformance {
		title = g.Groups[g.HomeGroup].Title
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
	for _, gr := range g.Groups {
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
	if g.AtPerformance {
		return []string{"Samling", "Tal"}
	}
	if g.HomeGroup >= 0 {
		gr := g.Groups[g.HomeGroup]
		var labels []string
		for _, s := range gr.Subs { // its pages, not its programs
			labels = append(labels, g.Groups[s].Title)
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
	for _, gr := range g.Groups[:g.topGroups()] {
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
	// from (x, baseline)
	ink := g.GehorParts(0, 0, size, g.LogoFont, g.ClefFont).Ink
	L := g.logoX() + ink.X
	base := h.panel.Y + L - ink.Y
	if look.Touch {
		// on a phone the staff has the same margin above its top line
		// as under its bottom line, upright and lying down
		sp := g.GehorSpace(size)
		rise := -ink.Y - 4*sp
		name := "heim.notelinjer.marg.liggjande"
		if look.Portrait() {
			name = "heim.notelinjer.marg.ståande"
		}
		// tight: the clef's rise and half a gap over the top line, as
		// much under the bottom one
		tight := float32(math.Round(float64(rise + look.Pad/2)))
		m := look.ReadDial(name, tight, 0, 160)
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
			// lying down, the buttons rest on the staff's lowest
			// line, as notes do
			dy := base - (h.stars.Rect.Y + h.stars.Rect.Height)
			h.stars.Rect.Y += dy
			h.back.Rect.Y += dy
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
	// measured where no camera hole narrows it
	a := menuAreaFrom(look.ScreenHeight / 2)
	if look.Portrait() {
		// as homeArea
		return max(a.X, look.Corner()-control.PanelRound)
	}
	return a.X
}

// homeTop is where the cards begin on the home screen.
func (g *core) homeTop() float32 {
	if g.HomeGroup >= 0 || g.AtPerformance {
		// a group's home: under its title, as a menu's content
		if look.Touch {
			return menuTop()
		}
		return macRowTop
	}
	h, nameTop := g.homeHeader()
	top := h.panel.Y + h.panel.Height + look.Pad
	if !look.Touch {
		// no paper on the Mac: the room under the staff is the gap
		// itself
		top = h.panel.Y + h.panel.Height
	}
	if look.Touch && !look.Portrait() {
		info, _ := g.homeColumn()
		top = max(top, info.Y+info.Height+look.Pad)
	}
	if look.Touch && look.Portrait() {
		// below the clef's tail and the buttons, which hang off the
		// paper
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
		// as far in from the screen's edges as makes the bottom
		// corners concentric with the screen's and as round as the
		// cards' others: the screen's radius less the cards'
		edge := max(a.X, look.Corner()-control.PanelRound)
		a.Width -= 2 * (edge - a.X)
		a.X = edge
	}
	return a
}

func (g *core) drawHome() {
	if g.HomeGroup >= 0 || g.AtPerformance {
		g.drawGroupHeader()
	} else if look.Touch {
		h, nameTop := g.homeHeader()
		// one radius: the panel's lower corners as round as its upper
		// ones, which follow the screen's, so the staff is cut alike at
		// both ends
		h.corners[2], h.corners[3] = h.corners[0], h.corners[1]
		// no panel behind the name: it stands on the page itself
		x, base := g.logoAt(h, nameTop)
		// the staff the clef sits on runs across the whole top bar
		g.DrawGehorStaff(h.panel, h.corners, x, base, kit.GehorSize(),
			look.Background, false)
		g.DrawGehor(x, base, kit.GehorSize(), look.InkFill)
		g.drawBeta(x, base, kit.GehorSize())
		// the stars and the streak in one chip, the gear by it, as
		// upright
		info, _ := g.homeColumn()
		g.drawInfoChip(info)
	} else {
		_, nameTop := g.homeHeader()
		base := nameTop + g.GehorAbove(kit.GehorSize())
		// the staff runs from the window's edge to just short of the
		// status
		end := g.macHomeStatusLeft() - macGap
		// and it ends as a piece does, with a final barline
		g.DrawGehorStaff(rl.NewRectangle(0, 0, end, look.ScreenHeight),
			look.Corners{}, look.Margin, base, kit.GehorSize(),
			look.Background, true)
		g.DrawGehor(look.Margin, base, kit.GehorSize(), look.InkFill)
		g.drawBeta(look.Margin, base, kit.GehorSize())
		g.drawMacHomeStatus()
	}
	if look.Touch && g.HomeGroup < 0 && !g.AtPerformance {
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
			// nothing to repeat now: flat and faint, it cannot
			// be pressed
			fill, ink = look.OffFill, look.Faint
			statusInk = look.Muted
		case kind == homeReview:
			// cards are due: blue, so it is what the eye finds
			// after the game
			fill, ink, statusInk = look.Blue, look.White, look.White
			if control.Hovered(b) {
				fill = look.Shade(look.Blue, 1.15)
			}
		}
		if g.isGame(i) {
			// the game: dark, with its three hearts, so it is what
			// the eye finds first
			fill, ink, statusInk = look.InkFill, look.OnInk,
				look.StarOnInk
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
				// pressed, it sinks: what stands on it, the
				// bars along its edge too, is part of it and
				// goes down with it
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
			xp := g.Progress.XP
			g.drawRankLine(xp, x, rowY, 0, size, look.StarOnInk)
			// as DrawRectangleRounded(0.1) draws it
			c := look.Corners{8.8, 8.8, 8.8, 8.8}
			if look.Touch {
				const pr = control.PanelRound
				c = look.ConcentricCorners(b.Rect, pr)
			}
			// the track a step toward the text's colour: lighter
			// on the black card, darker on the pale grey one in
			// the dark
			track := look.Mix(look.InkFill, look.OnInk, 0.18)
			look.DrawBand(b.Rect, c, 14, 1, track)
			share := praise.RankShare(xp)
			look.DrawBand(b.Rect, c, 14, share, look.Star)
			// the hearts beside the title; the record big on the
			// rank's row, right, for all to see and to beat
			r := 12 * look.TextScale()
			hx := x + g.WidthIn(g.TitleFont, b.Label, ts) + 18
			hy := y + ts*look.TextScale()/2
			for k := 0; k < maxLives; k++ {
				hk := hx + r + float32(k)*(2*r+8)
				material.DrawSugarHeart(hk, hy, r, look.Wrong,
					true)
			}
			if best := g.Progress.Scores["spel"]; best > 0 {
				right := b.Rect.X + b.Rect.Width - in
				num := fmt.Sprint(best)
				nw := g.WidthIn(g.DigitFont, num, 34)
				ny := rowY + (size-34)*look.TextScale()/2
				g.Digits(num, right-nw, ny, 34, look.StarOnInk)
				soft := look.Mix(look.OnInk, look.InkFill,
					0.25)
				g.TextRight("rekord", right-nw-12, rowY, size,
					soft)
			}
		}
		about, status := s.abouts[i], s.statuses[i]
		if !s.showAbout[i] {
			about = ""
		}
		// the description keeps clear of the status line: on a small
		// card it steps down in size until it fits above it
		aboutY := y + ts*look.TextScale() + cardGap
		statusY := aboutY
		if about != "" {
			n := float32(subLines(about, size, b.Rect.Width-2*in))
			statusY += n*size*1.3*look.TextScale() + cardGap
		}
		aboutInk := look.Muted
		if kind == homeReview && !off {
			aboutInk = look.White
			aboutInk.A = 200
		}
		g.Wrapped(about, x, aboutY, size, b.Rect.Width-2*in, aboutInk)
		if kind == homeCollection {
			// shown, not told: the medals and their counts
			foot := b.Rect.Y + b.Rect.Height - g.cardBand(i) - in
			menus.DrawMedalRow(&g.State, medalRecord{g}, x,
				statusY, size, b.Rect.Width-2*in, foot,
				statusInk)
		} else {
			// one size for all the words under a title
			g.Wrapped(status, x, statusY, size, b.Rect.Width-2*in,
				statusInk)
		}
		if kind == homeProgram || kind == homeLessons {
			// the share of the lessons passed, as the bottom edge
			cc := material.RoundCorners(b.Rect, 0.1)
			if look.Touch {
				const pr = control.PanelRound
				cc = look.ConcentricCorners(b.Rect, pr)
			}
			look.DrawBand(b.Rect, cc, 10, 1,
				look.Shade(look.ButtonFill, 0.9))
			look.DrawBand(b.Rect, cc, 10, s.passedRatio[i],
				look.Right)
		}
	}
}

// PreviewHome goes back to the home screen.
func (g *Game) PreviewHome() {
	g.Screen, g.HomeGroup, g.AtPerformance = commons.ScreenHome, -1, false
}

// The buttons of the home header: the stars and the streak, and the
// gear that opens the settings (internal/menus).
// Upright, the stars and the streak are one chip with two rows in the top
// right, and the gear stands under it (as arranged in Flytt, 2026-12-07);
// lying down they stand in the row: streak, gear, stars.

// homeColumn is the chip of stars and streak, and the gear under it, upright.
func (g *core) homeColumn() (info, gear rl.Rectangle) {
	h, _ := g.homeHeader()
	chipH := h.back.Rect.Height
	stars := g.WidthIn(g.DigitFont, fmt.Sprint(g.Progress.Stars), 30) +
		2*18 + 12
	streak := g.WidthIn(g.DigitFont,
		fmt.Sprint(max(g.Progress.StreakDays, 10)), 30) + 52
	w := max(stars, streak) + 2*look.Pad
	// up in the top right corner, as far from the top as from the side, its
	// corner round with the screen's (but never up under the status bar)
	ih := chipH * 1.7
	if !look.Portrait() {
		// lying down the header is low: the two side by side, in one row
		w, ih = stars+streak+3*look.Pad, chipH
	}
	top := h.back.Rect.Y
	if !look.Portrait() {
		// lying down, the chip rests on the staff's second line from the
		// bottom: its lower edge, the green bar, flush with that line's
		// lower edge, so no line shows under the green
		_, nameTop := g.homeHeader()
		base := nameTop + g.GehorAbove(kit.GehorSize())
		line := base - g.GehorSpace(kit.GehorSize()) + g.StaffThick()/2
		top = float32(math.Round(float64(line - ih)))
	}
	info = nudged("info",
		rl.NewRectangle(look.ScreenWidth-look.Pad-w, top, w, ih))
	gear = rl.NewRectangle(look.ScreenWidth-look.Pad-chipH,
		info.Y+info.Height+look.Pad, chipH, chipH)
	if !look.Portrait() {
		// lying down there is no room under it: the gear stands beside it,
		// in the header, at its middle
		gear = rl.NewRectangle(info.X-look.Pad-chipH,
			info.Y+(info.Height-chipH)/2, chipH, chipH)
	}
	gear = nudged("innstillingar", gear)
	return
}

// gearButton opens the settings.
func (g *core) gearButton() control.Button {
	switch {
	case !look.Touch:
		// drawn with the row, in drawMacHomeStatus
		return control.Button{Rect: g.macGearRect()}
	default:
		_, gear := g.homeColumn()
		small := look.Corners{look.Small, look.Small, look.Small,
			look.Small}
		return control.Button{Rect: gear, Corners: small, OnPanel: true}
	}
}

// drawGear draws the gear button: a puffed cog, like the sugar, in ink.
func (g *core) drawGear() {
	b := g.gearButton()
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

// drawInfoChip draws the stars and the streak as one chip with two rows;
// its bottom edge is the day's goal.
func (g *core) drawInfoChip(r rl.Rectangle) {
	p := g.Progress
	p.RollDay()
	c := look.Corners{look.Small, look.Fit(look.Pad), look.Small, look.Small}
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
	// the same star as the lesson page's chip (drawStarChip)
	drawStarOf(x, cy, sr, p.Stars)
	stars := fmt.Sprint(p.Stars)
	g.Digits(stars, x+sr+12, cy-30*ts/2, 30, look.Ink)
	// the streak: under the stars, or lying down after them
	fr := float32(12) * ts
	cy = r.Y + rowH*1.35
	if oneRow {
		cy = r.Y + r.Height/2
		x += sr + 12 + g.WidthIn(g.DigitFont, stars, 30) + look.Pad + fr
	}
	flame := material.SugarKey{Colour: colFlame,
		Filled: p.PlayedToday(), Flame: true}
	material.DrawSugar(x, cy, fr, flame, rl.White)
	if p.PlayedToday() {
		heart := material.SugarKey{Colour: colFlameCore, Filled: true,
			Flame: true, Core: true}
		material.DrawSugar(x, cy, fr, heart, rl.White)
	}
	ink := look.Ink
	days := fmt.Sprint(p.StreakDays)
	nx := x + fr + 12
	g.Digits(days, nx, cy-30*ts/2, 30, ink)
	// as thin as the staff it stands on; on a day of catching up it
	// counts to the goal that repairs the streak
	goal := max(dailyGoal, p.RepairGoal(dailyGoal))
	done := float32(min(p.GoalDone, goal)) / float32(goal)
	look.DrawBand(r, c, g.StaffThick(), done, look.Right)
}
