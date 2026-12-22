package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/menus"
)

// page is what a screen is made of. A new screen is one line in pages.
type page struct {
	update     func(*Game) // takes what is pressed, once a frame
	draw       func(*Game)
	big        bool // on the phone: the header is big
	noSubtitle bool // on the phone: no room for a line under the title
}

// pages are all the screens, by their number.
var pages = [...]page{
	commons.ScreenHome: {
		update: (*Game).updateHome, draw: (*Game).drawHome},
	commons.ScreenProgram: {
		update: (*Game).updateProgram, draw: (*Game).drawProgram,
		big: true, noSubtitle: true},
	commons.ScreenExercise: {
		update: (*Game).updateExercise, draw: (*Game).drawExercise,
		noSubtitle: true},
	commons.ScreenResult: {
		update: (*Game).updateLessonBoard, draw: (*Game).drawResult},
	commons.ScreenReviewDone: {
		update: (*Game).updateReviewDone,
		draw:   (*Game).drawReviewDone},
	commons.ScreenStats: {
		update: (*Game).leaveOnBack, draw: (*Game).drawStats,
		big: true, noSubtitle: true},
	commons.ScreenCollection: {
		update: (*Game).leaveOnBack,
		draw:   (*Game).drawCollectionPage,
		big:    true, noSubtitle: true},
	commons.ScreenGameOver: {
		update: (*Game).updateGameOver, draw: (*Game).drawGameOver},
	commons.ScreenSettings: {
		update: (*Game).updateSettings, draw: (*Game).drawSettings,
		big: true, noSubtitle: true},
	commons.ScreenRhythm: {
		update: (*Game).updateRhythm, draw: (*Game).drawRhythm,
		big: true, noSubtitle: true},
	commons.ScreenStep: {
		update: (*Game).updateStep, draw: (*Game).drawStep,
		big: true, noSubtitle: true},
	commons.ScreenKeySig: {
		update: (*Game).updateKeySig, draw: (*Game).drawKeySig,
		big: true, noSubtitle: true},
	commons.ScreenWeeklyTestAnswers: {
		update: (*Game).updateWeeklyTestAnswers,
		draw:   (*Game).drawWeeklyTestAnswers,
		big:    true, noSubtitle: true},
}

// updateHome is the home screen, and a group's home under it.
//
// Every frame it lets a new day begin, before anything else: home shows
// the streak and the day's goal, and may stand open over midnight, or be
// the first thing seen in the morning. On all other frames of the day
// RollDay finds the day begun and does nothing.
func (g *Game) updateHome() {
	g.Progress.RollDay()
	if g.AtPerformance {
		// the Yting home: back to the home screen
		if g.backPressed() {
			g.AtPerformance = false
			return
		}
	} else if g.HomeGroup >= 0 {
		// a group's home: back to the home screen
		if g.backPressed() {
			// a page back to its group, a group to home
			g.HomeGroup = g.Groups[g.HomeGroup].Under - 1
			return
		}
	} else if control.Clicked(g.homePage.GearButton()) {
		g.Screen = commons.ScreenSettings
		return
	}
	if g.updateNewer() {
		return
	}
	for i, b := range g.homePage.Buttons() {
		if control.Clicked(b) {
			g.openHomeCard(i)
			return
		}
	}
}

// openHomeCard goes where the home card with the given number leads.
func (g *Game) openHomeCard(i int) {
	switch kind, p := g.homePage.Kind(i); kind {
	case menus.HomeGame:
		g.startBlitz()
	case menus.HomeReview:
		if g.reviewReady() { // nothing due: the card is off
			g.startReview()
		}
	case menus.HomeStats:
		g.openStats()
	case menus.HomeCollection:
		g.Screen = commons.ScreenCollection
	case menus.HomePerformance:
		g.AtPerformance = true
	case menus.HomeLessons:
		// a program of the group: its lessons
		g.Group, g.program = g.HomeGroup, p
		g.Screen = commons.ScreenProgram
	case menus.HomeFree:
		g.Group = g.HomeGroup
		g.startLesson(-1, 0)
	default:
		g.openGroup(p)
	}
}

// updateProgram is the list of a program's lessons.
func (g *Game) updateProgram() {
	if g.backPressed() {
		g.Screen = commons.ScreenHome
		return
	}
	rows := g.lessonListPage.Rows(g.program)
	for i, b := range g.lessonListPage.Buttons(g.program) {
		p, n := rows[i].Program, rows[i].Lesson
		switch {
		case p >= 0 && g.List.Chosen(menus.ListenButton(b)):
			g.startListen(p, n)
			return
		case g.List.Chosen(b) && g.LessonOpen(p, n):
			g.startLesson(p, n) // p = -1: free practice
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
		g.Screen = commons.ScreenHome
	}
}
