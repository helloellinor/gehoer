package game

import (
	"gehoer/internal/drill"
)

// What 963923e and 2cc50c7 call things.

func rightChoice(g *Game) int { return g.q.choice }

func onWeekly(g *Game) bool { return g.weeklyTest.on }

func livesLeft(g *Game) int { return g.blitz.lives }

func readLog(g *Game) { g.mastery, g.DayBegan = loadMastery(g.Cards) }

func struggles(g *Game, k drill.Kind, shape int, bass bool) bool {
	m := g.mastery[medalKey(k, shape, bass)]
	return m != nil && m.struggled()
}

// bonusOpen reports whether a hidden tone waits to be named, and gives
// its name.
func bonusOpen(g *Game) (name string, open bool) {
	if g.bonus.state != bonusPending {
		return "", false
	}
	return g.bonus.names[0], true
}

func typeBonus(g *Game, name string) { g.bonus.typed = name }

func answerLadder(g *Game, right bool) {
	g.answerStep(g.stepIsHalf() == right)
}

func nextLadder(g *Game) { g.newStepQ() }

func answerKey(g *Game, right bool) {
	place := g.keySig.place
	if !right {
		place = (place + 1) % 12
	}
	g.answerKeySig(place, g.keySig.minor)
}

func nextKey(g *Game) { g.newKeySigQ() }
