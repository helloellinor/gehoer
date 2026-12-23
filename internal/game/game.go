// Package game is the ear training application: a menu of learning
// programs, and the exercise that plays tones and checks the answer.
package game

import (
	"time"

	"gehoer/internal/bake"
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/effects"
	"gehoer/internal/ladder"
	"gehoer/internal/layout"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/menus"
	"gehoer/internal/notation"
	"gehoer/internal/quiz"
	"gehoer/internal/rhythm"
	"gehoer/internal/signature"
	"gehoer/internal/sound"
	"gehoer/internal/splash"
	"gehoer/internal/stopwatch"
	"gehoer/internal/threads"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const
// the score on the result screen: a major seventh over the
// menu title, 109.4
bigScoreSize = layout.MacMenuTitle * look.MajorSeventh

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

type buttonsKey struct {
	layout.Canvas // with the camera hole, which moves when the phone turns
	mode          mode
	kind          drill.Kind
	program       int
	lessonNo      int
	group         int
	choices       int
	circle        bool
	editing       bool
	tongue        *localization.Language
}

// Game is the whole application. It is put together from parts, each
// embedded, so g.answered and g.Progress are reached as before:
//
//   - core is what every screen shares, home and settings and the
//     rest (core.go). Its state is commons.State, in a package of
//     its own, so the screens can later move out of game too.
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

	// the loading picture, until it has faded from over the game
	intro *splash.Screen

	layouts         // where the parts of the exercises stand
	exerciseSetup   // what runs: mode, program, lesson, kind
	answerPad       // the answer buttons and the keys typed into them
	currentQuestion // the question asked now, and its answer
	timeline        // the tones and pictures due, each at its time
	tally           // the run's count: asked, right, streak, board
	listening       // the listen mode: shapes played, no questions
	kindState       // what single kinds of exercise keep for themselves
	modeRuns        // the game with lives, and Vekeprøve
	rewards         // the bonus round, and the score's motion
}

// exerciseSetup is what the exercise is set to run: chosen on a menu
// page or the home screen (lesson.go), and read by nearly every part
// of the exercise to know what to ask, play and draw.
type exerciseSetup struct {
	mode     mode // what kind of exercise runs
	program  int  // index into programs, -1 = free practice
	lessonNo int

	lesson drill.Lesson
	style  drill.Style

	// the kind of question asked, set by setKind alone: which it is, and
	// what is so for it (its traits, internal/quiz). kinds is where the
	// kinds themselves lie
	kind   drill.Kind
	traits quiz.Traits
	kinds  quiz.Set

	// enabled: per choice; only free practice can switch choices off
	enabled []bool
}

// answerPad is the row of answer buttons and what is typed into it:
// laid out in game.go and exercisebuttons.go, drawn in draw.go, and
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

// currentQuestion is the question asked now: what it is, when it was
// asked, and the answer given. question.go fills it, answer.go judges
// it, and the drawing and playback read it.
type currentQuestion struct {
	q        question
	answered bool
	chosen   int

	askedAt  float64 // when the current question started
	heardAt  float64 // when its last tone started: the thinking begins
	unlockAt float64 // answers are refused until the tones have sounded
	replays  int     // times the current question was played again

	nextDue    time.Time // when the card just answered comes back
	reviewBass bool      // the card asked in gjentaking is in the bass clef
}

// timeline is what is due to sound or show, each at its moment: the
// question's tones, and after a wrong answer the comparison. The
// question and answer code fill it; playback.go and exercise.go go
// through it frame by frame.
type timeline struct {
	schedule []event
	// nextAt: the times in the schedule, read before it is gone
	// through
	nextAt []float64

	// after a wrong answer the right and the chosen shape are played
	// in turn
	compare    []segment
	compareEnd float64

	frameAt float64 // the last frame, to know a long absence (comeBack)
}

// tally is the count of the run: how many asked and right, the streak,
// and the board at the end. answer.go and, in gjentaking, the rhythm
// card's bridge (rhythm.go, updateRhythm) count; rank.go and
// scoreboard.go show it. The rhythm round keeps its own count.
type tally struct {
	asked, right, total, streak int
	// results: right or not, per question asked in this lesson
	results     []bool
	reviewTotal int   // the cards of this gjentaking session
	board       board // the end of the run, as its score board shows it
}

// listening is the listen mode: no questions, the shapes of a lesson
// are played and named, one by one (lesson.go, exercise.go).
type listening struct {
	paused   bool
	listenAt float64 // when the next shape starts
}

// kindState is what single kinds of exercise keep for their own
// questions and drawing: tonetrinn, the band over hidden notes, and the
// 3D piano.
type kindState struct {
	// wayNotes: tonetrinn: the way home, written on the staff as it
	// sounds (scaledegrees.go)
	wayNotes []wayNote
	// bandCanvas: where the band over the hidden notes lies, on the
	// canvas (staff.go)
	bandCanvas   rl.Rectangle
	bandL, bandR float32 // its edges as drawn, sliding to fit what it covers

	piano piano3D // the 3D piano on a phone
}

// modeRuns is the state of the two modes with a run of their own:
// the game with lives (blitz.go) and Vekeprøve (weeklytest.go).
type modeRuns struct {
	blitz      blitz      // the endless game with lives
	weeklyTest weeklyTest // Vekeprøve, while it is taken
}

// rewards is what answers earn beyond the count: the bonus round
// (bonus.go), the score and the combo (juice.go), and what flies and
// flashes for them.
type rewards struct {
	bonus bonus
	juice juice // the run's score and combo
	// the flashes, the sparks, the flying stars and their sounds
	stage effects.Stage
}

// New makes the game on the platform p (platform.go). The window is open
// already: textures, shaders and fonts need its drawing context.
//
// The platform comes first, since the window's size, the language and
// every date are asked of it. Then what is read from files, with the sound
// device; then the sounds, which need that device; then the pictures. The
// voice and the reminder come last: they are in the language load chose,
// and the reminder is counted from the cards it read.
//
// Where the platform shows the loading picture, each step also moves it
// on (g.intro; its methods do nothing where there is none).
func New(p Platform) *Game {
	rl.SetExitKey(0) // Esc goes back instead of quitting
	applyPlatform(p)
	colourMedals()
	g := new(Game).wire()
	g.load()
	g.makeSounds()
	g.warmPictures()
	voice.Unpack(g.Tongue)
	g.intro.Loading(1)
	g.scheduleReminder()
	return g
}

// load reads what the game knows from files: the player's progress and
// cards, the programs, and the fonts. The progress comes first, because it
// holds the language chosen and whether the phone may buzz, and the cards
// before the mastery, which is counted from them. The loading picture and
// its player come as early as they can, right after the language: all
// after them is a wait it covers.
func (g *Game) load() {
	g.Progress = drill.LoadProgress()
	// the system's language, until one is chosen in the game
	g.Tongue = localization.SystemLanguage(platform.SystemBokmal,
		platform.SystemEnglish)
	if g.Progress.Lang != "" {
		g.Tongue = localization.LanguageNamed(g.Progress.Lang)
	}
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

	g.LoadFonts(bigScoreSize)
	g.intro.FontsLoaded(g.LogoBig, g.ButtonFont)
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
	// the rhythm's click: the thwock on every beat, a heavier one on
	// each bar's first
	g.rhythmPage.Beat = thwockClip
	g.rhythmPage.Downbeat = sound.MakeDownbeat()
	g.Pop = sound.MakePop()
	g.Twinkle = sound.MakeTwinkle()
	// the rhythm's two hands too
	sound.Clap()
	sound.Clave()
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
			if material.SugarTexture(k).ID == 0 {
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
	// the rhythm screen's click goes on as long as it is open, handed
	// out frame by frame (clickRhythm)
	return len(g.schedule) > 0 || g.Voice.Until > now ||
		g.listenAt > now || g.Screen == commons.ScreenRhythm
}

// ticking tells whether a clock runs on the question, Spel's.
func (g *Game) ticking() bool { return g.deadline() > look.Seconds() }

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
		if g.intro != nil && g.intro.Closed(look.Seconds()) {
			// the loading picture still covers the game
			g.intro.Frame()
			return
		}
		if g.Screen == commons.ScreenExercise {
			// the phone may have turned, the window been resized: the
			// answers are laid out again for the screen as it is now
			stopwatch.Part("piano")
			g.syncChoiceButtons()
			g.renderPiano()
		}
		stopwatch.Part("update")
		g.Update()
		look.SetBusy(g.sounding()) // for this frame's drawing
		stopwatch.Part("draw")
		g.Draw()
		stopwatch.PartsDone()
	})
}

func (g *Game) syncChoiceButtons() {
	k := buttonsKey{
		Canvas:   g.Canvas(),
		mode:     g.mode,
		kind:     g.kind,
		program:  g.program,
		lessonNo: g.lessonNo,
		group:    g.Group,
		choices:  len(g.lesson.Choices),
		circle:   g.circle(),
		editing:  g.editing,
		tongue:   g.Tongue,
	}
	if !Arranging && len(g.buttons) == k.choices && k == g.buttonsCacheKey {
		return
	}
	g.buttons = g.choiceButtons()
	g.buttonsCacheKey = k
}

func (g *Game) Update() {
	g.Progress.BeginBatch()
	defer g.Progress.EndBatch()
	thwocked = false  // a new frame: the next press may sound
	defer keyThwock() // a key down sounds: thwock if taken, else Basso
	g.comeBack()      // the player may have been away (comeback.go)
	readBack()
	defer g.offerBack()
	if platform.ReviewAsked != nil && platform.ReviewAsked() &&
		!(g.Screen == commons.ScreenExercise && g.mode == modeReview) {
		// straight to gjentaking, from wherever the game stood; one going
		// on already is left to go on
		g.Voice.Hush()
		g.Player.Stop()
		g.schedule = g.schedule[:0]
		if g.reviewReady() {
			g.startReview()
		} else {
			// nothing due after all: the home screen says when
			g.Screen = commons.ScreenHome
		}
	}
	g.Player.Update()
	g.updateVoice(look.Seconds())
	control.BeginFrame(platform.Taps) // this frame's fingers and clicks
	g.updateScroll()
	pages[g.Screen].update(g) // the screen's own part (screens.go)
	g.markFunnel()            // where the player has come (funnel.go)
	g.Tick()                  // what moves by itself (tick.go)
}
