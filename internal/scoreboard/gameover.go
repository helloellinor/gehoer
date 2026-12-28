package scoreboard

import (
	"gehoer/internal/control"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The board at the end of «Spel», the game with lives. The score is the
// large thing on it. Under it lies the level reached, with its balls in a
// tray as they stood in play and the number of the level they lead to, and
// in the same tray what the levels brought that is new. Then come the run's
// two numbers, and the rank. What is drawn is in gameparts.go.

// Game is how far a run of the game came.
type Game struct {
	Level int // the level reached, from 1
	Right int // the right answers
	// Pips are the balls filled on that level, of run.PipsPerLevel.
	Pips int
	// Fresh are the intervals that came for the first time in this run.
	Fresh []int
}

// EndButtons are the two ways on from the end of a run, where the other
// boards have them: the main one large, home under it.
func EndButtons() (again, home control.Button) {
	w, h := float32(460), float32(78)
	if look.Touch {
		h = 110
	}
	x := (look.ScreenWidth - w) / 2
	y := look.ScreenHeight - look.Pad - (h + 16 + h*0.7)
	if look.Touch && look.Portrait() {
		y = look.ScreenHeight * 0.66
	}
	again = control.Button{Rect: rl.NewRectangle(x, y, w, h),
		Label: "Ein gong til", Key: "return"}
	home = control.Button{Rect: rl.NewRectangle(x, y+h+16, w, h*0.7),
		Label: "Heim", Key: "esc"}
	return
}

// The measures of the board.
const (
	gameW   = 640 // what is in the panel, at the widest
	gamePad = 32  // from the panel's edge in to it
	trayPad = 18  // over and under what is in the tray
	newsGap = 14  // from the level down to what it brought
	barH    = 16  // the rank's bar
	// scoreInk is how high the large digits' ink is, as a share of their
	// text size, and digitAbove the empty room over it
	scoreInk, digitAbove = 0.72, 0.14
)

// The text sizes: on a phone, and on the Mac, where text is not scaled.
var (
	recordSize = sized(20, 22)
	levelSize  = sized(28, 34)
	statSize   = sized(24, 26)
	newsSize   = sized(20, 22)
	rankSize   = sized(22, 24)
)

func sized(phone, mac float32) float32 {
	if look.Touch {
		return phone
	}
	return mac
}

// lineH is how high a line of text is on the canvas.
func lineH(size float32) float32 { return size * look.TextScale() }

// gameLayout is where the parts of the board stand. The panel and the
// buttons share their outer edges, and all in the panel but the tray
// begins at x and is w wide.
type gameLayout struct {
	panel, tray rl.Rectangle
	x, w        float32

	scoreSize                      float32
	scoreY, recordY, statsY, rankY float32 // the tops

	flashY      float32 // the middle of the room for the flashes
	again, home control.Button
}

// layGame lays the board out as one group: in the middle of the screen, or
// upright with the main button where the thumb reaches.
func (b *Board) layGame() gameLayout {
	upright := look.Touch && look.Portrait()
	l := gameLayout{scoreSize: ScoreSize * 1.3}
	gap := float32(32)
	if look.Touch && !upright {
		l.scoreSize, gap = ScoreSize, 20
	}
	trayH := lineH(levelSize) + 2*trayPad
	if len(b.Result.Game.Fresh) > 0 {
		trayH += newsGap + lineH(newsSize)
	}
	// from the panel's top, each part under the one before
	l.scoreY = gamePad
	l.recordY = l.scoreY + l.scoreSize*scoreInk + 8
	trayY := l.recordY + lineH(recordSize) + gap
	l.statsY = trayY + trayH + gap
	l.rankY = l.statsY + lineH(statSize) + gap
	height := l.rankY + lineH(rankSize) + 10 + barH + gamePad

	l.again, l.home = EndButtons()
	h := l.again.Rect.Height
	l.w = min(look.ScreenWidth-2*look.Pad-2*gamePad, gameW)
	w := l.w + 2*gamePad
	left := (look.ScreenWidth - w) / 2
	top := (look.ScreenHeight - height - look.Pad - h) / 2
	if upright {
		// where the other boards' button is, but never so high that
		// the panel leaves a low screen
		top = max(look.Pad, l.again.Rect.Y-look.Pad-height)
	}
	y := top + height + look.Pad
	if upright {
		l.again.Rect = rl.NewRectangle(left, y, w, h)
		l.home.Rect = rl.NewRectangle(left, y+h+16, w, h*0.7)
	} else {
		// there is less height: the two beside each other
		third := (w - 16) / 3
		l.home.Rect = rl.NewRectangle(left, y, third, h)
		l.again.Rect = rl.NewRectangle(left+third+16, y,
			w-third-16, h)
	}
	l.panel = rl.NewRectangle(left, top, w, height)
	l.x = left + gamePad
	l.tray = rl.NewRectangle(l.x-gamePad/2, top+trayY, l.w+gamePad, trayH)
	for _, part := range []*float32{&l.scoreY, &l.recordY, &l.statsY,
		&l.rankY} {
		*part += top
	}
	// the flashes stand over the panel, near it on a tall screen: under
	// it there is no room
	l.flashY = max(top/2, top-110)
	return l
}

// GameButtons are the two ways on from the board that ends Spel.
func (b *Board) GameButtons() (again, home control.Button) {
	l := b.layGame()
	return l.again, l.home
}

// drawGameOver draws the board and its buttons.
func (b *Board) drawGameOver(now float64) {
	l := b.layGame()
	mid := look.ScreenWidth / 2
	material.DrawPuffy(l.panel, panelCorners, lit(look.ButtonFill), false)
	b.drawScore(mid, l.scoreY, l.scoreSize, l.w, now)
	b.drawRecord(mid, l.recordY, l.w, now)

	const r = look.Pad
	material.DrawCutout(l.tray, look.Corners{r, r, r, r}, look.Background)
	y := l.tray.Y + trayPad
	b.drawLevel(l.x, y+lineH(levelSize)/2, l.w)
	b.drawNews(l.x, y+lineH(levelSize)+newsGap, l.w)

	b.drawStats(l.x, l.statsY, l.w)
	b.drawRankBar(l.x, l.rankY, l.w, now)
	b.drawEndButtons(l.again, l.home, true)
}

// updateGameOver starts a new run on the first key or tap.
func (b *Board) updateGameOver() Choice {
	again, home := b.GameButtons()
	switch {
	case b.Frame.Escape() || control.Pressed(home):
		return GoHome
	case b.Frame.Enter() || b.Frame.KeyHit(rl.KeySpace) ||
		control.Pressed(again):
		return Again
	}
	return Stay
}
