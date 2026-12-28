// Package scoreboard is the boards that end a run: a lesson's, a
// gjentaking session's, a Vekeprøve's with its answers, and the game's.
//
// The score counts up, with the record beside it; under it stand three
// numbers of the run, a row of balls, and the rank's bar, filling with
// the points won.
//
// The game hands a Board the Result of a run (Show). Each frame it asks
// what was chosen (Update), lets the board move and is told what
// happened on it (Tick), and has it drawn (Draw). Draw changes nothing.
// The board itself says nothing and leads nowhere: the voice, the sparks
// and the way on are the game's.
//
// It builds on internal/commons, the state every screen shares, and
// imports nothing of package game. The keys come in through Frame.
package scoreboard

import (
	"fmt"
	"math"

	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/effects"
	"gehoer/internal/kit"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/praise"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Board is the end of a run as its board shows it. Which of the boards
// it is, commons.State.Screen tells.
//
// The game keeps one Board and fills in State and Frame once, before the
// first frame.
type Board struct {
	// State is what every screen shares. It is embedded, so b.Text
	// and b.Progress reach it directly.
	*commons.State

	// Frame is what the game around the board provides.
	Frame Frame

	// Result is the run the board shows, set by Show.
	Result Result

	// Lit is the row lit on the page of a Vekeprøve's answers: the one
	// played last, or -1 for none.
	Lit int

	at      float64 // when the run ended
	rank    int     // the rank shown, as the bar fills
	invited bool    // the closing lines have been given to be said
}

// Frame is what the boards need from the game around them: the keys. An
// interface keeps the dependency one way: game knows scoreboard,
// scoreboard knows only this.
type Frame interface {
	// Enter reports whether return went down this frame, on either
	// part of the keyboard.
	Enter() bool
	// Escape reports whether esc went down, or the phone's back
	// gesture came.
	Escape() bool
	// KeyHit reports whether key k went down this frame, and notes
	// that a screen took it.
	KeyHit(k int32) bool
}

// Result is how a run went, as the game counted it.
type Result struct {
	// Run is the score, and the record it was to beat.
	Run praise.Run
	// XPStart is the player's points in all as the run began: the
	// rank's bar fills from there.
	XPStart int

	// Right is how many of the Total answers were right, and Percent
	// the share of them.
	Right, Total, Percent int
	// Answers are right or wrong, in the order given.
	Answers []bool
	// Questions is how many questions the run was to have.
	Questions int
	// BestCombo is the most right answers in a row.
	BestCombo int

	// Heading is what was played, written over a lesson's board.
	Heading string
	// HasNext is set when there is a next lesson, and it is open.
	HasNext bool

	// Test is the Vekeprøve that was taken; nil after any other run.
	Test *Test
	// Game is how far a run of the game came. It is empty after any
	// other run.
	Game Game
}

// Events are what happened on the board in one frame, for the game to
// say and to celebrate. The zero Events are none.
type Events struct {
	// NewRank is the name of a rank the bar has just come to.
	NewRank string
	// Closing are the lines that end the board: how it went, and an
	// invitation to go on.
	Closing []string
}

// Choice is what the player chose on a board.
type Choice int

const (
	// Stay is nothing chosen yet.
	Stay Choice = iota
	// GoHome leaves for the home screen.
	GoHome
	// Again is the same run once more; in gjentaking, the next cards.
	Again
	// NextLesson goes on to the lesson after this one.
	NextLesson
	// SeeAnswers opens the answers of the Vekeprøve, with the one in
	// Lit to be played.
	SeeAnswers
)

const (
	// guard is how long a board takes no key or tap: one meant for the
	// last question is not taken as a choice on the board.
	guard = 0.25
	// rankFrom is when the rank's bar begins to fill, after the score
	// has counted, and rankFills how long it takes.
	rankFrom, rankFills = 1.0, 1.4
	// closingAt is when the closing lines are said.
	closingAt = 2.6
)

// Show puts the result of a run that ended now on the board, and starts
// it from the beginning.
func (b *Board) Show(r Result, now float64) {
	b.Result = r
	b.Lit = -1
	b.at = now
	b.rank, _, _ = praise.RankOf(r.XPStart)
	b.invited = false
	control.TapsFrom = now + guard
}

// Skip lets some seconds of the board pass at once, for a picture of it
// when it has counted (cmd/preview).
func (b *Board) Skip(seconds float64) { b.at -= seconds }

// xp is the player's points as the rank's bar shows them: the bar fills
// with the points of this run, quickly at first.
func (b *Board) xp(now float64) int {
	t := min(1, max(0, (now-b.at-rankFrom)/rankFills))
	start := b.Result.XPStart
	gained := float64(b.Progress.XP - start)
	return start + int(gained*(1-math.Pow(1-t, 2)))
}

// Tick lets the rank rise when the bar comes to it, and tells of it and
// of the closing lines: each once, however often the board is drawn.
func (b *Board) Tick(now float64) Events {
	var e Events
	since := now - b.at
	if r, _, _ := praise.RankOf(b.xp(now)); r > b.rank {
		// only the highest rank reached is told, when the bar comes to
		// it, not each on the way
		top, _, _ := praise.RankOf(b.Progress.XP)
		if since > rankFrom && r == top {
			e.NewRank = praise.RankName(r)
		}
		b.rank = r
	}
	if since > closingAt && !b.invited {
		b.invited = true
		e.Closing = b.closing()
	}
	return e
}

// closing are the lines said under the board when all has counted.
func (b *Board) closing() []string {
	switch b.Screen {
	case commons.ScreenResult:
		if b.passed() {
			return []string{"Leksjonen er greidd."}
		}
		return []string{"Godt forsøk!",
			fmt.Sprintf("Du treng %d %%.", drill.PassPercent)}
	case commons.ScreenReviewDone:
		switch {
		case b.due() == 0:
			return []string{"Ferdig for no."}
		case b.Result.Test != nil:
			return []string{"Vidare til korta?"}
		}
		return []string{"Ein gong til?"}
	}
	if b.Result.Run.Record {
		return []string{"Ein gong til?"}
	}
	return []string{"Godt forsøk!", "Ein gong til?"}
}

// due is how many cards are due in gjentaking now.
func (b *Board) due() int { return b.Cards.DueCount(drill.Now()) }

// Update gives what the player chose on the board this frame.
func (b *Board) Update(now float64) Choice {
	if now-b.at < guard {
		return Stay // not by a tap meant for the last question
	}
	switch b.Screen {
	case commons.ScreenResult:
		return b.updateLesson()
	case commons.ScreenReviewDone:
		return b.updateReview()
	}
	return b.updateGameOver()
}

// Draw draws the board of the screen shown.
func (b *Board) Draw(now float64) {
	switch b.Screen {
	case commons.ScreenResult:
		b.drawLesson(now)
	case commons.ScreenReviewDone:
		b.drawReview(now)
	default:
		b.drawGameOver(now)
	}
}

// ScoreSize is the text size the score is measured from: a major seventh
// over the menu title, 109.4. The game loads the big digits at it.
const ScoreSize = layout.MacMenuTitle * look.MajorSeventh

// the text sizes of the run's numbers and of the names under them, and
// the room from the box's edge in to what it holds
const numSize, nameSize, inset = 30, 17, 28

// ballR is the radius of the balls on a board.
const ballR = 11

// Layout is where the board's parts stand.
type Layout struct {
	// Panel is the box round it all.
	Panel rl.Rectangle
	// ScoreY, StatsY and BallsY are the tops of the score, of the
	// run's three numbers, and of the row of balls with the rank.
	ScoreY, StatsY, BallsY float32
	// FlashY is the middle of the room for the flashes.
	FlashY float32

	barW      float32 // how wide what is in the box is
	scoreSize float32 // the score's text size
}

// Layout lays out the board of the screen shown, the box centred in the
// room above the buttons.
func (b *Board) Layout() Layout {
	if b.Screen == commons.ScreenGameOver {
		l := b.layGame()
		return Layout{Panel: l.panel, ScoreY: l.scoreY, StatsY: l.statsY,
			BallsY: l.tray.Y, FlashY: l.flashY}
	}
	ts := look.TextScale()
	var l Layout
	l.scoreSize = ScoreSize * 1.3
	if look.Touch && !look.Portrait() {
		l.scoreSize = ScoreSize * 1.1
	}
	l.barW = min(look.ScreenWidth-2*look.Margin, 640)
	statsH := (numSize+nameSize)*ts + 4
	rankH := 22*ts + 22 + 22 + inset*0.6 + 14
	gap := float32(30) // the room between the parts
	switch {
	case look.Touch && look.Portrait():
		gap = 16 * ts
	case look.Touch:
		gap = 8 * ts
	}
	height := inset + l.scoreSize + gap + statsH + gap + rankH
	buttonsTop := b.buttonsTop()
	top := max(look.Pad, (buttonsTop-height)/2)
	if b.headed() {
		top = max(look.Pad+24*ts+16, top)
	}
	l.Panel = rl.NewRectangle(look.ScreenWidth/2-l.barW/2-inset, top,
		l.barW+2*inset, height)
	l.ScoreY = top + inset
	l.StatsY = l.ScoreY + l.scoreSize + gap
	l.BallsY = l.StatsY + statsH + gap
	// where the flashes stand: never over the buttons
	l.FlashY = (top + height + buttonsTop) / 2
	return l
}

// headed reports whether a line over the board tells what was played: a
// lesson, or Vekeprøve.
func (b *Board) headed() bool {
	return b.Screen == commons.ScreenResult ||
		b.Screen == commons.ScreenReviewDone && b.Result.Test != nil
}

// buttonsTop is where the buttons under the board begin.
func (b *Board) buttonsTop() float32 {
	switch {
	case b.Screen == commons.ScreenResult:
		again, next, _ := b.LessonButtons()
		return min(again.Rect.Y, next.Rect.Y)
	case b.Screen == commons.ScreenReviewDone && b.Result.Test != nil &&
		b.due() > 0:
		again, _, _ := b.LessonButtons()
		return again.Rect.Y
	}
	big, _ := EndButtons()
	return big.Rect.Y
}

// stat is one of the run's numbers, with its name under it.
type stat struct{ n, name string }

// panelCorners are the corners of the box, and of a phone's buttons.
var panelCorners = look.Corners{control.PanelRound, control.PanelRound,
	control.PanelRound, control.PanelRound}

// drawBox draws what the boards have in common down to the balls: the
// box with the heading over it, the score, the record up to the right of
// it as an exponent, and the run's numbers.
func (b *Board) drawBox(l Layout, heading string, stats []stat,
	now float64) {
	run := &b.Result.Run
	ts := look.TextScale()
	cx := float32(look.ScreenWidth) / 2
	since := now - b.at

	look.DrawShape(l.Panel, panelCorners, look.ButtonFill)
	if heading != "" {
		// what was played, over the box
		b.TextCentered(heading, cx, l.Panel.Y-(24*ts+16), 24,
			look.Muted)
	}
	y := l.ScoreY

	// the score, and up to the right of it the record, its top on the
	// score's. The two are placed by the score's full width, so they stand
	// still as it counts
	wide := b.scoreWide(l.scoreSize)
	note := b.recordNote(l.barW - wide - recordGap)
	left := cx - wide/2
	if len(note) > 0 {
		// to the left of the middle where the record needs the room
		left = min(left, cx+l.barW/2-b.noteWide(note)-recordGap-wide)
	}
	b.drawCount(left+wide, y, l.scoreSize, now)
	if !run.Record || since > 0.6 {
		b.drawNote(note, left+wide+recordGap, y)
	}

	// the run's numbers side by side, each its name under it
	col := l.barW / float32(len(stats))
	for i, st := range stats {
		sx := cx - l.barW/2 + col*(float32(i)+0.5)
		b.CentredIn(b.TitleFont, st.n, sx, l.StatsY, numSize,
			look.Ink)
		b.TextCentered(st.name, sx, l.StatsY+numSize*ts+4, nameSize,
			look.Muted)
	}
}

// recordGap is the room between the score and the record beside it.
const recordGap = 16

// noteLine is a line of what is told of the record beside the score.
type noteLine struct {
	text   string
	size   float32
	colour rl.Color
}

// recordNote is what is told of the record, in the player's language and in
// lines no wider than room where they can be broken: a new record, how near
// it was, or the record.
func (b *Board) recordNote(room float32) []noteLine {
	run := &b.Result.Run
	near := run.NearlyBeaten()
	ink := look.Muted
	switch {
	case run.Record:
		return []noteLine{{b.Tr("Ny"), 20, look.Star},
			{b.Tr("rekord!"), 20, look.Star}}
	case near:
		ink = look.Wrong
	case run.Best <= 0:
		return nil
	}
	var note []noteLine
	add := func(text string, size float32) {
		text = b.Tr(text)
		for _, line := range kit.WrapLines(text, size, room) {
			note = append(note, noteLine{line, size, ink})
		}
	}
	add(fmt.Sprintf("rekord %d", run.Best), 22)
	if near {
		add(fmt.Sprintf("berre %d unna", run.Left()), 18)
	}
	return note
}

// noteFont is the font of the record's lines: a new one stands in the
// title's.
func (b *Board) noteFont() rl.Font {
	if b.Result.Run.Record {
		return b.TitleFont
	}
	return b.TextFont
}

// noteWide is how wide the widest of the lines is.
func (b *Board) noteWide(note []noteLine) (w float32) {
	for _, l := range note {
		w = max(w, kit.Measure(b.noteFont(), l.text,
			l.size*look.TextScale()))
	}
	return w
}

// drawNote draws the lines from (x, y) down.
func (b *Board) drawNote(note []noteLine, x, y float32) {
	ts, font := look.TextScale(), b.noteFont()
	for _, l := range note {
		write := func(x, y float32, c rl.Color) {
			kit.DrawLetters(font, l.text, x, y, l.size, c)
		}
		if b.Result.Run.Record {
			effects.Edged(x, y+4, effects.OutlineOf(l.size*ts),
				l.colour, write)
		} else {
			write(x, y, l.colour)
		}
		y += (l.size + 4) * ts
	}
}

// drawRank draws the foot of the box: the rank and its points, over the
// rank's bar along the bottom edge.
func (b *Board) drawRank(l Layout, now float64) {
	xp := b.xp(now)
	b.DrawRankLine(xp, look.ScreenWidth/2-l.barW/2, l.BallsY+22+22, l.barW,
		22, look.Ink)
	look.DrawBand(l.Panel, panelCorners, 14, 1,
		look.Shade(look.ButtonFill, 0.92))
	look.DrawBand(l.Panel, panelCorners, 14, praise.RankShare(xp),
		look.Star)
}

// answersLeft is where the row of a run's answers begins, its middle at
// the screen's.
func (b *Board) answersLeft() float32 {
	n := float32(b.Result.Questions)
	return look.ScreenWidth/2 - (n*3*ballR-ballR)/2
}

// drawAnswerBalls shows the run's questions as balls from (x, cy): green
// for a right answer, red for a wrong one, and rings for those never
// answered, the first of them blue. It returns the width.
func (b *Board) drawAnswerBalls(x, cy float32) float32 {
	r := float32(ballR)
	answers := b.Result.Answers
	for i := range b.Result.Questions {
		px := x + r + float32(i)*3*r
		switch {
		case i < len(answers) && answers[i]:
			material.DrawSugarBall(px, cy, r, look.Right, true)
		case i < len(answers):
			material.DrawSugarBall(px, cy, r, look.Wrong, true)
		case i == len(answers):
			material.DrawSugarBall(px, cy, r, look.Blue, false)
		default:
			material.DrawSugarBall(px, cy, r, look.Faint, false)
		}
	}
	return float32(b.Result.Questions)*3*r - r
}

// drawEndButtons draws the two ways on from a board: the main one large
// (off when it cannot be taken), home under it.
func (b *Board) drawEndButtons(again, home control.Button, againOn bool) {
	again.Size, home.Size = 30, 24
	if look.Touch {
		again.Corners, home.Corners = panelCorners, panelCorners
	}
	if againOn {
		control.Draw(b, again, look.MainFill, look.OnMain, true)
	} else {
		control.Draw(b, again, look.OffFill, look.Faint, false)
	}
	control.Draw(b, home, look.ButtonFill, look.Ink, true)
}
