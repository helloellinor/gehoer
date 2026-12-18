package game

import (
	"gehoer/internal/control"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// core is what every screen shares: the kit, what is saved, and where
// the game stands. A method on core cannot reach the exercise: its
// question, its score, its schedule. Home, the settings, the
// collection and the voice live here. Game has one, so g.progress
// and the rest are reached as before.
type core struct {
	kit

	programs []Program
	groups   []Group // the home cards with programs
	progress *progress
	cards    *cardStore
	// mastery: every answer to each shape, for the medals (collection.go)
	mastery map[string]*mastery

	screen screen
	list   control.List // the scrolling rows of a menu page (scroll.go)
	group  int          // the group whose page is open
	// homeGroup: the group whose own home shows its programs as
	// cards, or -1 for the home screen itself
	homeGroup int
	// atPerformance: the Yting home is open, with Samling and Tal as cards
	atPerformance bool
	// escRect: the Mac's back button, under the title (escButton)
	escRect rl.Rectangle

	voice voice // the voice that reads out the big moments
}

// statsPage is the statistics screen: core, and its own numbers.
type statsPage struct {
	*core
	stats statistics // read from the answer log when it opens
}

// rhythmPage is the rhythm exercise (rhythm.go): core, and its own run.
type rhythmPage struct {
	*core
	rhythm rhythm
}

// wire gives the pages the core they share. Every Game needs it once.
func (g *Game) wire() *Game {
	g.statsPage.core = &g.core
	g.rhythmPage.core = &g.core
	return g
}
