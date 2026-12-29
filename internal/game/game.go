// Package game is the ear training application: a menu of learning
// programs, and the exercise that plays tones and checks the answer.
package game

import (
	"fmt"
	"strings"
	"time"

	"gehoer/internal/bake"
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/ladder"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/menus"
	"gehoer/internal/nextstep"
	"gehoer/internal/notation"
	"gehoer/internal/rhythm"
	"gehoer/internal/scoreboard"
	"gehoer/internal/signature"
	"gehoer/internal/sound"
	"gehoer/internal/splash"
	"gehoer/internal/staff"
	"gehoer/internal/stopwatch"
	"gehoer/internal/threads"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// mode is the kind of exercise that runs; only one at a time.
type mode int

const (
	// free practice: every choice, switched off and on at will
	modeFree   mode = iota
	modeLesson      // a lesson of a program
	modeListen      // a lesson's shapes played and named, no questions
	modeReview      // spaced repetition: the cards that are due
	modeBlitz       // the endless game with lives
)

// Game is the whole application. It is put together from parts, each
// embedded, so g.streak and g.Progress are reached as before:
//
//   - core is what every screen shares, home and settings and the
//     rest (core.go). Its state is commons.State, which the pages in
//     packages of their own are given.
//   - the parts after the pages are the exercise: a lesson,
//     gjentaking, free practice, the game with lives, Vekeprøve.
//
// Rhythm, the tone ladder and the key signatures are packages of their
// own, internal/rhythm, ladder and signature, and so are the pages behind
// home, internal/menus; the game keeps each page as a named field and
// bridges to it (rhythm.go, ownpages.go, menupages.go).
type Game struct {
	core // what every screen shares (core.go)

	// statsPage is the statistics (internal/menus)
	statsPage menus.Stats
	// collectionPage is the medals won (internal/menus)
	collectionPage menus.Collection
	// settingsPage is the settings (internal/menus)
	settingsPage menus.Settings
	// lessonListPage is a program's lessons (internal/menus)
	lessonListPage menus.LessonList
	// homePage is the home screen (internal/menus)
	homePage menus.Home

	// rhythmPage is the rhythm exercise (internal/rhythm)
	rhythmPage rhythm.Page
	// ladderPage is the tone ladder (internal/ladder)
	ladderPage ladder.Page
	// signaturePage is faste forteikn (internal/signature)
	signaturePage signature.Page
	// nextstepPage is neste steg (internal/nextstep)
	nextstepPage nextstep.Page

	// board is the end of a run (internal/scoreboard)
	board scoreboard.Board

	// the loading picture, until it has faded from over the game
	intro *splash.Screen

	// q is the question: what runs, what is asked now, and the answer
	// (question.go)
	q question
	// the difference played after a wrong answer (comparison.go)
	comparison comparison

	layouts   // where the parts of the exercises stand
	answerPad // the answer buttons and the keys typed into them
	tally     // the run's count: asked, right, streak
	listening // the listen mode: shapes played, no questions
	rewards   // the score's motion

	band staff.Band // over the staff's hidden notes, as it slides

	piano piano3D // the keys, and what lights them (pianohands.go)

	syncing syncing // the player's account (accountsync.go)
}

// answerPad is the row of answer buttons and what is typed into it:
// laid out in exercisebuttons.go, drawn in draw.go, and
// pressed in exercise.go and its Mac and phone halves.
type answerPad struct {
	buttons []control.Button
	// buttonsCacheKey: the size and setup the buttons were laid out
	// for; they are laid out again when it changes
	buttonsCacheKey buttonsKey
	// editing: free practice on a phone: a tap on an answer switches
	// it on or off (editButton)
	editing bool
	// minorPending: V is pressed, so the next digit means the minor
	// interval
	minorPending bool
}

// tally is the count of the run: how many asked and right, and the
// streak. answer.go counts, and in gjentaking rhythmCardDone; the chips
// show it, and result hands it to the board (lesson.go). The rhythm round
// keeps its own count.
type tally struct {
	asked, right, total, streak int
	// results: right or not, per question asked in this lesson
	results     []bool
	reviewTotal int // the cards of this gjentaking session
}

// listening is the listen mode: no questions, the shapes of a lesson
// are played and named, one by one (lesson.go, exercise.go).
type listening struct {
	paused   bool
	listenAt float64 // when the next shape starts
}

// waiting reports whether a next shape is still to come.
func (l *listening) waiting(now float64) bool { return l.listenAt > now }

// rewards is what answers earn beyond the count: the score and the combo
// (juice.go). What flies and flashes for them is on the stage (core).
type rewards struct {
	juice juice // the run's score and combo
	// how many times ×3 has been praised since the game was opened: its
	// two words take turns (praise.Moment.TripleWord). Not of the run:
	// ×3 comes once in some seventy answers, so most runs would have the
	// first word only
	tripled int
	// praisedRuns counts the runs praised (praise.Moment.Runs)
	praisedRuns int
}

// New makes the game on the platform p (platform.go). The window is open
// already: textures, shaders and fonts need its drawing context.
//
// The platform comes first, since the window's size, the language and
// every date are asked of it. Then what is read from files, with the sound
// device; then the sounds, which need that device; then the pictures. The
// reminder comes last: it is in the language load chose, and is counted
// from the cards it read.
//
// Where the platform shows the loading picture, each step also moves it
// on (g.intro; its methods do nothing where there is none).
func New(p Platform) *Game {
	rl.SetExitKey(0) // Esc goes back instead of quitting
	applyPlatform(p)
	colourMedals()
	g := new(Game).wire()
	g.Voice.Fits = g.partFits
	g.load()
	g.makeSounds()
	g.intro.Loading(0.8)
	g.warmPictures()
	g.intro.Loading(1)
	g.scheduleReminder()
	g.readyVoice()
	return g
}

// tongueAtStart is the language the game starts in, for its texts and its
// voice alike: the one chosen in it; until one is, the first of the
// device's that it has; else English.
//
// Before 2026-12-28 many devices gave nynorsk whatever they were set to.
// Who played then and never chose a language keeps the one they had: a
// save from that time has no LangAtStart, and gets it here. Who only
// opened the game, and left, gets the device's. A browser keeps this by
// itself (Platform.StartLanguage), and a save there has no LangAtStart: one
// from elsewhere is not heeded, and goes.
func tongueAtStart(save *drill.Progress, p Platform) *localization.Language {
	if p.StartLanguage != nil {
		save.LangAtStart = ""
	}
	if save.Lang != "" {
		return localization.LanguageNamed(save.Lang)
	}
	if p.StartLanguage != nil {
		return p.StartLanguage()
	}
	var tags []string
	if p.Languages != nil {
		tags = p.Languages()
	}
	now := localization.DeviceLanguage(tags)
	if now == nil {
		now = localization.English
	}
	if save.LangAtStart == "" {
		var former *localization.Language
		if p.FormerLanguage != nil {
			former = p.FormerLanguage(tags)
		}
		if former == nil {
			former = localization.Nynorsk
		}
		save.LangAtStart = drill.LangOfDevice
		if former != now && !save.Untouched() {
			save.LangAtStart = former.Name // saved with the rest
		}
	}
	if save.LangAtStart != drill.LangOfDevice {
		now = localization.LanguageNamed(save.LangAtStart)
	}
	// for whoever asks why it came in that language (Sak 403)
	rl.TraceLog(rl.LogInfo, "%s", fmt.Sprintf(
		"GEHOER: starts in %s; the device has %s; kept: %s", now.Name,
		strings.Join(tags, " "), save.LangAtStart))
	return now
}

// load reads what the game knows from files: the player's progress and
// cards, the programs, and the fonts. The progress comes first, because it
// holds the language chosen and whether the phone may buzz, and the cards
// before the mastery, which is counted from them. The loading picture and
// its player come as early as they can, right after the language: all
// after them is a wait it covers.
func (g *Game) load() {
	g.startSync()
	copySaved()
	g.Progress = drill.LoadProgress()
	g.begin()
	g.Tongue = tongueAtStart(g.Progress, platform)
	g.Renderer = notation.NewRaylibRenderer()
	g.Buffer = notation.NewCommandBuffer()
	if platform.Intro {
		g.intro = splash.New(FitScreen)
	}
	g.Player = sound.NewPlayer()
	g.intro.WithSound(g.Player)  // the loading picture's scale sounds
	buzzOff = g.Progress.BuzzOff // the setting, from last time
	drill.BuildShapes()
	g.Cards = drill.LoadCards()
	g.readAnswers()
	g.Programs = drill.BuildPrograms()
	g.Groups = drill.BuildGroups(g.Programs)
	g.HomeGroup = -1
	g.intro.Loading(0.25)

	font, err := notation.LoadMusicFont(
		"assets/fonts/Leland/leland_metadata.json",
		"assets/fonts/Leland/Leland.otf")
	if err != nil {
		panic("Failed to load music font: " + err.Error())
	}
	g.Engraver = notation.NewEngraver(font)
	g.intro.Loading(0.5)

	g.LoadFonts(scoreboard.ScoreSize)
	g.intro.FontsLoaded(g.LogoBig, g.ButtonFont)
	if g.intro != nil {
		g.homePage.PaintAhead() // begun now; Run asks for them
	}
	g.intro.Loading(0.75)
}

// makeSounds makes the short sounds the game computes itself: they lie in
// no file. All are made here, while a wait is expected; made at their
// first use, each held up the game at that moment. It comes after load,
// whose NewPlayer opens the sound device.
func (g *Game) makeSounds() {
	g.Click = sound.MakeClick()
	thwockClip = sound.MakeThwock()
	control.Click = thwock // every button pressed sounds it (thwock.go)
	g.Pop = sound.MakePop()
	g.Twinkle = sound.MakeTwinkle()
	// Rytme's: its click, the two hands, and the sounds of an answer, on
	// a track where each comes at its very sample
	r := &g.rhythmPage
	r.KeepResult = platform.KeepResult
	r.Beat, r.Downbeat = sound.MakeBeat(), sound.MakeDownbeat()
	r.Track = sound.OpenTrack(r.Beat, r.Downbeat, sound.Clap(),
		sound.Clave(), g.Pop, g.Click)
}

// warmPictures paints the pictures and makes the shaders a question will
// need. Made the first time they are shown, each held up the game at that
// moment. It needs only the window, and could come before the sounds as
// well; it stands last, where it ends the wait: when it is done, nothing
// a question shows is left to make.
func (g *Game) warmPictures() {
	// the hearts of the game, full and lost, in both themes
	sugars := []material.SugarKey{
		{Colour: look.Wrong, Filled: true, Heart: true}}
	for _, night := range []bool{false, true} {
		sugars = append(sugars,
			material.SugarKey{Colour: look.Wrong, Heart: true, Night: night},
			// the star on the staff after a right answer, and the
			// empty one (Sak 199)
			material.SugarKey{Colour: look.Star, Star: true, Night: night})
	}
	sugars = append(sugars,
		material.SugarKey{Colour: look.Star, Filled: true, Star: true},
		// the balls of the answers, right and wrong
		material.SugarKey{Colour: look.Right, Filled: true},
		material.SugarKey{Colour: look.Wrong, Filled: true})
	// they are worked out side by side, each on a thread of its own
	// (bake.Later): wait here, under the loading picture, till all are
	for ready := false; !ready; {
		ready = true
		for _, k := range sugars {
			if !material.MakeSugar(k) {
				ready = false
			}
		}
		if !ready && !threads.Own {
			bake.RunLater() // one thread: they are made here
		} else if !ready {
			time.Sleep(5 * time.Millisecond)
		}
	}
	g.warm() // shaders and the like, so none is made in mid-game
}

func (g *Game) Close() {
	g.Player.Close()
}

// sounding tells whether sound is playing or due.
func (g *Game) sounding() bool {
	now := look.Seconds()
	// the rhythm screen's click goes on as long as it is open, put on
	// the track frame by frame (rhythm, putClicks)
	return !g.Timeline.Empty() || g.Voice.Until > now ||
		g.waiting(now) || g.Screen == commons.ScreenRhythm ||
		g.nextstepPage.Waiting()
}

// ticking tells whether a clock runs on the question, Spel's.
func (g *Game) ticking() bool { return g.q.deadline() > look.Seconds() }

// needsFrames tells whether the Mac's window must draw every frame though
// nothing is pressed (loop.go). Resting, it looks only every lookEvery:
// sound would come late, and Spel's time ran out up to that much late
// (Sak 260).
func (g *Game) needsFrames() bool { return g.sounding() || g.ticking() }

func (g *Game) Run() {
	if g.intro != nil {
		g.intro.MarkLoaded()
	}
	loop(g.needsFrames, func() {
		frameBegins() // the freeze watch (freezewatch.go)
		FitScreen()
		stopwatch.Part("stickers")
		material.StorePuffs() // stickers kept the same, onto textures
		if g.intro != nil {
			// the start screen's name, staff and tag are painted
			// meanwhile, beside the drawing
			ready := g.homePage.PaintAhead()
			if g.intro.Closed(look.Seconds(), ready) {
				// the loading picture still covers the game
				g.intro.Frame()
				return
			}
		}
		if g.Screen == commons.ScreenExercise {
			// the phone may have turned, the window been resized: the
			// answers are laid out again for the screen as it is now
			stopwatch.Part("piano")
			g.beforeFrame()
		}
		if g.Screen == commons.ScreenScaleSteps {
			g.nextstepPage.RenderPiano()
		}
		stopwatch.Part("update")
		g.Update()
		look.SetBusy(g.sounding()) // for this frame's drawing
		stopwatch.Part("draw")
		g.Draw()
		stopwatch.PartsDone()
	})
}

// openAskedReview goes straight to gjentaking when the reminder is tapped,
// from wherever the game stood. One going on already is left to go on.
func (g *Game) openAskedReview() {
	if g.reviewing() {
		return
	}
	g.Voice.Hush()
	g.StopTones()
	if g.reviewReady() {
		g.startReview()
	} else {
		// nothing due after all: the home screen says when
		g.Screen = commons.ScreenHome
	}
}

// Update runs one frame, but for its drawing.
func (g *Game) Update() {
	// before the batch: all that was played is saved. The first is the
	// apps', the other the browser's
	g.syncAccount()
	g.takeSaved()
	g.Progress.BeginBatch()
	defer g.Progress.EndBatch()
	thwocked = false  // a new frame: the next press may sound
	defer keyThwock() // a key down sounds: thwock if taken, else Basso
	g.comeBack()      // the player may have been away (comeback.go)
	readBack()
	defer g.offerBack()
	if platform.ReviewAsked != nil && platform.ReviewAsked() {
		g.openAskedReview()
	}
	g.Player.Update()
	g.updateVoice(look.Seconds())
	control.BeginFrame(platform.Taps) // this frame's fingers and clicks
	g.updateScroll()
	pages[g.Screen].update(g) // the screen's own part (screens.go)
	g.markFunnel()            // where the player has come (funnel.go)
	g.Tick()                  // what moves by itself (tick.go)
	g.watchAudio()            // the audio debug build (audiodebug.go)
}
