package game

import (
	"fmt"
	"math"

	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/kit"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// toggleLang goes on to the next language: nynorsk, bokmål, English.
func (g *core) toggleLang() {
	all := localization.Languages
	for i, l := range all {
		if l == g.Tongue {
			g.Tongue = all[(i+1)%len(all)]
			break
		}
	}
	kit.ForgetLines() // lines broken in the language before
	g.Progress.Lang = g.Tongue.Name
	g.Progress.Save()
}

// The buttons of the home header, and the settings page behind the gear.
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
	info = nudged("info", rl.NewRectangle(look.ScreenWidth-look.Pad-w, top, w, ih))
	gear = rl.NewRectangle(look.ScreenWidth-look.Pad-chipH, info.Y+info.Height+look.Pad, chipH, chipH)
	if !look.Portrait() {
		// lying down there is no room under it: the gear stands beside it,
		// in the header, at its middle
		gear = rl.NewRectangle(info.X-look.Pad-chipH, info.Y+(info.Height-chipH)/2, chipH, chipH)
	}
	gear = nudged("innstillingar", gear)
	return
}

// gearButton opens the settings.
func (g *core) gearButton() control.Button {
	switch {
	case !look.Touch:
		return control.Button{Rect: g.macGearRect()} // drawn with the row, in drawMacHomeStatus
	default:
		_, gear := g.homeColumn()
		return control.Button{Rect: gear, Corners: look.Corners{look.Small, look.Small, look.Small, look.Small}, OnPanel: true}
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
	material.DrawSugar(b.Rect.X+b.Rect.Width/2, b.Rect.Y+b.Rect.Height/2, r, material.SugarKey{Filled: true, Gear: true, Satin: material.HomeMetal}, rl.White)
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
	material.DrawSugar(x, cy, fr, material.SugarKey{Colour: colFlame, Filled: p.PlayedToday(), Flame: true}, rl.White)
	if p.PlayedToday() {
		material.DrawSugar(x, cy, fr, material.SugarKey{Colour: colFlameCore, Filled: true, Flame: true, Core: true}, rl.White)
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

// ---- the settings page ----

// settingRows are the rows of the settings page.
// They follow the lesson list's pattern (lessonlist.go, rowControl).
func (g *core) settingRows() []control.Button {
	return g.settingRowsAt(g.List.Off())
}

// settingRowsAt lays out the rows pushed up by off (with fingers they
// scroll, as the lessons do: scroll.go).
func (g *core) settingRowsAt(off float32) []control.Button {
	var rows []control.Button
	labels := []string{"Språk", "Stemme", "Risting", "Påminning", "Høyr skilnaden"}
	if !look.Touch {
		labels = append(labels, "Tangentnamn") // the names on the keys, to type: only with a keyboard
	}
	for i, label := range labels {
		r := rl.NewRectangle(look.Margin, macRowTop-off+float32(i)*macRowStep, look.ScreenWidth-2*look.Margin, macRowH)
		if look.Touch {
			// as high as a lesson's row, so the two pages read as one
			area := menuArea()
			r = rl.NewRectangle(area.X, area.Y-off+float32(i)*(menuRowH+look.Pad), area.Width, menuRowH)
		}
		rows = append(rows, control.Button{Rect: r, Label: label, Corners: rowCorners(r)})
	}
	return rows
}

func (g *core) settingValue(i int) string {
	on := func(b bool) string {
		if b {
			return "På"
		}
		return "Av"
	}
	switch i {
	case 0:
		return g.Tongue.Label
	case 1:
		return on(!g.Progress.VoiceOff)
	case 2:
		return on(!g.Progress.BuzzOff)
	case 4:
		return on(!g.Progress.CompareOff)
	case 5:
		return on(!g.Progress.KeyNamesOff)
	}
	return on(!g.Progress.RemindOff)
}

func (g *core) drawSettings() {
	if look.Touch {
		// the header last, over what has scrolled up under it
		defer g.drawMenuHeader("Innstillingar", "", true)
		defer coverAboveList()
	} else {
		// the title last, over what has scrolled up under it
		defer g.drawEscUnder(look.Margin, macMenuEscY(g.TitleFont))
		defer g.Title("Innstillingar", look.Margin, macTitleY(g.TitleFont, macMenuTitle), macMenuTitle, look.Ink)
		defer coverAboveList()
	}
	rows := g.settingRows()
	for i, b := range rows {
		over := control.Hovered(b) && !g.List.Scrolling()
		fill := look.ButtonFill
		if over {
			fill = look.HoverFill
		}
		down := over && control.Held(b)
		material.DrawPuffy(b.Rect, b.Corners, fill, down)
		if down {
			b.Rect.Y += material.Sink
		}
		ts := look.TextScale()
		// the label where a lesson's number stands, in the lesson's type
		// its capitals on the row's middle
		g.Text(b.Label, b.Rect.X+18, b.Rect.Y+b.Rect.Height/2-g.CapOffsetIn(g.TextFont, 20)-g.CapHeight(g.TextFont, 20)/2, 20, look.Ink)
		// the value in a window cut into the row at its right end, where a
		// lesson has «Lytt», the same size; the window's ground is the
		// indicator: green when on, an empty well when off
		win, wc := rowControl(b.Rect)
		v := g.settingValue(i)
		// as the back button: the light colour of a thing on a panel
		fill, ink := look.Mix(look.KeyFill, rl.Black, material.PressedDarken), look.Ink
		switch v {
		case "På":
			fill, ink = look.Right, look.White
		case "Av":
			ink = look.Muted
		}
		material.DrawCutout(win, wc, fill)
		size := controlSize()
		g.CentredIn(g.ButtonFont, v, win.X+win.Width/2,
			win.Y+(win.Height-size*ts)/2, size, ink)
	}
	// the version, small and dim under the rows, where it is set
	if Version != "" && len(rows) > 0 {
		last := rows[len(rows)-1].Rect
		g.TextCentered("Versjon "+Version, last.X+last.Width/2, last.Y+last.Height+2*look.Pad, 18, look.Muted)
	}
}

// Version is the app's version, set when it is built (package-android.sh);
// "" where it is not, and then not shown.
var Version string

func (g *core) updateSettings() {
	if g.backPressed() {
		g.Screen = commons.ScreenHome
		return
	}
	for i, b := range g.settingRows() {
		if !g.List.Chosen(b) {
			continue
		}
		switch i {
		case 0:
			g.toggleLang()
		case 1:
			g.Progress.VoiceOff = !g.Progress.VoiceOff
			if g.Progress.VoiceOff {
				g.Voice.Hush()
			}
		case 2:
			g.Progress.BuzzOff = !g.Progress.BuzzOff
			buzzOff = g.Progress.BuzzOff
			buzz(hapticTick) // so you feel it come back
		case 3:
			g.Progress.RemindOff = !g.Progress.RemindOff
			g.Progress.Save()
			g.scheduleReminder()
		case 4:
			g.Progress.CompareOff = !g.Progress.CompareOff
		case 5:
			g.Progress.KeyNamesOff = !g.Progress.KeyNamesOff
		}
		g.Progress.Save()
	}
}

// PreviewSettings opens the settings page.
func (g *Game) PreviewSettings() { g.Screen = commons.ScreenSettings }

// reviewReady reports whether any card is due, or Vekeprøve, so
// repetition can start.
func (g *core) reviewReady() bool {
	return g.Cards.DueCount(drill.Now()) > 0 || g.weeklyTestDue()
}

// PreviewReview opens a gjentaking session with two cards answered.
func (g *Game) PreviewReview() {
	// this week's Vekeprøve taken: the cards, not the test
	g.Progress.WeeklyTests = []drill.WeeklyTest{{Day: drill.Today()}}
	g.startReview()
	g.unlockAt = 0
	g.answer(g.q.choice)
	g.next()
	g.unlockAt = 0
	g.answer((g.q.choice + 1) % len(g.lesson.Choices))
}

// PreviewReviewDone plays the session to its end, mostly right, and shows
// its score board once it has counted.
func (g *Game) PreviewReviewDone() {
	g.Progress.WeeklyTests = []drill.WeeklyTest{{Day: drill.Today()}}
	g.startReview()
	for i := 0; g.Screen == commons.ScreenExercise; i++ {
		g.unlockAt = 0
		c := g.q.choice
		if i == 3 {
			c = (c + 1) % len(g.lesson.Choices)
		}
		g.answer(c)
		g.next()
	}
	g.board.at -= 3
}
