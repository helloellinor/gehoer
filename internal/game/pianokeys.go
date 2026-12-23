package game

import "gehoer/internal/look"

// The piano's keys: which of them bear names, and when a tone may light
// one. Which are lit, which one a point is on, and the names' letters:
// pianohands.go and internal/piano.

// keyName is the name of the hidden tone to press into its key; "" when
// there is none. It comes on the key the very frame the key turns green:
// the same test as keyColor.
func (g *Game) keyName() string {
	if !g.q.bonusShown() || len(g.q.bonus.Names) == 0 {
		return ""
	}
	return g.piano.names.Written(g.q.bonus.Names[0], g.Tongue)
}

// bonusShown reports whether the bonus round is over and its keys show
// the answer, green and red.
func (qn *question) bonusShown() bool {
	return qn.answered && qn.bonus.Ended() && len(qn.Tones) > 0
}

// keyNamesShown tells whether every key shows its name, to be typed:
// unless they are turned off in the settings, while the hidden tone can
// still be named for a star. Once the round is over they all go at once,
// and only the answer's key keeps its name (keyName). A degree is not
// typed, and its keys bear no names. Nor do the phone's, where the key
// itself is tapped: there a key bears its name only in colour, as the
// ghost plays it.
func (g *Game) keyNamesShown() bool {
	if look.Touch || g.Progress.KeyNamesOff || len(g.q.Tones) == 0 {
		return false
	}
	return g.q.traits.KeyNames && g.q.answered && g.q.bonus.Open()
}

// ghostPlays reports whether the keys go down as the tones sound, as if
// someone played them: in the comparison, in «Lytt», and once the answer
// is known; never while it is asked, nor while the bonus waits.
func (g *Game) ghostPlays() bool {
	return g.comparison.playing() || g.q.mode == modeListen ||
		g.q.revealed()
}
