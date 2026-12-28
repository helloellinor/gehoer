package main

import (
	"gehoer/internal/game"
	"gehoer/internal/scoreboard"
)

// roundShots are the board that ends Spel, after a short poor run, a good
// one with a new level, and a long one with a record and a new rank. They
// are taken alone, with PREVIEW_ROUNDS set.
var roundShots = []shot{
	{"runde-kort", round(scoreboard.PoorRound)},
	{"runde-god", round(scoreboard.GoodRound)},
	{"runde-lang", round(scoreboard.LongRound)},
}

func round(k scoreboard.Round) func(*game.Game) {
	return func(g *game.Game) { game.PreviewRound(g, k) }
}

// designs are the proposals for that board, by the letter each is shown
// under.
var designs = map[string]scoreboard.Design{
	"A": scoreboard.DesignRow,
	"B": scoreboard.DesignLadder,
	"C": scoreboard.DesignDial,
}
