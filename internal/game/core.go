package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/localization"
)

// core is what every screen shares: the kit, what is saved, and where
// the game stands. A method on core cannot reach the exercise: its
// question, its score, its schedule. Home, the settings, the
// collection and the voice live here. Game has one, so g.Progress
// and the rest are reached as before.
//
// The shared state itself is commons.State, in a package of its own;
// core adds what is still the game's own: the medals' record and the
// home screen's cached layout.
type core struct {
	commons.State

	// mastery: every answer to each shape, for the medals (medals.go)
	mastery map[string]*mastery

	homeSnap homeSnapshot // cached home-card layout and text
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

// wire gives the pages the state they share. Every Game needs it once.
// The rhythm page (internal/rhythm) and the menu pages
// (internal/menus) get the shared state, and the game's frame round
// them (menupages.go).
func (g *Game) wire() *Game {
	g.statsPage.State = &g.State
	g.statsPage.Frame = menuFrame{&g.core}
	g.collectionPage.State = &g.State
	g.collectionPage.Frame = menuFrame{&g.core}
	g.collectionPage.Medals = medalRecord{&g.core}
	g.settingsPage.State = &g.State
	g.settingsPage.Frame = menuFrame{&g.core}
	g.settingsPage.Version = Version
	g.lessonListPage.State = &g.State
	g.lessonListPage.Frame = menuFrame{&g.core}
	g.rhythmPage.State = &g.State
	g.rhythmPage.Frame = menuFrame{&g.core}
	return g
}

// rhythmAt reports whether program p (p < 0: the open group's free
// practice) is rhythm.
func (g *core) rhythmAt(p int) bool {
	if p < 0 {
		return g.Groups[g.Group].Kind == drill.KindRhythm
	}
	return g.Programs[p].Kind == drill.KindRhythm
}

// silent reports whether the open program is read in silence: the notes
// are shown and nothing sounds until the answer (intervallbestemmelse).
func (g *Game) silent() bool {
	return g.program >= 0 && g.Programs[g.program].Silent
}

// shown reports whether the notes may be written before the answer: the
// read (augmented/diminished) lessons, and the silent programs.
func (g *Game) shown() bool { return g.lesson.Written() || g.silent() }
