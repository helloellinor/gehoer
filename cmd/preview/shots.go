package main

import (
	"gehoer/internal/game"
	"gehoer/internal/kit"
	"gehoer/internal/localization"
)

// shot is one picture: the file it is saved as, after the layout's own
// prefix, and what brings the game to the state it shows. The states
// are set up without playing, by package game's Preview functions.
type shot struct {
	name string
	set  func(g *game.Game)
}

// only is the language every shot is shown in, when PREVIEW_LANG names one;
// nil when each shot has its own.
var only *localization.Language

// show has the game shown in l, or in the only language asked for.
func show(g *game.Game, l *localization.Language) {
	if only != nil {
		l = only
	}
	g.Tongue = l
	kit.ForgetLines() // broken in the language before
}

// shots are the pictures, in the order they are taken. All are taken of
// one game, so the order counts: a shot begins where the one before it
// left the game, though with random numbers of its own (seed). One more
// changes the number of answers in the statistics after it, but hardly
// anything else.
//
// A Preview function that takes the game alone stands here as it is; a
// shot whose function needs more is given a small function of its own.
var shots = []shot{
	// home, and the pages behind it
	{"heim", game.PreviewRecord},
	{"innstillingar", game.PreviewSettings},
	{"statistikk", game.PreviewStats},
	{"samling", game.PreviewCollection},
	{"heim-samling", game.PreviewHome},
	{"leksjonar", game.PreviewProgram},

	// a lesson, the review and the weekly test
	{"leksjon", game.PreviewLesson},
	{"gjentaking", game.PreviewReview},
	{"gjentaking-slutt", game.PreviewReviewDone},
	{"vekeprove-slutt", game.PreviewWeeklyTestBoard},
	{"vekeprove-svar", game.PreviewWeeklyTestAnswers},
	{"bonus", game.PreviewBonus},
	{"feil", game.PreviewWrongKey},

	// Spel, the endless game
	{"spel", game.PreviewGame},
	{"spel-feil", game.PreviewGameWrong},
	{"spel-siste-feil", game.PreviewGameLastWrong},
	{"fallande-feil", game.PreviewFallingWrong},
	{"spel-rett", func(g *game.Game) {
		game.PreviewGame(g)
		game.PreviewGameRight(g)
	}},
	{"spel-slutt", game.PreviewGameOver},
	{"spel-slutt-nær", game.PreviewGameOverShort},

	// how a lesson ends, free practice, inversions, listening
	{"resultat", game.PreviewResult},
	{"fri-vel", game.PreviewFreeEdit},
	{"omvending", game.PreviewInversion},
	{"lytt", game.PreviewListen},

	// degrees of a key, half and whole steps, key signatures
	{"tonetrinn", degree(false)},
	{"tonetrinn-feil", degree(true)},
	{"tonetrinn-veg", game.PreviewDegreeWay},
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
	{"kvintsirkel-les", game.PreviewCircleSigns},
	{"kvintsirkel-leksjonar", game.PreviewCircleList},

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
	// the bar that counts the player in, by its four beats
	{"rytme-teljing-1", counting(0)},
	{"rytme-teljing-2", counting(1)},
	{"rytme-teljing-3", counting(2)},
	{"rytme-teljing-4", counting(3)},
	// Finn feilen: which cell was played wrong, with one hand and two
	{"rytme-finn-feilen", rhythm(2, 4, true)},
	{"rytme-finn-feilen-hender", rhythm(6, 4, true)},

	// the combo's last step, whose score is written in ink
	{"kombo-diamant", combo(5)},

	// a session whose cards left are counted in the status row
	{"vekeprove", game.PreviewWeeklyTest},

	// neste steg: built from the tonic, missed, and asked from anywhere
	{"neste-steg", scaleSteps(1, 5, false, false)},
	{"neste-steg-ned", scaleSteps(0, 9, false, false)},
	{"neste-steg-feil", scaleSteps(1, 5, true, false)},
	{"neste-steg-fritt", scaleSteps(1, 0, false, true)},
	{"neste-steg-leksjonar", game.PreviewScaleStepsList},
	{"side-skalaer", group(2)},
}

// lowShots are taken last, on each of the lowScreens: home, where the
// words under the cards' titles must be whole or not there. First for a
// player with a rank, a record and cards; then for a new one, whose
// review card has the longest line, and in English.
var lowShots = []shot{
	{"heim", func(g *game.Game) {
		game.PreviewHome(g)
		game.PreviewRecord(g)
		show(g, localization.Nynorsk)
	}},
	{"heim-ny", func(g *game.Game) {
		game.PreviewHome(g)
		clear(g.Cards.Cards)
		clear(g.Progress.Scores)
		g.Progress.XP = 0
		show(g, localization.English)
	}},
}

// tabletShots are taken last, on the tablet: the pages whose texts have the
// least room there.
var tabletShots = []shot{
	{"statistikk", game.PreviewStats},
	{"leksjonar", game.PreviewProgram},
	{"fri-vel", game.PreviewFreeEdit},
}

// praiseShots are taken last upright, on each of the praiseScreens: the
// praise over the staff, with the fewest buttons and with the most. The
// staff and the piano stand in the same place in all of them.
var praiseShots = []shot{
	{"ros-få-kort", praise(false, false)},
	{"ros-få-lang", praise(false, true)},
	{"ros-mange-kort", praise(true, false)},
	{"ros-mange-lang", praise(true, true)},
}

func praise(most, long bool) func(*game.Game) {
	text := "Strålande!"
	if long {
		text = "Dagens mål er nådd, men du stoppar vel ikkje no?"
	}
	return func(g *game.Game) {
		show(g, localization.Nynorsk)
		game.PreviewPraise(g, most, text)
	}
}

// The functions below give a shot whose Preview method takes more than
// the game: each returns a function that remembers what it was given.

func degree(answered bool) func(*game.Game) {
	return func(g *game.Game) { game.PreviewDegree(g, answered) }
}

func step(lesson int) func(*game.Game) {
	return func(g *game.Game) { game.PreviewStep(g, lesson) }
}

func keySig(toSign, answered bool) func(*game.Game) {
	return func(g *game.Game) {
		game.PreviewKeySig(g, 3, toSign, answered)
	}
}

func scaleSteps(lesson, steps int, missed, sure bool) func(*game.Game) {
	return func(g *game.Game) {
		game.PreviewScaleSteps(g, lesson, steps, missed, sure)
	}
}

func group(card int) func(*game.Game) {
	return func(g *game.Game) { game.PreviewGroup(g, card) }
}

func circle(answered bool) func(*game.Game) {
	return func(g *game.Game) { game.PreviewCircle(g, answered) }
}

func circleCompare(part int) func(*game.Game) {
	return func(g *game.Game) { game.PreviewCircleCompare(g, part) }
}

func combo(times int) func(*game.Game) {
	return func(g *game.Game) { game.PreviewCombo(g, times) }
}

func counting(beat int) func(*game.Game) {
	return func(g *game.Game) { game.PreviewRhythmCount(g, 0, beat) }
}

func rhythm(stage, step int, answered bool) func(*game.Game) {
	return func(g *game.Game) {
		game.PreviewRhythm(g, stage, step, answered)
	}
}
