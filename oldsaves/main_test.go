package game

import (
	"gehoer/internal/drill"
	"gehoer/internal/run"
)

// What main calls things.

func rightChoice(g *Game) int { return g.q.Choice }

func onWeekly(g *Game) bool { return g.weeklyTest.Running }

func livesLeft(g *Game) int { return g.blitz.Lives }

func readLog(g *Game) { g.readAnswers() }

func struggles(g *Game, k drill.Kind, shape int, bass bool) bool {
	m := g.masteryOf(k, shape, bass)
	return m.Struggled()
}

// bonusOpen reports whether a hidden tone waits to be named, and gives
// its name.
func bonusOpen(g *Game) (name string, open bool) {
	if g.bonus.State != run.BonusOpen {
		return "", false
	}
	return g.bonus.Names[0], true
}

func typeBonus(g *Game, name string) { g.bonus.Typed = name }

func answerLadder(g *Game, right bool) {
	g.ladderPage.Answer(g.ladderPage.Question.IsHalf() == right)
}

func nextLadder(g *Game) { g.ladderPage.Ask() }

func answerKey(g *Game, right bool) {
	q := g.signaturePage.Question
	place := q.Place
	if !right {
		place = (place + 1) % 12
	}
	g.signaturePage.Answer(place, q.Minor)
}

func nextKey(g *Game) { g.signaturePage.Ask() }
