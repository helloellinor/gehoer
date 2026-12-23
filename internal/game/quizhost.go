package game

import "gehoer/internal/gamut"

// quizHost is the game as the kinds of question see it: what they may ask
// of it (quiz.Host). It is the Game itself under another name, so its
// methods stand apart from the Game's own, and making one of the other
// costs nothing.
type quizHost Game

// host is the game, for the kinds to ask of.
func (g *Game) host() *quizHost { return (*quizHost)(g) }

// Name is a tone's name in the language shown.
func (h *quizHost) Name(t gamut.Tone) string {
	return (*Game)(h).noteNames(t)[0]
}
