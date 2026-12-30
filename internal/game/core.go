package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/effects"
	"gehoer/internal/layout"
	"gehoer/internal/run"
)

// core is what every screen shares: the kit, what is saved, and where
// the game stands. A method on core cannot reach the exercise: its
// question, its score. Home, the settings, the collection and the voice
// live here. Game has one, so g.Progress and the rest are reached as
// before.
//
// The shared state itself is commons.State, in a package of its own;
// core adds what is still the game's own: the lesson open, the stage and
// the medals' record.
type core struct {
	commons.State

	// program and lessonNo are the lesson open: the program's place in
	// Programs, -1 for none (free practice, gjentaking, Spel)
	program, lessonNo int

	// stage is where the flashes, the sparks and the flying stars are,
	// with their sounds, over whichever screen is open
	stage effects.Stage
	// staged is the screen the words on the stage belong to
	// (leaveWords)
	staged commons.Screen

	// flashing is the flash by the staff (flashplace.go)
	flashing flashing
	// wordsRoomed is the room the words by a question were last put in
	// (keepWordsInRoom).
	wordsRoomed layout.PraiseRoom

	// frameAt is when the last frame was, to know a long absence
	// (comeback.go)
	frameAt float64

	// mastery: every answer to each shape, for the medals (medals.go),
	// by drill.MedalKey
	mastery map[string]*drill.Mastery
}

// wire gives the pages the state they share. Every Game needs it once.
// The exercises with a page of their own (internal/rhythm, ladder and
// signature), the menu pages (internal/menus) and the score board
// (internal/scoreboard) get the shared state, and some of them what they
// ask of the game round them (menuFrame, menupages.go; pageFrame,
// ownpages.go).
func (g *Game) wire() *Game {
	g.Cutout = cutout
	g.statsPage.State = &g.State
	g.collectionPage.State = &g.State
	g.collectionPage.Medals = medalRecord{&g.core}
	g.settingsPage.State = &g.State
	g.settingsPage.Version = Version
	g.settingsPage.BuiltFrom = builtFrom()
	g.lessonListPage.State = &g.State
	g.homePage.State = &g.State
	g.homePage.Frame = menuFrame{&g.core}
	g.homePage.Medals = medalRecord{&g.core}
	g.homePage.DailyGoal = dailyGoal
	g.homePage.Lives = run.MaxLives
	g.rhythmPage.State = &g.State
	g.rhythmPage.Frame = pageFrame{menuFrame{&g.core}, g}
	g.ladderPage.State = &g.State
	g.ladderPage.Frame = pageFrame{menuFrame{&g.core}, g}
	g.signaturePage.State = &g.State
	g.signaturePage.Frame = pageFrame{menuFrame{&g.core}, g}
	g.nextstepPage.State = &g.State
	g.nextstepPage.Frame = pageFrame{menuFrame{&g.core}, g}
	g.board.State = &g.State
	g.board.Frame = menuFrame{&g.core}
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
