// Package game is the ear training application: a menu of learning
// programs, and the exercise that plays tones and checks the answer.
package game

import (
	"time"

	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/engraver"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/menus"
	"gehoer/internal/musicfont"
	"gehoer/internal/renderer"
	"gehoer/internal/rhythm"
	"gehoer/internal/settings"
	"gehoer/internal/sound"
	"gehoer/internal/splash"
	"gehoer/internal/threads"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const
// the score on the result screen: a major seventh over the
// menu title, 109.4
bigScoreSize = macMenuTitle * look.MajorSeventh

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
	w, h, ts float32
	mode     mode
	kind     drill.Kind
	program  int
	lessonNo int
	group    int
	choices  int
	circle   bool
	editing  bool
	tongue   *localization.Language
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
// The rhythm exercise is a package of its own, internal/rhythm, and
// so are the pages behind home, internal/menus; the game keeps each
// page as a named field and bridges to it (rhythm.go, menupages.go).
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

	// the loading picture, until it has faded from over the game
	intro *splash.Screen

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
	kind   drill.Kind
	style  drill.Style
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
	// columns: how many answers stand in a row on the Mac, and the
	// lesson that was worked out for (macColumns)
	columns    int
	columnsFor string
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

	nextDue      time.Time // when the card just answered comes back
	reviewBass   bool      // the card asked in gjentaking is in the bass clef
	reviewCircle bool      // the card asked is a Kvintsirkel card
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
	later  []timedTone // tones waiting for their moment

	// after a wrong answer the right and the chosen shape are played
	// in turn
	compare    []segment
	compareEnd float64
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
// questions and drawing: tonestige, faste forteikn, tonetrinn, the
// band over hidden notes, and the 3D piano.
type kindState struct {
	step   stepQuestion   // tonestige (wholehalfsteps.go)
	keySig keySigQuestion // faste forteikn (keysignatures.go)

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
// (bonus.go), and the score, combo and the motion around them
// (juice.go).
type rewards struct {
	bonus bonus
	juice juice // score, combo and the motion around them
}

// Intro, set before New, shows the loading picture while the game loads.
var Intro bool

// New makes the game on the platform p (platform.go).
func New(p Platform) *Game {
	rl.SetExitKey(0) // Esc goes back instead of quitting

	// the platform's hooks, and those the packages under the game
	// read; a nil hook leaves theirs as it is, their own way
	platform = p
	if p.DarkMode != nil {
		look.DarkMode = p.DarkMode
	}
	if p.DrawScale != nil {
		look.DrawScale = p.DrawScale
	}
	if p.WindowSize != nil {
		look.WindowSize = p.WindowSize
	}
	if p.ScreenCorner != nil {
		look.ScreenCorner = p.ScreenCorner
	}
	if p.SystemBokmal != nil {
		drill.SystemBokmal = p.SystemBokmal
	}
	if p.SystemEnglish != nil {
		drill.SystemEnglish = p.SystemEnglish
	}
	if p.UTCOffset != nil {
		drill.UTCOffset = p.UTCOffset
	}
	if p.Taps != nil {
		control.Taps = p.Taps
	}
	FitScreen() // with the platform's window

	g := new(Game).wire()
	g.Progress = drill.LoadProgress()
	g.Tongue = drill.SystemLanguage() // until one is chosen in the game
	if g.Progress.Lang != "" {
		g.Tongue = localization.LanguageNamed(g.Progress.Lang)
	}
	g.Renderer = renderer.NewRaylibRenderer()
	g.Buffer = renderer.NewCommandBuffer()
	if Intro {
		g.intro = splash.New(FitScreen)
	}
	g.Player = sound.NewPlayer()
	TapNow = g.soundNow
	SlideNow = g.slideNow
	g.intro.WithSound(g.Player)  // the loading picture's scale sounds
	buzzOff = g.Progress.BuzzOff // the setting, from last time
	drill.BuildShapes()
	g.Cards = drill.LoadCards()
	var lastRight []time.Time
	g.mastery, g.DayBegan, lastRight = loadMastery(g.Cards)
	g.Progress.RightAt(lastRight...)
	g.Programs = drill.BuildPrograms()
	g.Groups = drill.BuildGroups(g.Programs)
	g.HomeGroup = -1
	g.intro.Loading(0.25)

	font, err := musicfont.LoadMusicFont("external/smufl",
		"assets/fonts/Leland/leland_metadata.json",
		"assets/fonts/Leland/Leland.otf", settings.MusicFontSizePx)
	if err != nil {
		panic("Failed to load music font: " + err.Error())
	}
	g.Engraver = engraver.NewEngraver(font)
	g.intro.Loading(0.5)

	g.LoadFonts(bigScoreSize)
	g.intro.FontsLoaded(g.LogoBig, g.ButtonFont)
	g.intro.Loading(0.75)

	g.Click = sound.MakeClick()
	thwockClip = sound.MakeThwock()
	// the rhythm's click: the thwock on every beat, a heavier one on
	// each bar's first
	g.rhythmPage.Beat = thwockClip
	g.rhythmPage.Downbeat = sound.MakeDownbeat()
	g.Pop = sound.MakePop()
	g.Twinkle = sound.MakeTwinkle()
	// the rhythm's two hands too: made at the first clap, each held
	// up the game at that moment
	sound.Clap()
	sound.Clave()
	// the hearts of the game, full and lost, in both themes: painted the
	// first time they are shown, each held up the game at that moment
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
	// (bakedLater): wait here, under the loading picture, till all are
	for ready := false; !ready; {
		ready = true
		for _, k := range sugars {
			if material.SugarTexture(k).ID == 0 {
				ready = false
			}
		}
		if !ready && !threads.Own {
			look.RunLater() // one thread: they are made here
		} else if !ready {
			time.Sleep(5 * time.Millisecond)
		}
	}
	g.warm() // shaders and the like, so none is made in mid-game
	voice.Unpack(g.Tongue)
	VoiceArrived = func() { voice.Unpack(g.Tongue) }
	g.intro.Loading(1)
	g.scheduleReminder()
	return g
}

func (g *Game) Close() {
	g.Player.Close()
}

// ticking tells whether a clock runs on the question, Spel's (Run sets
// it). The Mac's window does not rest then (loop.go): resting, it looks
// only every lookEvery, and the time ran out up to that much late
// (Sak 260).
var ticking = func() bool { return false }

func (g *Game) Run() {
	if g.intro != nil {
		g.intro.MarkLoaded()
	}
	// sound due or playing: the loop draws every frame (loop.go)
	look.Busy = func() bool {
		now := look.Seconds()
		// the rhythm screen's click goes on as long as it is open,
		// handed out frame by frame (clickRhythm)
		return len(g.schedule) > 0 || g.Voice.Until > now ||
			g.listenAt > now || g.Screen == commons.ScreenRhythm
	}
	ticking = func() bool { return g.deadline() > look.Seconds() }
	loop(func() {
		frameBegins() // the freeze watch (freezewatch.go)
		FitScreen()
		look.Part("stickers")
		material.StorePuffs() // stickers kept the same, onto textures
		if g.intro != nil && g.intro.Closed(look.Seconds()) {
			// the loading picture still covers the game
			g.intro.Frame()
			return
		}
		if g.Screen == commons.ScreenExercise {
			// the phone may have turned, the window been resized: the
			// answers are laid out again for the screen as it is now
			look.Part("piano")
			g.syncChoiceButtons()
			g.renderPiano()
		}
		look.Part("update")
		g.Update()
		look.Part("draw")
		g.Draw()
		look.PartsDone()
	})
}

func (g *Game) syncChoiceButtons() {
	k := buttonsKey{
		w:        look.ScreenWidth,
		h:        look.ScreenHeight,
		ts:       look.TextScale(),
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
	control.BeginFrame() // this frame's fingers, clicks and keys
	g.updateScroll()
	pages[g.Screen].update(g) // the screen's own part (screens.go)
	g.markFunnel()            // where the player has come (funnel.go)
	g.Tick()                  // what moves by itself (tick.go)
}
