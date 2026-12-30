// Package commons is the state every screen of the game shares: the
// kit of fonts and sounds, what is saved, and which screen is open.
//
// The screens are packages of their own (menus, staff, rhythm and more),
// and reach this state here without knowing package game. Dependencies
// point one way only: game and the screens import commons, never the
// other way round.
package commons

import (
	"time"

	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/kit"
	"gehoer/internal/run"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// State is what every screen shares: the kit, what is saved, and where
// the game stands. The game embeds it, so g.Progress and the rest are
// reached on the game directly. It holds no exercise: no question, no
// score. Of what an exercise plays, only the tones still to come are
// here, so one method stops them on every screen (StopTones, later.go).
type State struct {
	// Kit is the fonts, the sounds and the drawing tools.
	kit.Kit

	// Programs are the learning programs, each a run of lessons.
	Programs []drill.Program
	// Groups are the home cards that hold programs.
	Groups []drill.Group
	// Progress is what the player has done, saved between runs.
	Progress *drill.Progress
	// Cards are the spaced-repetition cards (gjentaking).
	Cards *drill.CardStore

	// Screen is the screen open now.
	Screen Screen
	// List is the scrolling rows of a menu page.
	List control.List
	// Group is the group whose page is open.
	Group int
	// HomeGroup is the group whose own home shows its programs as
	// cards, or -1 for the home screen itself.
	HomeGroup int
	// AtPerformance tells whether the Yting home is open, with
	// Samling and Tal as cards.
	AtPerformance bool

	// Cutout is the phone's camera hole (CanvasNow); nil is none.
	Cutout func() [4]float32
	// Esc is where the Mac's small back button stands, under the title;
	// empty on a screen without one. The game sets it for each frame,
	// before it is drawn.
	Esc rl.Rectangle

	// Voice is the voice that reads out the big moments.
	Voice voice.Voice

	// Timeline is the tones waiting for their moment (later.go).
	Timeline run.Timeline

	// DayBegan is when today's first right answer was given: the
	// time of day the reminder rings at.
	DayBegan time.Time
}

// Screen is where the game stands: the home screen, a lesson, a board.
// Only one is open at a time; State.Screen holds which.
type Screen int

// The screens, one value each. A new screen is a new value here and a
// line in the game's table of pages.
const (
	// ScreenHome is the home screen, and a group's home under it.
	ScreenHome Screen = iota
	// ScreenProgram is the list of a program's lessons.
	ScreenProgram
	// ScreenExercise is a lesson, gjentaking, free practice or a game.
	ScreenExercise
	// ScreenResult is the board at the end of a lesson.
	ScreenResult
	// ScreenReviewDone is the end of gjentaking.
	ScreenReviewDone
	// ScreenStats is the statistics.
	ScreenStats
	// ScreenCollection is the medals won.
	ScreenCollection
	// ScreenGameOver is the end of the game with lives.
	ScreenGameOver
	// ScreenSettings is the settings.
	ScreenSettings
	// ScreenRhythm is the rhythm exercise.
	ScreenRhythm
	// ScreenStep is the tone ladder.
	ScreenStep
	// ScreenKeySig is faste forteikn, the key signatures.
	ScreenKeySig
	// ScreenWeeklyTestAnswers is the answers of a Vekeprøve.
	ScreenWeeklyTestAnswers
	// ScreenScaleSteps is neste steg, the steps of a scale.
	ScreenScaleSteps
)

// LessonOpen reports whether lesson n of program p may be played: the
// first always, every later one once the one before it is passed, so
// the hard lessons wait until the easier ones are learnt. After one
// with no score to pass, and in free practice (p < 0), it is open.
func (s *State) LessonOpen(p, n int) bool {
	if n == 0 || p < 0 || !s.Programs[p].Lessons[n-1].Scored() {
		return true
	}
	best, tried := s.Progress.BestScore(s.Programs[p].ID, n-1)
	return tried && best >= drill.PassPercent
}
