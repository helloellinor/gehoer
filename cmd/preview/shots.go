package main

import (
	"gehoer/internal/game"
	"gehoer/internal/kit"
	"gehoer/internal/localization"
)

// shot is one picture: the file it is saved as, after the layout's own
// prefix, and what brings the game to the state it shows. The states
// are set up without playing, by the game's Preview methods.
type shot struct {
	name string
	set  func(g *game.Game)
}

// shots are the pictures, in the order they are taken. All are taken of
// one game, so the order counts: a shot begins where the one before it
// left the game, and with the random numbers it left. Put a new one
// last, or every picture after it may change.
//
// (*game.Game).PreviewStats is a method written as a function that takes
// the game as its argument; a shot whose method needs more is given a
// small function of its own.
var shots = []shot{
	// home, and the pages behind it
	{"heim", (*game.Game).PreviewRecord},
	{"innstillingar", (*game.Game).PreviewSettings},
	{"statistikk", (*game.Game).PreviewStats},
	{"samling", (*game.Game).PreviewCollection},
	{"heim-samling", (*game.Game).PreviewHome},
	{"leksjonar", (*game.Game).PreviewProgram},

	// a lesson, the review and the weekly test
	{"leksjon", (*game.Game).PreviewLesson},
	{"gjentaking", (*game.Game).PreviewReview},
	{"gjentaking-slutt", (*game.Game).PreviewReviewDone},
	{"vekeprove-slutt", (*game.Game).PreviewWeeklyTestBoard},
	{"vekeprove-svar", (*game.Game).PreviewWeeklyTestAnswers},
	{"bonus", (*game.Game).PreviewBonus},
	{"feil", (*game.Game).PreviewWrongKey},

	// Spel, the endless game
	{"spel", (*game.Game).PreviewGame},
	{"spel-feil", (*game.Game).PreviewGameWrong},
	{"spel-siste-feil", (*game.Game).PreviewGameLastWrong},
	{"fallande-feil", (*game.Game).PreviewFallingWrong},
	{"spel-rett", func(g *game.Game) {
		g.PreviewGame()
		g.PreviewGameRight()
	}},
	{"spel-slutt", (*game.Game).PreviewGameOver},
	{"spel-slutt-nær", (*game.Game).PreviewGameOverShort},

	// how a lesson ends, free practice, inversions, listening
	{"resultat", (*game.Game).PreviewResult},
	{"fri-vel", (*game.Game).PreviewFreeEdit},
	{"omvending", (*game.Game).PreviewInversion},
	{"lytt", (*game.Game).PreviewListen},

	// degrees of a key, half and whole steps, key signatures
	{"tonetrinn", degree(false)},
	{"tonetrinn-feil", degree(true)},
	{"tonetrinn-veg", (*game.Game).PreviewDegreeWay},
	{"tonestige", step(0)},
	{"tonestige-f", step(1)},
	{"forteikn-namn", keySig(false, false)},
	{"forteikn-teikn", keySig(true, false)},
	{"forteikn-svar", keySig(false, true)},

	// the pages of programs behind the home cards
	{"side-intervall", group(0)},
	{"side-toneartar", group(3)},
	{"side-akkordar", group(1)},

	// the circle of fifths, and the metals of the combo
	{"kvintsirkel", circle(false)},
	{"kvintsirkel-feil", circle(true)},
	{"kombo-bronze", combo(2)},
	{"kombo-silver", combo(3)},
	{"kombo-gold", combo(4)},
	{"kvintsirkel-skilnad-ditt", circleCompare(0)},
	{"kvintsirkel-skilnad-rett", circleCompare(1)},
	{"kvintsirkel-les", (*game.Game).PreviewCircleSigns},
	{"kvintsirkel-leksjonar", (*game.Game).PreviewCircleList},

	// rhythm: its pages, then each stage's notes, answered
	{"side-rytme", group(5)},
	{"side-rytme-ei-hand", group(6)},
	{"side-rytme-to-hender", group(7)},
	{"rytme-notar-ta", rhythm(0, 2, true)},
	{"rytme-notar-tredelt", rhythm(1, 2, true)},
	{"rytme-notar-sekstendelar", rhythm(2, 2, true)},
	{"rytme-notar-lange", rhythm(3, 2, true)},
	{"rytme-notar-pausar", rhythm(4, 2, true)},
	{"rytme-notar-bogar", rhythm(5, 2, true)},
	// the four steps of the first stage
	{"rytme-steg-hoyr", rhythm(0, 0, false)},
	{"rytme-steg-stavingar", rhythm(0, 1, false)},
	{"rytme-steg-les-stavingar", rhythm(0, 2, false)},
	{"rytme-steg-les", rhythm(0, 3, false)},
	// two hands: each stage with who strikes, answered
	{"rytme-hender-saman", rhythm(6, 1, true)},
	{"rytme-hender-annankvar", rhythm(7, 1, true)},
	{"rytme-hender-puls", rhythm(8, 1, true)},
	{"rytme-hender-to-rytmar", rhythm(9, 1, true)},
	{"rytme-hender-to-mot-tre", rhythm(10, 1, true)},
	{"rytme-steg-hoyr-svara", rhythm(0, 0, true)},

	// the combo's last step, whose score is written in ink
	{"kombo-diamant", combo(5)},

	// a session whose cards left are counted in the status row
	{"vekeprove", (*game.Game).PreviewWeeklyTest},
}

// lowShots are taken last, on each of the lowScreens: home, where the
// words under the cards' titles must be whole or not there. First for a
// player with a rank, a record and cards; then for a new one, whose
// review card has the longest line, and in English.
var lowShots = []shot{
	{"heim", func(g *game.Game) {
		g.PreviewHome()
		g.PreviewRecord()
		g.Tongue = localization.Nynorsk
		kit.ForgetLines() // broken in the language before
	}},
	{"heim-ny", func(g *game.Game) {
		g.PreviewHome()
		clear(g.Cards.Cards)
		clear(g.Progress.Scores)
		g.Progress.XP = 0
		g.Tongue = localization.English
		kit.ForgetLines()
	}},
}

// tabletShots are taken last, on the tablet: the pages whose texts have the
// least room there.
var tabletShots = []shot{
	{"statistikk", (*game.Game).PreviewStats},
	{"leksjonar", (*game.Game).PreviewProgram},
	{"fri-vel", (*game.Game).PreviewFreeEdit},
}

// praiseShots are taken last, on each of the praiseScreens: the praise over
// the staff, with the fewest buttons and with the most, and on the exercises
// with a page of their own. The staff and the piano stand in the same place
// in the first four.
var praiseShots = []shot{
	{"ros-få-kort", praise(false, false)},
	{"ros-få-lang", praise(false, true)},
	{"ros-mange-kort", praise(true, false)},
	{"ros-mange-lang", praise(true, true)},
	{"ros-akkordar", praiseOn((*game.Game).PreviewAllChords)},
	{"ros-kvintsirkel", praiseOn(circle(false))},
	{"ros-tonestige", praiseOn(step(0))},
	{"ros-forteikn", praiseOn(keySig(false, true))},
	{"ros-rytme", praiseOn(rhythm(0, 2, true))},
	{"ros-rytme-to-hender", praiseOn(rhythm(9, 1, true))},
}

const shortPraise = "Strålande!"

func praise(most, long bool) func(*game.Game) {
	text := shortPraise
	if long {
		text = "Dagens mål er nådd, men du stoppar vel ikkje no?"
	}
	return func(g *game.Game) {
		g.Tongue = localization.Nynorsk
		kit.ForgetLines()
		g.PreviewPraise(most, text)
	}
}

// praiseOn is the praise on the screen that open opens.
func praiseOn(open func(*game.Game)) func(*game.Game) {
	return func(g *game.Game) {
		open(g)
		g.PreviewPraiseHere(shortPraise)
	}
}

// The functions below give a shot whose Preview method takes more than
// the game: each returns a function that remembers what it was given.

func degree(answered bool) func(*game.Game) {
	return func(g *game.Game) { g.PreviewDegree(answered) }
}

func step(lesson int) func(*game.Game) {
	return func(g *game.Game) { g.PreviewStep(lesson) }
}

func keySig(toSign, answered bool) func(*game.Game) {
	return func(g *game.Game) { g.PreviewKeySig(3, toSign, answered) }
}

func group(card int) func(*game.Game) {
	return func(g *game.Game) { g.PreviewGroup(card) }
}

func circle(answered bool) func(*game.Game) {
	return func(g *game.Game) { g.PreviewCircle(answered) }
}

func circleCompare(part int) func(*game.Game) {
	return func(g *game.Game) { g.PreviewCircleCompare(part) }
}

func combo(times int) func(*game.Game) {
	return func(g *game.Game) { g.PreviewCombo(times) }
}

func rhythm(stage, step int, answered bool) func(*game.Game) {
	return func(g *game.Game) { g.PreviewRhythm(stage, step, answered) }
}
