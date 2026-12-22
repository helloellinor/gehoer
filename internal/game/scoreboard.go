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

// boardLayout is where the score board's parts stand.
type boardLayout struct {
	panel rl.Rectangle // the box round it all
	barW  float32      // how wide what is in it is
	// the score's text size, and the room between the parts
	scoreSize, gap float32
	scoreY         float32 // the tops of the score,
	statsY         float32 // the run's three numbers,
	ballsY         float32 // and the row of balls and the rank
	flashY         float32 // the middle of the room for the flashes
}

// the text sizes of the run's numbers and of the names under them, and
// the room from the box's edge in to what it holds
const boardNumSize, boardNameSize, boardIn = 30, 17, 28

// boardLayoutNow lays out the board of the screen shown, the box centred
// in the room above the buttons.
func (g *Game) boardLayoutNow() boardLayout {
	ts := look.TextScale()
	var l boardLayout
	l.scoreSize = bigScoreSize * 1.3
	if look.Touch && !look.Portrait() {
		l.scoreSize = bigScoreSize * 1.1
	}
	l.barW = min(look.ScreenWidth-2*look.Margin, 640)
	statsH := (boardNumSize+boardNameSize)*ts + 4
	rankH := 22*ts + 22 + 22 + boardIn*0.6 + 14
	l.gap = 30
	switch {
	case look.Touch && look.Portrait():
		l.gap = 16 * ts
	case look.Touch:
		l.gap = 8 * ts
	}
	height := boardIn + l.scoreSize + l.gap + statsH + l.gap + rankH
	buttonsTop := g.boardButtonsTop()
	top := max(look.Pad, (buttonsTop-height)/2)
	if g.boardHeaded() {
		top = max(look.Pad+24*ts+16, top)
	}
	l.panel = rl.NewRectangle(look.ScreenWidth/2-l.barW/2-boardIn, top,
		l.barW+2*boardIn, height)
	l.scoreY = top + boardIn
	l.statsY = l.scoreY + l.scoreSize + l.gap
	l.ballsY = l.statsY + statsH + l.gap
	// where the flashes stand: never over the buttons
	l.flashY = (top + height + buttonsTop) / 2
	return l
}

// boardHeaded reports whether a line over the board tells what was
// played: a lesson, or Vekeprøve.
func (g *Game) boardHeaded() bool {
	return g.Screen == commons.ScreenResult ||
		g.Screen == commons.ScreenReviewDone && g.weeklyTest.done
}

// boardButtonsTop is where the buttons under the board begin.
func (g *Game) boardButtonsTop() float32 {
	switch {
	case g.Screen == commons.ScreenResult:
		again, next, _ := g.lessonButtons()
		return min(again.Rect.Y, next.Rect.Y)
	case g.Screen == commons.ScreenReviewDone && g.weeklyTest.done &&
		g.Cards.DueCount(drill.Now()) > 0:
		again, _, _ := g.lessonButtons()
		return again.Rect.Y
	}
	return gameOverRect().Y
}

// boardLines are what the voice says under the board when all has
// counted.
func (g *Game) boardLines() []string {
	switch g.Screen {
	case commons.ScreenResult:
		if g.lessonPassed() {
			return []string{"Leksjonen er greidd."}
		}
		return []string{"Godt forsøk!",
			fmt.Sprintf("Du treng %d %%.", drill.PassPercent)}
	case commons.ScreenReviewDone:
		switch {
		case g.Cards.DueCount(drill.Now()) == 0:
			return []string{"Ferdig for no."}
		case g.weeklyTest.done:
			return []string{"Vidare til korta?"}
		}
		return []string{"Ein gong til?"}
	}
	if g.juice.record {
		return []string{"Ein gong til?"}
	}
	return []string{"Godt forsøk!", "Ein gong til?"}
}

// boardXP is the player's points as the rank's bar shows them, since
// seconds after the run ended: the bar fills with the points of this
// run, after the score has counted.
func (g *Game) boardXP(since float64) int {
	t := min(1, max(0, (since-1.0)/1.4))
	gained := float64(g.Progress.XP - g.juice.xpStart)
	return g.juice.xpStart + int(gained*(1-math.Pow(1-t, 2)))
}

// tickBoard lets the rank rise when the bar comes to it, and says the
// closing lines: each once, however often the board is drawn.
func (g *Game) tickBoard() {
	b := &g.board
	since := look.Seconds() - b.at
	if r, _, _ := praise.RankOf(g.boardXP(since)); r > b.rank {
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
		for _, l := range g.boardLines() {
			g.say(l)
		}
	}
}

// drawBoard draws the score board: everything in one box, the score, the
// record up to the right of it as an exponent, the run's three numbers, a
// row of balls drawn by balls, then at the foot the rank and its points
// over the rank's bar along the bottom edge.
func (g *Game) drawBoard(heading string, stats []boardStat,
	balls func(cx, y float32, now float64), buttons func()) {
	now := look.Seconds()
	b := &g.board
	j := &g.juice
	ts := look.TextScale()
	cx := look.ScreenWidth / 2
	since := now - b.at
	l := g.boardLayoutNow()
	panel, scoreSize, barW := l.panel, l.scoreSize, l.barW

	near := !j.record && j.best > 0 && j.best-j.score > 0 &&
		(j.best-j.score)*5 <= j.best
	const pr = control.PanelRound
	pc := look.Corners{pr, pr, pr, pr}
	look.DrawShape(panel, pc, look.ButtonFill)
	if heading != "" {
		// what was played, over the box
		g.TextCentered(heading, cx, panel.Y-(24*ts+16), 24, look.Muted)
	}
	y := l.scoreY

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

	// the run's numbers side by side, each its name under it
	col := barW / float32(len(stats))
	for i, st := range stats {
		sx := cx - barW/2 + col*(float32(i)+0.5)
		g.CentredIn(g.TitleFont, st.n, sx, l.statsY, boardNumSize,
			look.Ink)
		g.TextCentered(st.name, sx, l.statsY+boardNumSize*ts+4,
			boardNameSize, look.Muted)
	}

	y = l.ballsY
	xp := g.boardXP(since)
	balls(cx, y+sessionPipR, now)
	g.drawRankLine(xp, cx-barW/2, y+22+22, barW, 22, look.Ink)
	look.DrawBand(panel, pc, 14, 1, look.Shade(look.ButtonFill, 0.92))
	look.DrawBand(panel, pc, 14, praise.RankShare(xp), look.Star)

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
	}
	buttons := func() {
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
		buttons = func() {
			g.drawEndButtons(again, home, due > 0)
			control.Draw(g, answers, look.ButtonFill, look.Ink,
				true)
		}
	}
	g.drawBoard(heading, stats, g.drawSessionPips, buttons)
}

// sessionPipR is the radius of the balls a board shows a session's
// answers as.
const sessionPipR = 11

// sessionPipsX is where the row of them begins, its middle at cx.
func (g *Game) sessionPipsX(cx float32) float32 {
	const r = sessionPipR
	return cx - (float32(g.sessionSize())*3*r-r)/2
}

// drawSessionPips draws the row, its middle at (cx, y).
func (g *Game) drawSessionPips(cx, y float32, now float64) {
	g.drawQuestionPips(g.sessionPipsX(cx), y, sessionPipR)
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
	heading := fmt.Sprintf("%s %d: %s", p.Title, g.lessonNo+1,
		g.lesson.Title)
	g.drawBoard(heading, []boardStat{
		{fmt.Sprintf("%d/%d", g.right, g.total), "rette"},
		{fmt.Sprintf("%d %%", g.percent()), "prosent"},
		{fmt.Sprint(g.board.bestRun), "lengste kombo"},
	}, g.drawSessionPips, func() {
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
