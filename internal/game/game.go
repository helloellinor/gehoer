// Package game is the ear training application: a menu of learning
// programs, and the exercise that plays tones and checks the answer.
package game

import (
	"time"

	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/engraver"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/musicfont"
	"gehoer/internal/renderer"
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
	modeFree   mode = iota // free practice: every choice, switched off and on at will
	modeLesson             // a lesson of a program
	modeListen             // a lesson's shapes played and named, no questions
	modeReview             // spaced repetition: the cards that are due
	modeBlitz              // the endless game with lives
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

type Game struct {
	core       // what every screen shares (core.go)
	statsPage  // the statistics screen
	rhythmPage // the rhythm exercise

	buttonsCacheKey buttonsKey

	// all below is the exercise: a lesson, gjentaking, the game
	piano    piano3D // the 3D piano on a phone
	mode     mode    // what kind of exercise runs
	program  int     // index into programs, -1 = free practice
	lessonNo int
	step     stepQ       // tonestige (wholehalfsteps.go)
	keySig   keySigQ     // faste forteikn (keysignatures.go)
	later    []timedTone // tones waiting for their moment

	lesson  drill.Lesson
	kind    drill.Kind
	style   drill.Style
	enabled []bool // per choice; only free practice can switch choices off
	editing bool   // free practice on a phone: a tap on an answer switches it on or off (editButton)
	buttons []control.Button

	q            question
	answered     bool
	chosen       int
	minorKey     bool // V is pressed, so the next digit means the minor interval
	schedule     []event
	reviewBass   bool // the card asked in gjentaking is in the bass clef
	reviewCircle bool // the card asked is a Kvintsirkel card
	// nextAt: the times in the schedule, read before it is gone through
	nextAt []float64

	asked, right, total, streak int
	results                     []bool // right or not, per question asked in this lesson
	reviewTotal                 int    // the cards of this gjentaking session
	board                       board  // the end of the run, as its score board shows it

	nextDue time.Time // when the card just answered comes back
	replays int       // times the current question was played again
	// Vekeprøve, while it is taken
	weeklyTest weeklyTest
	askedAt    float64 // when the current question started

	unlockAt float64 // answers are refused until the tones have sounded

	// after a wrong answer the right and the chosen shape are played in turn
	compare      []segment
	compareEnd   float64
	wayNotes     []wayNote    // tonetrinn: the way home, written on the staff as it sounds
	bandCanvas   rl.Rectangle // where the band over the hidden notes lies, on the canvas
	bandL, bandR float32      // its edges as drawn, sliding to fit what it covers

	bonus bonus
	juice juice // score, combo and the motion around them
	blitz blitz // the endless game with lives
	// the loading picture, until it has faded from over the game
	intro *splash.Screen

	// listening: no questions, the shapes of a lesson are played and named
	paused   bool
	listenAt float64 // when the next shape starts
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
	if p.Taps != nil {
		control.Taps = p.Taps
	}
	FitScreen() // with the platform's window

	g := new(Game).wire()
	g.progress = drill.LoadProgress()
	g.Tongue = drill.SystemLanguage() // until one is chosen in the game
	if g.progress.Lang != "" {
		g.Tongue = localization.LanguageNamed(g.progress.Lang)
	}
	g.Renderer = renderer.NewRaylibRenderer()
	g.Buffer = renderer.NewCommandBuffer()
	g.Loc = localization.NewNynorskLocalization("C", "dur")
	if Intro {
		g.intro = splash.New(FitScreen)
	}
	g.Player = sound.NewPlayer()
	TapNow = g.soundNow
	SlideNow = g.slideNow
	g.intro.WithSound(g.Player)  // the loading picture's scale sounds
	buzzOff = g.progress.BuzzOff // the setting, from last time
	drill.BuildShapes(g.Loc)
	g.cards = drill.LoadCards()
	g.mastery, g.dayBegan = loadMastery(g.cards)
	g.programs = drill.BuildPrograms()
	g.groups = drill.BuildGroups(g.programs)
	g.homeGroup = -1
	g.intro.Loading(0.25)

	font, err := musicfont.LoadMusicFont("external/smufl", "assets/fonts/Leland/leland_metadata.json", "assets/fonts/Leland/Leland.otf", settings.MusicFontSizePx)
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
	downbeatClip = sound.MakeDownbeat()
	g.Pop = sound.MakePop()
	g.Twinkle = sound.MakeTwinkle()
	// the rhythm's two hands too: made at the first clap, each held
	// up the game at that moment
	sound.Clap()
	sound.Clave()
	// the hearts of the game, full and lost, in both themes: painted the
	// first time they are shown, each held up the game at that moment
	sugars := []material.SugarKey{{Colour: look.Wrong, Filled: true, Heart: true}}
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

// testHook lets a build give a test what it needs (internal/game/answerkey_js.go)
var testHook func(g *Game)

// ticking tells whether a clock runs on the question, Spel's (Run sets
// it). The Mac's window does not rest then (loop.go): resting, it looks
// only every lookEvery, and the time ran out up to that much late
// (Sak 260).
var ticking = func() bool { return false }

func (g *Game) Run() {
	if testHook != nil {
		testHook(g)
	}
	if g.intro != nil {
		g.intro.MarkLoaded()
	}
	// sound due or playing: the web page draws every frame (loop_js.go)
	look.Busy = func() bool {
		now := look.Seconds()
		// the rhythm screen's click goes on as long as it is open,
		// handed out frame by frame (clickRhythm)
		return len(g.schedule) > 0 || g.voice.Until > now ||
			g.listenAt > now || g.screen == screenRhythm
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
		if g.screen == screenExercise {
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
		group:    g.group,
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
	g.progress.BeginBatch()
	defer g.progress.EndBatch()
	thwocked = false  // a new frame: the next press may sound
	defer keyThwock() // a key down sounds: thwock if taken, else Basso
	readBack()
	defer g.offerBack()
	if platform.ReviewAsked != nil && platform.ReviewAsked() &&
		!(g.screen == screenExercise && g.mode == modeReview) {
		// straight to gjentaking, from wherever the game stood; one going
		// on already is left to go on
		g.voice.Hush()
		g.Player.Stop()
		g.schedule = g.schedule[:0]
		if g.reviewReady() {
			g.startReview()
		} else {
			g.screen = screenHome // nothing due after all: the home screen says when
		}
	}
	g.Player.Update()
	g.updateVoice(look.Seconds())
	control.BeginFrame() // this frame's fingers, clicks and keys
	g.updateScroll()
	pages[g.screen].update(g) // the screen's own part (screens.go)
	g.markFunnel()            // where the player has come (funnel.go)
}
