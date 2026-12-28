package game

import "gehoer/internal/scoreboard"

// PreviewRound ends a run of Spel and puts a made-up one on its board.
func PreviewRound(g *Game, k scoreboard.Round) {
	PreviewGame(g)
	PreviewGameOver(g)
	g.stage.Clear()
	g.board.PreviewRound(k)
}
