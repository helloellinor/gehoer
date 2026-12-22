package game

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/praise"
	"gehoer/internal/voice"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The score board at the end of a run of the game or of a gjentaking
// session: the score counting up, the record, three numbers of the run, a
// row of balls, and the rank's bar filling with the points won.

// board is the end of a run as its score board keeps it.
type board struct {
	at      float64 // when the run ended
	rank    int     // the rank shown, as the bar fills
	invited bool    // the voice has said its closing lines
	flashY  float32 // the middle of the room where the flashes stand
	bestRun int     // the longest combo in the run
}

// boardGuard is how long a board takes no key or tap: one meant for the
// last question is not taken as a choice on the board.
const boardGuard = 0.25

// boardStat is one of the run's numbers, with its name under it.
type boardStat struct{ n, name string }

// endRun ends the run and shows its score board on screen s.
func (g *Game) endRun(s commons.Screen) {
	g.board.at = look.Seconds()
	control.TapsFrom = g.board.at + boardGuard
	g.board.rank, _, _ = praise.RankOf(g.juice.xpStart)
	g.juice.pops, g.juice.sparks = nil, nil // the board starts clean
	// and quiet: nothing left of the last question is said or played
	// over it
	g.Voice.CancelTimed()
	g.Voice.Hush()
	g.compare = nil
	g.Player.Stop()
	g.schedule = g.schedule[:0]
	g.Screen = s
	if g.juice.record {
		gold := []rl.Color{look.Star, look.Shade(look.Star, 1.3)}
		g.burst(look.ScreenWidth/2, 300, 36, gold, g.board.at+0.6)
	}
}

// drawBoard draws the score board: everything in one box, the score, the
// record up to the right of it as an exponent, the run's three numbers, a
// row of balls drawn by balls, then at the foot the rank and its points
// over the rank's bar along the bottom edge; the box centred in the room
// above the buttons. Once all has counted, the voice says lines.
func (g *Game) drawBoard(heading string, stats []boardStat,
	balls func(cx, y float32, now float64), lines []string,
	buttonsTop float32, buttons func()) {
	now := look.Seconds()
	b := &g.board
	j := &g.juice
	ts := look.TextScale()
	cx := look.ScreenWidth / 2
	since := now - b.at

	scoreSize := float32(bigScoreSize * 1.3)
	if look.Touch && !look.Portrait() {
		scoreSize = bigScoreSize * 1.1
	}
	near := !j.record && j.best > 0 && j.best-j.score > 0 &&
		(j.best-j.score)*5 <= j.best
	const in = 28
	barW := min(look.ScreenWidth-2*look.Margin, 640)
	numSize, labelSize := float32(30), float32(17)
	scoreH := scoreSize
	statsH := (numSize+labelSize)*ts + 4
	rankH := 22*ts + 22 + 22 + in*0.6 + 14
	gap := float32(30)
	switch {
	case look.Touch && look.Portrait():
		gap = 16 * ts
	case look.Touch:
		gap = 8 * ts
	}
	height := in + scoreH + gap + statsH + gap + rankH
	top := max(look.Pad, (buttonsTop-height)/2)
	if heading != "" {
		top = max(look.Pad+24*ts+16, top)
	}
	panel := rl.NewRectangle(cx-barW/2-in, top, barW+2*in, height)
	const pr = control.PanelRound
	pc := look.Corners{pr, pr, pr, pr}
	look.DrawShape(panel, pc, look.ButtonFill)
	if heading != "" {
		// what was played, over the box
		g.TextCentered(heading, cx, top-(24*ts+16), 24, look.Muted)
	}
	y := top + in

	// the score counts up from nothing, quickly
	t := min(1, since/0.9)
	ease := 1 - math.Pow(1-t, 3)
	shown := fmt.Sprint(int(float64(j.score)*ease + 0.5))
	size := scoreSize
	if j.record && t >= 1 {
		size *= swell(since-0.9, 0.12)
	}
	color := look.Ink
	if j.record {
		color = look.Star
	}
	w := rl.MeasureTextEx(g.BigFont, shown, size, 0).X
	rl.DrawTextEx(g.BigFont, shown,
		rl.NewVector2(cx-w/2, y+(scoreSize-size)/2), size, 0, color)
	// the record, up and to the right of the score, its top on the
	// score's: placed by the score's full width, so it stands still as
	// it counts
	full := rl.MeasureTextEx(g.BigFont, fmt.Sprint(j.score), scoreSize, 0)
	ex := cx + full.X/2 + 16
	switch {
	case j.record && since > 0.6:
		// in two lines, so it keeps inside the box
		sw := swell(since-0.6, 0.2)
		g.Title("Ny", ex, y+4, 20*sw, look.Star)
		g.Title("rekord!", ex, y+4+24*ts, 20*sw, look.Star)
	case near:
		g.Text(fmt.Sprintf("rekord %d", j.best), ex, y, 22, look.Wrong)
		g.Text(fmt.Sprintf("berre %d unna", j.best-j.score), ex,
			y+26*ts, 18, look.Wrong)
	case !j.record && j.best > 0:
		g.Text(fmt.Sprintf("rekord %d", j.best), ex, y, 22, look.Muted)
	}
	y += scoreSize + gap

	// the run's numbers side by side, each its name under it
	col := barW / float32(len(stats))
	for i, st := range stats {
		sx := cx - barW/2 + col*(float32(i)+0.5)
		g.CentredIn(g.TitleFont, st.n, sx, y, numSize, look.Ink)
		g.TextCentered(st.name, sx, y+numSize*ts+4, labelSize,
			look.Muted)
	}
	y += statsH + gap

	// the rank bar fills with the points of this run, after the score
	// has counted
	rt := min(1, max(0, (since-1.0)/1.4))
	gained := float64(g.Progress.XP - j.xpStart)
	xp := j.xpStart + int(gained*(1-math.Pow(1-rt, 2)))
	if r, _, _ := praise.RankOf(xp); r > b.rank {
		// a new rank: its name, sparks and a buzz, as he says it; only
		// the highest reached, when the bar comes to it, not each on
		// the way
		top, _, _ := praise.RankOf(g.Progress.XP)
		if since > 1.0 && b.rank >= 0 && r == top {
			name := praise.RankName(r) + "!"
			st := voice.Style{Color: look.Star, Size: 40}
			g.speak(name, st, func() {
				c := g.juice.flashCentre
				gold := []rl.Color{look.Star,
					look.Shade(look.Star, 1.3)}
				g.burst(c.X, c.Y, 30, gold, look.Seconds())
				buzz(hapticHeavy)
			})
		}
		b.rank = r
	}
	if since > 2.6 && !b.invited {
		// and then, low and slow, what is left to say
		b.invited = true
		for _, l := range lines {
			g.say(l)
		}
	}
	balls(cx, y+11, now)
	g.drawRankLine(xp, cx-barW/2, y+22+22, barW, 22, look.Ink)
	look.DrawBand(panel, pc, 14, 1, look.Shade(look.ButtonFill, 0.92))
	look.DrawBand(panel, pc, 14, praise.RankShare(xp), look.Star)
	// where the flashes stand: never over the buttons
	b.flashY = (panel.Y + panel.Height + buttonsTop) / 2

	buttons()
}

// drawEndButtons draws the two ways on from a board: the main one large
// (off when it cannot be taken), home under it.
func (g *Game) drawEndButtons(again, home control.Button, againOn bool) {
	again.Size, home.Size = 30, 24
	if look.Touch {
		const pr = control.PanelRound
		again.Corners = look.Corners{pr, pr, pr, pr}
		home.Corners = again.Corners
	}
	if againOn {
		control.Draw(g, again, look.InkFill, look.OnInk, true)
	} else {
		control.Draw(g, again, look.OffFill, look.Faint, false)
	}
	control.Draw(g, home, look.ButtonFill, look.Ink, true)
}

// reviewBoard reports whether the end of gjentaking shows a score board:
// when a session was played, and not when there was nothing to play.
func (g *Game) reviewBoard() bool { return g.total > 0 }

// drawReviewBoard is the score board of a gjentaking session: the cards
// right, the longest combo and the cards still due; the session's answers
// as balls.
func (g *Game) drawReviewBoard() {
	again, home := gameOverButtons()
	due := g.Cards.DueCount(drill.Now())
	lines := []string{"Ferdig for no."}
	if due > 0 {
		lines = []string{"Ein gong til?"}
	}
	heading, stats := "", []boardStat{
		{fmt.Sprintf("%d/%d", g.right, g.total), "rette"},
		{fmt.Sprint(g.board.bestRun), "lengste kombo"},
		{fmt.Sprint(due), "kort att"},
	}
	if t := g.weeklyTest; t.done {
		// Vekeprøve: no combo, as nothing was told; last week's instead
		heading, stats[1] = "Vekeprøve", boardStat{"–", "førre veke"}
		if t.hadLast {
			l := t.last
			stats[1].n = fmt.Sprintf("%d/%d", l.Right, l.Total)
		}
		if due > 0 {
			lines = []string{"Vidare til korta?"}
		}
	}
	buttonsTop, buttons := again.Rect.Y, func() {
		g.drawEndButtons(again, home, due > 0)
	}
	if g.weeklyTest.done && due == 0 {
		// nothing more to do: the answers large
		again.Label = "Sjå svara"
		buttons = func() { g.drawEndButtons(again, home, true) }
	} else if g.weeklyTest.done {
		// the lesson board's three: on to the cards large, and under
		// it the answers and home
		again, answers, home := g.lessonButtons()
		again.Label, answers.Label = "Vidare til korta", "Sjå svara"
		answers.Key = "" // Enter is the large one's
		answers.Size = 24
		if look.Touch {
			p := float32(control.PanelRound)
			answers.Corners = look.Corners{p, p, p, p}
		}
		buttonsTop, buttons = again.Rect.Y, func() {
			g.drawEndButtons(again, home, due > 0)
			control.Draw(g, answers, look.ButtonFill, look.Ink,
				true)
		}
	}
	g.drawBoard(heading, stats, func(cx, y float32, now float64) {
		const r = 11
		x := cx - (float32(g.sessionSize())*3*r-r)/2
		g.weeklyTest.pipsAt = rl.NewVector2(x, y) // tapped: see update
		g.drawQuestionPips(x, y, r)
	}, lines, buttonsTop, buttons)
}

// updateReviewBoard goes home, or on to the next cards if any are due.
func (g *Game) updateReviewBoard() {
	again, home := gameOverButtons()
	if look.Seconds()-g.board.at < boardGuard {
		return // not by a tap meant for the last question
	}
	if t := &g.weeklyTest; t.done {
		// Vekeprøve: its answers, all, or the one of a ball tapped
		answers := again // with no cards due, the large one
		if g.Cards.DueCount(drill.Now()) > 0 {
			again, answers, home = g.lessonButtons()
		}
		if control.Pressed(answers) || answers == again && enter() {
			t.lit = -1
			g.Screen = commons.ScreenWeeklyTestAnswers
			return
		}
		for i, b := range g.weeklyTestPipButtons() {
			if control.Pressed(b) {
				t.lit = i
				g.Screen = commons.ScreenWeeklyTestAnswers
				g.playWeeklyTestAnswer(i)
				return
			}
		}
	}
	switch {
	case escape() || control.Pressed(home):
		g.Voice.Hush()
		g.Screen = commons.ScreenHome
	case (enter() || keyHit(rl.KeySpace) || control.Pressed(again)) &&
		g.Cards.DueCount(drill.Now()) > 0:
		g.startReview()
	}
}

// lessonButtons are the ways on from a lesson's board: the one to take
// large (the next lesson once this one is passed, else this one again),
// and under it, side by side, the other and home.
func (g *Game) lessonButtons() (again, next, home control.Button) {
	big, small := gameOverButtons()
	w := (small.Rect.Width - 16) / 2
	s := small.Rect
	left := rl.NewRectangle(s.X, s.Y, w, s.Height)
	right := rl.NewRectangle(s.X+w+16, s.Y, w, s.Height)
	again = control.Button{Label: "Ein gong til", Key: "mellomrom"}
	next = control.Button{Label: "Neste leksjon", Key: "return"}
	home = control.Button{Rect: right, Label: "Heim", Key: "esc"}
	if g.lessonPassed() && g.hasNextLesson() {
		next.Rect, again.Rect = big.Rect, left
	} else {
		again.Rect, next.Rect = big.Rect, left
	}
	return
}

// lessonPassed reports whether the lesson just played is passed.
func (g *Game) lessonPassed() bool { return g.percent() >= drill.PassPercent }

// drawLessonBoard is a lesson's score board: the answers right, the share
// right (green when passed), the longest combo; the answers as balls.
func (g *Game) drawLessonBoard() {
	p := g.Programs[g.program]
	again, next, home := g.lessonButtons()
	lines := []string{"Godt forsøk!",
		fmt.Sprintf("Du treng %d %%.", drill.PassPercent)}
	if g.lessonPassed() {
		lines = []string{"Leksjonen er greidd."}
	}
	heading := fmt.Sprintf("%s %d: %s", p.Title, g.lessonNo+1,
		g.lesson.Title)
	g.drawBoard(heading, []boardStat{
		{fmt.Sprintf("%d/%d", g.right, g.total), "rette"},
		{fmt.Sprintf("%d %%", g.percent()), "prosent"},
		{fmt.Sprint(g.board.bestRun), "lengste kombo"},
	}, func(cx, y float32, now float64) {
		const r = 11
		g.drawQuestionPips(cx-(float32(g.sessionSize())*3*r-r)/2, y, r)
	}, lines, min(again.Rect.Y, next.Rect.Y), func() {
		// the one to take large and dark, the other and home light
		// under it
		main, other := again, next
		if next.Rect == gameOverRect() {
			main, other = next, again
		}
		main.Size, other.Size, home.Size = 30, 24, 24
		if look.Touch {
			const pr = control.PanelRound
			c := look.Corners{pr, pr, pr, pr}
			main.Corners, other.Corners, home.Corners = c, c, c
		}
		control.Draw(g, main, look.InkFill, look.OnInk, true)
		if other.Label == "Neste leksjon" && !g.hasNextLesson() {
			control.Draw(g, other, look.OffFill, look.Faint, false)
		} else {
			control.Draw(g, other, look.ButtonFill, look.Ink, true)
		}
		control.Draw(g, home, look.ButtonFill, look.Ink, true)
	})
}

// gameOverRect is where the large button of a board stands.
func gameOverRect() rl.Rectangle {
	big, _ := gameOverButtons()
	return big.Rect
}

// updateLessonBoard: again, the next lesson, or home.
func (g *Game) updateLessonBoard() {
	again, next, home := g.lessonButtons()
	if look.Seconds()-g.board.at < boardGuard {
		return // not by a tap meant for the last question
	}
	switch {
	case escape() || control.Pressed(home):
		g.Voice.Hush()
		g.Screen = commons.ScreenHome
	case keyHit(rl.KeySpace) || control.Pressed(again):
		g.startLesson(g.program, g.lessonNo)
	case g.hasNextLesson() && (enter() || control.Pressed(next)):
		g.startLesson(g.program, g.lessonNo+1)
	}
}
