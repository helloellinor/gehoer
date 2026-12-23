package game

import (
	"math"

	"gehoer/internal/chips"
)

// The bridge to internal/chips, which draws the score, the stars, the
// lives and the rest at the top of the question's screen: what they show
// now, and the counting behind it.

// chips is what the chips show as the game stands now.
func (g *Game) chips() chips.View {
	j := &g.juice
	return chips.View{
		Kit:   &g.Kit,
		Hole:  g.Canvas().Hole,
		Blitz: g.mode == modeBlitz,
		Free:  g.mode == modeFree,

		Score: j.Score,
		Shown: int(j.shown + 0.5),
		Combo: g.combo(),
		Grew:  j.comboAt,
		Broke: j.comboLostAt,

		Stars:  g.Progress.Stars,
		Landed: j.starLandAt,

		Rights: g.blitz.LevelRights,
		Lives:  g.blitz.Lives,
		Lost:   g.blitz.LostAt,
		Gained: j.gainAt,

		Questions: g.sessionSize(),
		Answered:  g.sessionAnswered(),

		Right:   g.right,
		Wrong:   g.total - g.right,
		Editing: g.editing,
	}
}

// rollScore moves the score as shown towards the real one, by a frame.
func (g *Game) rollScore() {
	j := &g.juice
	// the more luck, the quicker it rolls
	speed := 9 + 4*float32(j.chipLevel)
	gap := float32(j.Score) - j.shown
	j.shown += gap * glide(speed)
	if math.Abs(float64(float32(j.Score)-j.shown)) < 0.5 {
		j.shown = float32(j.Score)
	}
}

// tickCombo notes when the combo grew or broke since the last frame.
func (g *Game) tickCombo(now float64) {
	j := &g.juice
	c := g.combo()
	switch {
	case c > j.comboSeen:
		j.comboAt = now
	case c < j.comboSeen:
		j.comboLostAt = now
	}
	j.comboSeen = c
}

// reviewSize is the most cards one gjentaking session takes.
const reviewSize = 15

// sessionSize is how many questions this lesson or session has.
func (g *Game) sessionSize() int {
	if g.mode == modeReview {
		return g.reviewTotal
	}
	return g.lesson.Questions
}
