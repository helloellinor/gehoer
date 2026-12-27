// Package chips draws the small pieces at the top of the question's screen
// that tell how it goes: the score with the combo in its note, the stars,
// the lives, the level's balls, the questions left, the tally of free
// practice, «Lytt» and the pencil.
//
// A phone has them as chips in its header (header_touch.go), the Mac in one
// row beside the title (row_mac.go). Both are drawn from the same parts.
//
// It counts nothing and remembers nothing of the game: it is given a View,
// draws it, and tells where a piece stands when the game asks.
package chips

import (
	"gehoer/internal/kit"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// View is what the chips show: how the run stands now. The game fills one
// each time it needs it; it is small and passed by value, so nothing is
// kept and nothing can grow old.
//
// The times are on the clock of look.Seconds, as is the now the drawing
// takes: a chip beats, swells or flashes for a moment after them.
type View struct {
	*kit.Kit // the fonts

	// Hole is the phone's camera hole, which the score keeps clear of.
	Hole rl.Rectangle

	// Blitz: in Spel, which has a level and lives. Free: in free
	// practice, which has a tally and a pencil.
	Blitz, Free bool

	Score int // the points
	Shown int // the points as shown, on their way up to Score
	// Combo is what the points are multiplied by, 1 to 5; Grew and Broke
	// are when it last did
	Combo       int
	Grew, Broke float64

	Stars  int     // the stars won, ever
	Landed float64 // when the last one flew in

	Pips   int     // Spel: the balls filled on this level
	Shone  float64 // when the last two were praised (shine.go), or 0
	Lives  int     // Spel: the lives left
	Lost   float64 // when the last one was lost
	Gained float64 // when points were last won: the last life beats

	Questions int // how many a session has; 0 when it has no end
	Answered  int // how many of them are answered

	Right, Wrong int // free practice: the answers so far

	Editing bool // free practice: the pencil is lit
}
