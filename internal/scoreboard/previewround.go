package scoreboard

import (
	"gehoer/internal/drill"
	"gehoer/internal/praise"
	"gehoer/internal/run"
)

// Round is one of the made-up runs of the game the board is drawn with.
type Round int

// The runs, each telling something else.
const (
	// PoorRound is short, far from the record and the best level.
	PoorRound Round = iota
	// GoodRound comes a level further than ever, near the record.
	GoodRound
	// LongRound beats the record and brings a new rank.
	LongRound
)

// PreviewRound puts a made-up run of the game on the board, when all has
// counted. The player's points and best level are made up with it.
func (b *Board) PreviewRound(k Round) {
	r := &b.Result
	switch k {
	case PoorRound:
		r.Run = praise.Run{Score: 260, Best: 2350}
		r.Game = Game{Level: 1, Right: 3, Pips: 3, Before: 5}
		r.BestCombo = 2
		r.XPStart = 3100
	case GoodRound:
		r.Run = praise.Run{Score: 2140, Best: 2350}
		r.Game = Game{Level: 6, Right: 27, Pips: 4, Before: 5,
			Fresh: []int{drill.Min2}}
		r.BestCombo = 11
		r.XPStart = 4600
	case LongRound:
		r.Run = praise.Run{Score: 6480, Best: 5210, Record: true}
		r.Game = Game{Level: 10, Right: 58, Pips: 1, Before: 8,
			Fresh: []int{drill.Min6, drill.Maj7}}
		r.BestCombo = 23
		r.XPStart = 9100
	}
	b.Progress.XP = r.XPStart + r.Run.Score
	b.Progress.BestLevel = max(r.Game.Level, r.Game.Before)
	r.Game.Collected = run.BlitzChoices(b.Progress.BestLevel - 1)
	b.rank, _, _ = praise.RankOf(b.Progress.XP)
	b.invited = true
	b.Skip(4)
}
