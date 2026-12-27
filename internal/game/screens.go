package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/menus"
)

// page is what a screen is made of. A new screen is one line in pages,
// and one in commons.HeaderOf if its header is not a menu page's.
type page struct {
	update func(*Game) // takes what is pressed, once a frame
	draw   func(*Game)
}

// pages are all the screens, by their number.
var pages = [...]page{
	commons.ScreenHome: {
		update: (*Game).updateHome, draw: (*Game).drawHome},
	commons.ScreenProgram: {
		update: (*Game).updateProgram, draw: (*Game).drawProgram},
	commons.ScreenExercise: {
		update: (*Game).updateExercise, draw: (*Game).drawExercise},
	commons.ScreenResult: {
		update: (*Game).updateBoard, draw: (*Game).drawBoard},
	commons.ScreenReviewDone: {
		update: (*Game).updateReviewDone,
		draw:   (*Game).drawReviewDone},
	commons.ScreenStats: {
		update: (*Game).leaveOnBack, draw: (*Game).drawStats},
	commons.ScreenCollection: {
		update: (*Game).leaveOnBack,
		draw:   (*Game).drawCollectionPage},
	commons.ScreenGameOver: {
		update: (*Game).updateBoard, draw: (*Game).drawBoard},
	commons.ScreenSettings: {
		update: (*Game).updateSettings, draw: (*Game).drawSettings},
	commons.ScreenRhythm: {
		update: (*Game).updateRhythm, draw: (*Game).drawRhythm},
	commons.ScreenStep: {
		update: (*Game).updateStep, draw: (*Game).drawStep},
	commons.ScreenKeySig: {
		update: (*Game).updateKeySig, draw: (*Game).drawKeySig},
	commons.ScreenWeeklyTestAnswers: {
		update: (*Game).updateWeeklyTestAnswers,
		draw:   (*Game).drawWeeklyTestAnswers},
	commons.ScreenScaleSteps: {
		update: (*Game).updateScaleSteps,
		draw:   (*Game).drawScaleSteps},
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

// openGroup opens home group p: its own home, with a card for each
// program and one for free practice, the same on every page.
func (g *Game) openGroup(p int) {
	g.Group = p
	g.program = g.Groups[p].Programs[0]
	g.HomeGroup = p
}

// updateProgram is the list of a program's lessons.
func (g *Game) updateProgram() {
	if g.backPressed() {
		g.Screen = commons.ScreenHome
		return
	}
	listens := g.Programs[g.program].Listens()
	for n, b := range g.lessonListPage.Buttons(g.program) {
		switch {
		case listens && g.List.Chosen(menus.ListenButton(b)):
			g.startListen(g.program, n)
			return
		case g.List.Chosen(b) && g.LessonOpen(g.program, n):
			g.startLesson(g.program, n)
			return
		}
	}
}

// updateReviewDone is the end of gjentaking: its board, when it has one.
func (g *Game) updateReviewDone() {
	if g.board.Played() {
		g.updateBoard()
		return
	}
	g.leaveOnBack()
}

// drawReviewDone draws it: the board, or when nothing was asked, when the
// next card is due.
func (g *Game) drawReviewDone() {
	if g.board.Played() {
		g.drawBoard()
		return
	}
	if look.Touch {
		back := g.BackButton()
		back.OnPanel = false // here it lies on the page itself
		control.Draw(g, back, look.ButtonFill, look.Ink, true)
	}
	mid := look.ScreenWidth / 2
	if g.Cards.Count() == 0 {
		g.TextCentered("Ingen kort enno", mid, 280, 40, look.Ink)
		g.TextCentered("Kvart intervall, kvar akkord og kvar skala "+
			"du møter i ein leksjon, blir eit kort her.",
			mid, 350, 22, look.Muted)
		return
	}
	g.TextCentered("Ferdig for no", mid, 260, 40, look.Ink)
	if soonest, ok := g.Cards.Soonest(); ok {
		g.TextCentered("Neste kort er klart "+drill.InWords(soonest)+
			".", mid, 380, 22, look.Muted)
	}
}

// leaveOnBack is a screen with nothing to press but the way home.
func (g *core) leaveOnBack() {
	if enter() || g.backPressed() {
		g.Screen = commons.ScreenHome
	}
}
