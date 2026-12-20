package praise

import "fmt"

// Every point ever won counts towards a rank, in every part of the
// program. The ranks come quickly at first and slower later, so there is
// always one in sight.

// RankNames are the ranks, lowest first; past the last, it is counted.
var RankNames = []string{
	"Nybyrjar", "Lærling", "Spelemann", "Musikant", "Kantor",
	"Organist", "Kapellmeister", "Maestro", "Virtuos", "Meister",
}

// rankCost is the points from rank r to the next.
func rankCost(r int) int { return 1000 + 500*r }

// RankOf gives the rank of a total, the points into it, and what the
// next costs.
func RankOf(xp int) (rank, into, cost int) {
	for {
		cost = rankCost(rank)
		if xp < cost {
			return rank, xp, cost
		}
		xp -= cost
		rank++
	}
}

// RankName is the name of a rank: past the last, «Meister 2» and on.
func RankName(rank int) string {
	if rank < len(RankNames) {
		return RankNames[rank]
	}
	last := len(RankNames) - 1
	return fmt.Sprintf("%s %d", RankNames[last], rank-last+1)
}

// RankShare is how far the total xp has come towards the next rank.
func RankShare(xp int) float32 {
	_, into, cost := RankOf(xp)
	return float32(into) / float32(cost)
}
