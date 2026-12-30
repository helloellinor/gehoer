//go:build touch

package game

import (
	"gehoer/internal/chips"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// scoreParts are the places of the score and what stands beside it.
func (g *Game) scoreParts() frameParts {
	hd := g.headerNow(false)
	v := g.chips()
	t := g.titlePlace(g.headTitle, hd)
	f := frameParts{
		"the lives": ofRect(v.HeartsRect(hd)),
		"the stars": ofRect(v.StarRect(hd.Stars)),
		"the title": {t.x, t.mid, 0, t.size},
		"the balls": {t.pipsX, 0, t.pipR},
	}
	now := look.Seconds()
	g.scoreShown(f, v.PlaceScore(hd, now),
		func() { v.DrawScore(hd, now) })
	return f
}

// titleInks: the title stands in the header, whose foot the words keep under
// (TestOverlaps looks at it as it is drawn).
func (g *Game) titleInks() []rl.Rectangle { return nil }

// addCounters adds what counts at the top of the question's screen.
func (g *Game) addCounters(add func(string, rl.Rectangle, bool)) {
	hd := g.headerNow(g.q.mode == modeFree)
	v := g.chips()
	add("the back button", hd.Back.Rect, true)
	add("the stars", v.StarRect(hd.Stars), true)
	add("the score", v.ScoreRect(hd), true)
	switch {
	case g.q.mode == modeBlitz:
		add("the lives", v.HeartsRect(hd), true)
		p := g.titlePlace(g.headTitle, hd)
		add("the level's balls", rl.NewRectangle(p.pipsX, hd.TitleY,
			chips.PipsWidth(p.pipR),
			2*p.pipR*look.TextScale()), true)
	case g.q.mode == modeReview || g.q.lesson.Questions > 0:
		add("the cards left", v.ProgressRect(hd), true)
	}
	if g.q.mode == modeFree {
		add("the tally", v.TallyRect(hd), true)
		add("the pencil", g.editButton().Rect, true)
	}
}
