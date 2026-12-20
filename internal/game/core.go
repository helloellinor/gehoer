package game

import (
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/kit"
	"gehoer/internal/localization"
	"gehoer/internal/voice"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// core is what every screen shares: the kit, what is saved, and where
// the game stands. A method on core cannot reach the exercise: its
// question, its score, its schedule. Home, the settings, the
// collection and the voice live here. Game has one, so g.progress
// and the rest are reached as before.
type core struct {
	kit.Kit

	programs []drill.Program
	groups   []drill.Group // the home cards with programs
	progress *drill.Progress
	cards    *drill.CardStore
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

	voice    voice.Voice  // the voice that reads out the big moments
	homeSnap homeSnapshot // cached home-card layout and text

	// dayBegan: when today's first right answer was given, the time of
	// day the reminder rings at (reminder.go)
	dayBegan time.Time
}

type homeSnapshot struct {
	valid         bool
	w, h, ts      float32
	portrait      bool
	homeGroup     int
	atPerformance bool
	tongue        *localization.Language
	progVer       int
	cardVer       int
	cardLen       int
	dueCount      int
	dueBucket     int64

	cards       []control.Button
	titleSize   float32
	textSize    float32
	sharedInset float32
	showAbout   []bool
	titleOwn    []float32
	abouts      []string
	statuses    []string
	passedRatio []float32
	reviewOff   bool
}

// statsPage is the statistics screen: core, and its own numbers.
type statsPage struct {
	*core
	stats drill.Statistics // read from the answer log when it opens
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

// rhythmAt reports whether program p (p < 0: the open group's free
// practice) is rhythm.
func (g *core) rhythmAt(p int) bool {
	if p < 0 {
		return g.groups[g.group].Kind == drill.KindRhythm
	}
	return g.programs[p].Kind == drill.KindRhythm
}

// silent reports whether the open program is read in silence: the notes
// are shown and nothing sounds until the answer (intervallbestemmelse).
func (g *Game) silent() bool {
	return g.program >= 0 && g.programs[g.program].Silent
}

// shown reports whether the notes may be written before the answer: the
// read (augmented/diminished) lessons, and the silent programs.
func (g *Game) shown() bool { return g.lesson.Written() || g.silent() }
