package game

import "gehoer/internal/control"

// screen is where the game stands: the home screen, a lesson, a board.
type screen int

const (
	screenHome screen = iota
	screenProgram
	screenExercise
	screenResult
	screenReviewDone
	screenStats
	screenCollection
	screenGameOver
	screenSettings
	screenRhythm // the rhythm exercise (rhythm.go)
	screenStep   // the tone ladder (wholehalfsteps.go)
	screenKeySig // faste forteikn (keysignatures.go)
	// the answers of a Vekeprøve (weeklytestanswers.go)
	screenWeeklyTestAnswers
)

// page is what a screen is made of. A new screen is one line in pages.
type page struct {
	update func(*Game) // takes what is pressed, once a frame
	draw   func(*Game)
	big    bool // on the phone: the header is big
	noSub  bool // on the phone: no line under the title
}

// pages are all the screens, by their number.
var pages = [...]page{
	screenHome: {
		update: (*Game).updateHome, draw: (*Game).drawHome},
	screenProgram: {
		update: (*Game).updateProgram, draw: (*Game).drawProgram,
		big: true, noSub: true},
	screenExercise: {
		update: (*Game).updateExercise, draw: (*Game).drawExercise,
		noSub: true},
	screenResult: {
		update: (*Game).updateLessonBoard, draw: (*Game).drawResult},
	screenReviewDone: {
		update: (*Game).updateReviewDone,
		draw:   (*Game).drawReviewDone},
	screenStats: {
		update: (*Game).leaveOnBack, draw: (*Game).drawStats,
		big: true, noSub: true},
	screenCollection: {
		update: (*Game).leaveOnBack,
		draw:   (*Game).drawCollectionPage,
		big:    true, noSub: true},
	screenGameOver: {
		update: (*Game).updateGameOver, draw: (*Game).drawGameOver},
	screenSettings: {
		update: (*Game).updateSettings, draw: (*Game).drawSettings,
		big: true, noSub: true},
	screenRhythm: {
		update: (*Game).updateRhythm, draw: (*Game).drawRhythm,
		big: true, noSub: true},
	screenStep: {
		update: (*Game).updateStep, draw: (*Game).drawStep,
		big: true, noSub: true},
	screenKeySig: {
		update: (*Game).updateKeySig, draw: (*Game).drawKeySig,
		big: true, noSub: true},
	screenWeeklyTestAnswers: {
		update: (*Game).updateWeeklyTestAnswers,
		draw:   (*Game).drawWeeklyTestAnswers,
		big:    true, noSub: true},
}

// updateHome is the home screen, and a group's home under it.
func (g *Game) updateHome() {
	if g.atPerformance {
		// the Yting home: back to the home screen
		if g.backPressed() {
			g.atPerformance = false
			return
		}
	} else if g.homeGroup >= 0 {
		// a group's home: back to the home screen
		if g.backPressed() {
			// a page back to its group, a group to home
			g.homeGroup = g.groups[g.homeGroup].Under - 1
			return
		}
	} else if control.Clicked(g.gearButton()) {
		g.screen = screenSettings
		return
	}
	if g.updateNewer() {
		return
	}
	for i, b := range g.homeCards() {
		if control.Clicked(b) {
			g.openHomeCard(i)
			return
		}
	}
}

// openHomeCard goes where the home card with the given number leads.
func (g *Game) openHomeCard(i int) {
	switch kind, p := g.homeKind(i); kind {
	case homeGame:
		g.startBlitz()
	case homeReview:
		if g.reviewReady() { // nothing due: the card is off
			g.startReview()
		}
	case homeStats:
		g.stats = g.cards.Statistics()
		g.screen = screenStats
	case homeCollection:
		g.screen = screenCollection
	case homePerformance:
		g.atPerformance = true
	case homeLessons:
		// a program of the group: its lessons
		g.group, g.program = g.homeGroup, p
		g.screen = screenProgram
	case homeFree:
		g.group = g.homeGroup
		g.startLesson(-1, 0)
	default:
		g.openGroup(p)
	}
}

// updateProgram is the list of a program's lessons.
func (g *Game) updateProgram() {
	if g.backPressed() {
		g.screen = screenHome
		return
	}
	rows := g.pageRows()
	for i, b := range g.lessonRows() {
		r := rows[i]
		switch {
		case r.p >= 0 && g.list.Chosen(listenButton(b)):
			g.startListen(r.p, r.n)
			return
		case g.list.Chosen(b) && g.lessonOpen(r.p, r.n):
			g.startLesson(r.p, r.n) // p = -1: free practice
			return
		}
	}
}

// updateReviewDone is the end of gjentaking: its board, when it has one.
func (g *Game) updateReviewDone() {
	if g.reviewBoard() {
		g.updateReviewBoard()
		return
	}
	g.leaveOnBack()
}

// leaveOnBack is a screen with nothing to press but the way home.
func (g *core) leaveOnBack() {
	if enter() || g.backPressed() {
		g.screen = screenHome
	}
}
