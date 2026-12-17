// Package game is the ear training application: a menu of learning
// programs, and the exercise that plays tones and checks the answer.
package game

import (
	"math/rand"
	"strings"
	"time"
	"unicode"

	"gehoer/internal/engraver"
	"gehoer/internal/funnel"
	"gehoer/internal/localization"
	"gehoer/internal/musicfont"
	"gehoer/internal/renderer"
	"gehoer/internal/settings"
	"gehoer/internal/sound"
	"gehoer/internal/threads"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The canvas is ScreenHeight tall. ScreenWidth is 1200 on the Mac and wider
// on a wide phone screen, so the layout uses the whole screen (see FitScreen).
var ScreenWidth float32 = 1200

// ScreenHeight is 800, and taller when a phone is held upright.
var ScreenHeight float32 = 800

const (
	// the score on the result screen: a major seventh over the
	// menu title, 109.4
	bigScoreSize = macMenuTitle * majorSeventh
)

// seconds between tones played one after the other, per kind
var toneGap = [...]float64{0.55, 0.36, 0.3, 0.55}

// number of different natural roots a question may start on (from middle C), per kind
var rootSpan = [...]int{7, 6, 5, 1}

// semitones of the natural notes C D E F G A B above C
var naturals = [...]int{0, 2, 4, 5, 7, 9, 11}

// naturalMidi gives the MIDI number of a natural note counted in
// diatonic steps, where 28 is middle C.
func naturalMidi(diatonic int) int {
	return 12*(diatonic/7+1) + naturals[diatonic%7]
}

// staffPos converts a diatonic step number to a treble clef staff position.
func staffPos(diatonic int) int {
	return diatonic - 30 // E4, the bottom line
}

// bassShift is how many diatonic steps lower the bass clef lies: its bottom
// line is G2, twelve steps under the treble clef's E4.
const bassShift = 12

// bass reports whether the exercise is written in the bass clef.
func (g *Game) bass() bool {
	if g.mode == modeReview {
		return g.reviewBass // the clef of the card asked
	}
	if g.mode == modeBlitz {
		return g.blitz.bass // drawn for each question
	}
	if g.screen == screenStep {
		return g.stepBass // the ladder's lesson or draw
	}
	return g.program >= 0 && g.programs[g.program].Bass
}

// shift is how far the tones are moved down for the clef in use.
func (g *Game) shift() int {
	if g.bass() {
		return bassShift
	}
	return 0
}

// pos is a tone's place on the staff in the clef in use.
func (g *Game) pos(diatonic int) int { return staffPos(diatonic + g.shift()) }

var accidentalNames = map[int]string{-2: "doubleflat", -1: "flat", 1: "sharp", 2: "doublesharp"}

type tone struct {
	diatonic   int
	midi       int
	accidental string
}

type question struct {
	choice int    // position in lesson.Choices
	tones  []tone // lowest first, ascending: the root first unless inverted
	root   int    // the root's diatonic step
	inv    int    // a chord's inversion: how many of its lowest tones went up an octave
}

// segment is one part of the comparison played after a wrong answer.
type segment struct {
	at   float64
	text string
}

const (
	answerPause = 0.1 // seconds after the last tone before an answer is accepted
	ringTime    = 1.0 // seconds a shape is left to ring before the next one
)

// bonus is the extra round after a right interval answer: the second tone
// stays hidden until its Norwegian name is typed. The right name is taken the
// moment it is typed, a wrong letter ends the round; Return only skips. A right name earns a star
// only if it is typed before the time is out.
type bonus struct {
	state   int
	names   []string // accepted spellings, the usual one first
	typed   string
	started float64
	until   float64 // a star is given up to this time
	last    float64 // when the last letter was typed
	key     int     // the piano key played for it, pitch+1; 0 for none
	endedAt float64 // when the round ended
	namedAt float64 // when the hidden tone's name was said, and written on its key
}

const (
	bonusNone = iota
	bonusPending
	bonusWon     // right and in time: a star
	bonusSlow    // right, but too late for a star
	bonusWrong   // a wrong name was sent
	bonusSkipped // sent empty

	bonusSeconds = 4.0 // when it is out, the round ends by itself
)

var bonusResults = [...]string{bonusWon: "stjerne", bonusSlow: "sein", bonusWrong: "feil", bonusSkipped: "hoppa"}

var letterNames = [...]string{"c", "d", "e", "f", "g", "a", "h"}

// noteNames gives the Norwegian names of a tone: ciss, ess, b and so on.
// In English: c#, eb, bb, and b for the Norwegian h.
func noteNames(t tone) []string {
	if english {
		letter := "cdefgab"[t.diatonic%7 : t.diatonic%7+1]
		switch t.accidental {
		case "sharp":
			return []string{letter + "#"}
		case "flat":
			return []string{letter + "b"}
		}
		return []string{letter}
	}
	letter := letterNames[t.diatonic%7]
	switch t.accidental {
	case "sharp":
		return []string{letter + "iss"}
	case "flat":
		switch letter {
		case "h":
			return []string{"b"}
		case "e":
			return []string{"ess", "es"}
		case "a":
			return []string{"ass", "as"}
		}
		return []string{letter + "ess"}
	}
	return []string{letter}
}

// allNoteNames holds every spelling of every tone the bonus can ask for,
// mapped to the usual spelling of that tone, in the language shown.
func allNoteNames() map[string]string {
	if english {
		return englishNoteNames
	}
	return norwegianNoteNames
}

var norwegianNoteNames, englishNoteNames = func() (a, b map[string]string) {
	was := english
	defer func() { english = was }()
	english = false
	a = noteNamesMade()
	english = true
	return a, noteNamesMade()
}()

func noteNamesMade() map[string]string {
	m := map[string]string{}
	for d := 0; d < 7; d++ {
		for _, acc := range []string{"", "sharp", "flat"} {
			names := noteNames(tone{diatonic: d, accidental: acc})
			for _, n := range names {
				m[n] = names[0]
			}
		}
	}
	return m
}

// isNamePrefix reports whether typed is the start of some note name.
func isNamePrefix(typed string) bool {
	for n := range allNoteNames() {
		if strings.HasPrefix(n, typed) {
			return true
		}
	}
	return false
}

type event struct {
	at   float64
	midi int
	sent bool // handed to the sound already, to start at its moment
	show bool // the ghost plays it on the keys also before the answer: it gives nothing away (a cadence)
	low  bool // of a cadence, below the key's own octave: lit dark
}

// mode is the kind of exercise that runs; only one at a time.
type mode int

const (
	modeFree   mode = iota // free practice: every choice, switched off and on at will
	modeLesson             // a lesson of a program
	modeListen             // a lesson's shapes played and named, no questions
	modeReview             // spaced repetition: the cards that are due
	modeBlitz              // the endless game with lives
)

type Game struct {
	core       // what every screen shares (core.go)
	statsPage  // the statistics screen
	rhythmPage // the rhythm exercise

	// all below is the exercise: a lesson, gjentaking, the game
	piano         piano3D // the 3D piano on a phone
	mode          mode    // what kind of exercise runs
	program       int     // index into programs, -1 = free practice
	lessonNo      int
	stepShown     bool        // tonestige: the answer is revealed
	stepBass      bool        // tonestige: this question is in the F clef
	keySig        keySigQ     // faste forteikn (keysignatures.go)
	later         []timedTone // tones waiting for their moment
	stepD         int         // tonestige: diatonic of the lower note
	stepDown      bool        // tonestige: the pair sounds high, then low
	stepChoseHalf bool        // tonestige: the answer the user gave
	stepAsked     int         // tonestige: questions asked
	stepRight     int         // tonestige: answered right

	lesson  Lesson
	kind    kind
	style   style
	enabled []bool // per choice; only free practice can switch choices off
	editing bool   // free practice on a phone: a tap on an answer switches it on or off (editButton)
	buttons []button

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
	askedAt float64   // when the current question started

	unlockAt float64 // answers are refused until the tones have sounded

	// after a wrong answer the right and the chosen shape are played in turn
	compare      []segment
	compareEnd   float64
	wayNotes     []wayNote    // tonetrinn: the way home, written on the staff as it sounds
	bandCanvas   rl.Rectangle // where the band over the hidden notes lies, on the canvas
	bandL, bandR float32      // its edges as drawn, sliding to fit what it covers

	bonus bonus
	juice juice  // score, combo and the motion around them
	blitz blitz  // the endless game with lives
	intro *intro // the loading picture, until it has faded from over the game

	// listening: no questions, the shapes of a lesson are played and named
	paused   bool
	listenAt float64 // when the next shape starts
}

func New() *Game {
	rl.SetExitKey(0) // Esc goes back instead of quitting

	g := new(Game).wire()
	g.progress = loadProgress()
	g.renderer = renderer.NewRaylibRenderer()
	g.buffer = renderer.NewCommandBuffer()
	g.loc = localization.NewNynorskLocalization("C", "dur")
	if Intro {
		g.intro = newIntro()
	}
	g.player = sound.NewPlayer()
	TapNow = g.soundNow
	SlideNow = g.slideNow
	g.intro.withSound(g.player)  // the loading picture's scale sounds
	buzzOff = g.progress.BuzzOff // the setting, from last time
	buildShapes(g.loc)
	g.cards = loadCards()
	g.mastery = g.cards.loadMastery()
	g.programs = buildPrograms()
	g.groups = buildGroups(g.programs)
	g.homeGroup = -1
	g.intro.loading(0.25)

	font, err := musicfont.LoadMusicFont("external/smufl", "assets/fonts/Leland/leland_metadata.json", "assets/fonts/Leland/Leland.otf", settings.MusicFontSizePx)
	if err != nil {
		panic("Failed to load music font: " + err.Error())
	}
	g.engraver = engraver.NewEngraver(font)
	g.intro.loading(0.5)

	g.loadFonts()
	g.intro.fontsLoaded(g)
	g.intro.loading(0.75)

	g.click = makeClick()
	thwockClip = makeThwock()
	g.pop = makePop()
	g.twinkle = makeTwinkle()
	// the rhythm's two hands too: made at the first clap, each held
	// up the game at that moment
	clap()
	clave()
	// the hearts of the game, full and lost, in both themes: painted the
	// first time they are shown, each held up the game at that moment
	sugars := []sugarKey{{c: colWrong, filled: true, heart: true}}
	for _, night := range []bool{false, true} {
		sugars = append(sugars,
			sugarKey{c: colWrong, heart: true, night: night},
			// the star on the staff after a right answer, and the
			// empty one (Sak 199)
			sugarKey{c: colStar, star: true, night: night})
	}
	sugars = append(sugars,
		sugarKey{c: colStar, filled: true, star: true},
		// the balls of the answers, right and wrong
		sugarKey{c: colRight, filled: true},
		sugarKey{c: colWrong, filled: true})
	// they are worked out side by side, each on a thread of its own
	// (bakedLater): wait here, under the loading picture, till all are
	for ready := false; !ready; {
		ready = true
		for _, k := range sugars {
			if sugarTexture(k).ID == 0 {
				ready = false
			}
		}
		if !ready && !threads.Own {
			runLater() // one thread: they are made here
		} else if !ready {
			time.Sleep(5 * time.Millisecond)
		}
	}
	g.warm() // shaders and the like, so none is made in mid-game
	unpackVoice()
	g.intro.loading(1)
	g.scheduleReminder()
	return g
}

func (g *Game) Close() {
	g.player.Close()
}

// device names where an answer was given, so the logs from the Mac and the
// phone can be told apart when they are read together.
func device() string {
	if touch {
		return "telefon"
	}
	return "mac"
}

func midis(tones []tone) []int {
	out := make([]int, len(tones))
	for i, t := range tones {
		out[i] = t.midi
	}
	return out
}

// playKey sounds the piano key p semitones above middle c.
func (g *Game) playKey(p int) { g.player.Play(g.pianoLow() + p) }

// pianoTap plays a key of the piano. In the bonus round the key is the
// answer and counts at once, like a played note: any key of the hidden
// tone's name is right, in whatever octave (pianoRight).
func (g *Game) pianoTap(p int, now float64) {
	if !g.piano.sounded[p] {
		g.playKey(p)
	}
	g.strike(p)
	if g.kind == kindDegree && len(g.q.tones) > 0 && !g.answered && g.mode != modeListen {
		// a degree is answered on the piano too: the key of its name
		if c := g.degreeKey(p); c >= 0 {
			g.answer(c)
		}
		return
	}
	if len(g.q.tones) == 0 || !g.answered || g.bonus.state != bonusPending {
		return
	}
	b := &g.bonus
	b.key = p + 1
	b.typed = pitchName(p % 12)
	if g.pianoRight(p) {
		b.typed = b.names[0]
	}
	g.sendBonus(now)
}

// pianoRight reports whether key p is the hidden tone. The bonus asks for
// its name, so any key of that name is right, in whatever octave: the
// one it sounded in may not be on the keys, and the name is the same.
func (g *Game) pianoRight(p int) bool {
	return (g.pianoLow()+p)%12 == g.hiddenTone().midi%12
}

// PreviewBonus opens free practice with the first question answered right, so
// the bonus question shows. For checking the layout without playing.
func (g *Game) PreviewBonus() {
	g.startLesson(-1, 0)
	g.unlockAt = 0
	g.answer(g.q.choice)
}

// PreviewWrongKey plays a wrong key in the bonus round.
func (g *Game) PreviewWrongKey() {
	g.pianoTap((g.hiddenTone().midi+1)%12, rl.GetTime())
	g.bonus.namedAt = rl.GetTime() - 1 // as when he has said the name
}

// PreviewProgram opens the lesson list of the first program.
func (g *Game) PreviewProgram() {
	g.program, g.group = 0, 0
	g.screen = screenProgram
	// one lesson passed and one not, so both marks show (not saved)
	id := g.programs[0].ID
	g.progress.Best[lessonKey(id, 0)] = 90
	g.progress.Best[lessonKey(id, 1)] = 60
}

// testHook lets a build give a test what it needs (internal/game/answerkey_js.go)
var testHook func(g *Game)

func (g *Game) Run() {
	if testHook != nil {
		testHook(g)
	}
	if g.intro != nil {
		g.intro.loaded = true
	}
	// sound due or playing: the web page draws every frame (loop_js.go)
	busy = func() bool {
		now := rl.GetTime()
		return len(g.schedule) > 0 || g.voice.until > now ||
			g.listenAt > now
	}
	loop(func() {
		frameBegins() // the freeze watch (freezewatch.go)
		FitScreen()
		part("stickers")
		storePuffs() // stickers kept the same, onto textures
		if g.intro != nil && g.intro.closed(rl.GetTime()) {
			g.intro.frame() // the loading picture still covers the game
			return
		}
		if g.screen == screenExercise {
			// the phone may have turned, the window been resized: the
			// answers are laid out again for the screen as it is now
			part("piano")
			g.buttons = g.choiceButtons()
			g.renderPiano()
		}
		part("update")
		g.Update()
		part("draw")
		g.Draw()
		partsDone()
	})
}

// startLesson begins lesson number n of program p (p = -1 is free practice).
func (g *Game) startLesson(p, n int) {
	if g.rhythmAt(p) {
		g.startRhythm(p, n, false) // a screen of its own (rhythm.go)
		return
	}
	if g.stepAt(p) {
		g.startStep(p, n) // the tone ladder (wholehalfsteps.go)
		return
	}
	if p >= 0 && g.programs[p].KeySigs {
		g.startKeySig(p, n) // faste forteikn (keysignatures.go)
		return
	}
	g.program, g.lessonNo = p, n
	// the answer of a lesson before is not this lesson's: laid out
	// with it, a lesson with fewer choices fell over
	g.answered, g.chosen = false, -1
	g.mode = modeLesson
	g.editing = false
	if p < 0 {
		g.mode = modeFree
	}
	g.blitz = blitz{}
	if p < 0 {
		// free practice: of the open page's kind
		g.kind = g.groups[g.group].Kind
		g.lesson = freePractice(g.kind, g.groups[g.group].Circle)
	} else {
		g.lesson = g.programs[p].Lessons[n]
		g.kind = g.programs[p].Kind
	}
	g.style = g.lesson.Style
	g.enabled = make([]bool, len(g.lesson.Choices))
	for i := range g.enabled {
		g.enabled[i] = true
	}
	g.buttons = g.choiceButtons()
	g.asked, g.right, g.total, g.streak = 0, 0, 0, 0
	g.results = nil
	g.startRun()
	g.screen = screenExercise
	g.newQuestion()
}

// startReview begins a session with the cards that FSRS says are due.
func (g *Game) startReview() {
	g.mode = modeReview
	g.blitz = blitz{}
	g.program, g.lessonNo = -1, 0
	g.asked, g.right, g.total, g.streak = 0, 0, 0, 0
	g.results = nil
	// one session is a handful of cards, so it has an end in sight
	g.reviewTotal = min(g.cards.dueCount(time.Now()), reviewSize)
	g.startRun()
	g.screen = screenExercise
	g.nextReview()
}

// nextReview asks the card that has been due the longest. The choices are
// all shapes of that kind met so far.
func (g *Game) nextReview() {
	id, ok := g.cards.nextDue(time.Now())
	if len(g.results) >= g.reviewTotal {
		ok = false // the session is done; the rest wait for the next
	}
	if !ok {
		g.scheduleReminder() // done: the reminder for the next time
		g.player.Stop()
		g.schedule = g.schedule[:0]
		g.endRun(screenReviewDone)
		return
	}
	if st, bars, isRhythm := parseRhythmCard(id); isRhythm {
		g.askRhythmCard(id, st, bars) // on the rhythm screen
		return
	}
	c, _ := parseCard(id)
	shapeIndex := c.shape
	g.kind, g.style, g.reviewBass = c.kind, c.style, c.bass
	g.reviewCircle = c.circle
	g.screen = screenExercise // after a rhythm card too
	g.lesson = Lesson{Title: "Gjentaking", Keys: true, Style: c.style,
		Choices: g.cards.known(c.kind, c.bass, c.circle)}
	g.enabled = make([]bool, len(g.lesson.Choices))
	for i := range g.enabled {
		g.enabled[i] = true
	}
	g.buttons = g.choiceButtons()
	for i, s := range g.lesson.Choices {
		if s == shapeIndex {
			g.ask(i)
		}
	}
}

func (g *Game) shapeOf(choice int) shape {
	return shapes[g.kind][g.lesson.Choices[choice]]
}

// newQuestion picks a random enabled choice and a random natural root.
func (g *Game) newQuestion() {
	if g.mode == modeBlitz {
		g.style = blitzStyle(g.blitz.level, g.asked)
		g.blitz.bass = blitzBass(g.blitz.level)
	}
	on := 0
	for _, e := range g.enabled {
		if e {
			on++
		}
	}
	var pool []int
	for i, e := range g.enabled {
		// with enough choices, do not ask the same thing twice in a row
		if e && (on < 4 || g.asked == 0 || i != g.q.choice) {
			pool = append(pool, i)
		}
	}
	if g.mode == modeBlitz {
		// a random root from the first question on, as everywhere else. C
		// is only for the example of a new interval (blitz.go, «Nytt: …»),
		// never for the questions: that was what was meant, and C all
		// through the ladder made the root C nearly every time (Sak 30,
		// 2026-12-10)
		g.askOn(g.pickWeighted(pool), -1)
		return
	}
	g.ask(pool[rand.Intn(len(pool))])
}

// tonesOf spells a shape on a root. simple is false if it needs double accidentals.
func tonesOf(sh shape, root int) (tones []tone, simple bool) {
	rootMidi := naturalMidi(root)
	tones = []tone{{diatonic: root, midi: rootMidi}}
	simple = true
	for i := range sh.steps {
		d := root + sh.steps[i]
		m := rootMidi + sh.semis[i]
		diff := m - naturalMidi(d)
		if diff < -1 || diff > 1 {
			simple = false
		}
		tones = append(tones, tone{diatonic: d, midi: m, accidental: accidentalNames[diff]})
	}
	return
}

// tonesFromTop spells a shape down from its top tone, lowest first, as
// tonesOf does up from its root.
func tonesFromTop(sh shape, top tone) []tone {
	n := len(sh.steps)
	if n == 0 {
		return []tone{top}
	}
	ds, ms := sh.steps[n-1], sh.semis[n-1]
	rootD, rootM := top.diatonic-ds, top.midi-ms
	tones := []tone{{diatonic: rootD, midi: rootM,
		accidental: accidentalNames[rootM-naturalMidi(rootD)]}}
	for i := range sh.steps {
		d, m := rootD+sh.steps[i], rootM+sh.semis[i]
		tones = append(tones, tone{diatonic: d, midi: m,
			accidental: accidentalNames[m-naturalMidi(d)]})
	}
	tones[n] = top // the very tone heard
	return tones
}

// invert raises the lowest k tones of a chord an octave: its k-th
// inversion, still lowest first. Should it then reach too high, the whole
// comes down an octave.
func invert(tones []tone, k int) []tone {
	out := append([]tone{}, tones[k:]...)
	for _, t := range tones[:k] {
		t.diatonic += 7
		t.midi += 12
		out = append(out, t)
	}
	if out[len(out)-1].midi > 84 {
		for i := range out {
			out[i].diatonic -= 7
			out[i].midi -= 12
		}
	}
	return out
}

// shapeTones are the tones of the lesson's choice c on this question's root
// and in its inversion: what the answer given would have sounded like.
func (g *Game) shapeTones(c int) []tone {
	if g.kind == kindDegree {
		return g.degreeTones(c, g.q.root)
	}
	if g.style == styleDown && g.q.inv == 0 && len(g.q.tones) > 0 {
		// falling: from the same first tone, the top (Sak 178)
		return tonesFromTop(g.shapeOf(c), g.q.tones[len(g.q.tones)-1])
	}
	t, _ := tonesOf(g.shapeOf(c), g.q.root)
	if g.q.inv > 0 {
		t = invert(t, g.q.inv)
		// on the same octave as the question's own
		if d := g.q.tones[0].midi - t[0].midi; d >= 12 || d <= -12 {
			for i := range t {
				t[i].midi += d / 12 * 12
				t[i].diatonic += d / 12 * 7
			}
		}
	}
	return t
}

// ask builds and plays a question for the given choice on a random natural root.
func (g *Game) ask(choice int) {
	g.askOn(choice, -1)
}

// askOn does the same on a given root (diatonic step); -1 picks one at random.
func (g *Game) askOn(choice, root int) {
	sh := g.shapeOf(choice)
	inverted := g.kind == kindChord && g.lesson.Inverted
	// first, second (or with a seventh third) inversion, never root position
	inversion := func(tones []tone) int { return 1 + rand.Intn(len(tones)-1) }
	var tones, played []tone
	inv := 0
	if g.kind == kindDegree {
		tones = g.askDegree(choice)
		played = tones
	} else if root >= 0 {
		tones, _ = tonesOf(sh, root)
		played = tones
		if inverted {
			inv = inversion(tones)
			played = invert(tones, inv)
		}
	} else {
		// Try roots until the spelling needs no double accidentals. Upright
		// on the phone the roots are the white keys of the shown octave.
		// A tone that falls off the keys is fine: its key is lit lighter
		// above and darker below (piano3d.go), and the answer does not ask
		// for the octave. Holding every shape on the keys made the root C
		// for every wide interval upright (Sak 30, 2026-12-10).
		first, span := 28-g.shift(), rootSpan[g.kind]
		if touch && portrait() {
			lo, _ := g.pianoRange()
			first, span = (lo/12-1)*7, 7 // the white keys of the shown octave
		}
		if g.mode == modeBlitz && g.blitz.level >= blitzWideFrom {
			// the game: the whole staff, and two ledger lines
			// under and over it (Sak 176)
			first, span = blitzRoots(sh, g.shift())
		}
		for try := 0; try < 80 && tones == nil; try++ {
			t, simple := tonesOf(sh, first+rand.Intn(span))
			if !simple {
				continue
			}
			tones, played = t, t
			if inverted {
				inv = inversion(t)
				played = invert(t, inv)
			}
		}
		if tones == nil { // no simple spelling at all: the first root
			tones, _ = tonesOf(sh, first)
			played = tones
		}
	}

	g.q = question{choice: choice, tones: played, root: tones[0].diatonic, inv: inv}
	g.answered = false
	g.minorKey = false
	g.asked++
	g.replays = 0
	g.bonus = bonus{}
	g.juice.advanceAt = 0
	g.cancelTimed() // names still to come from the last comparison belong to it
	g.blitz.timedOut = false
	g.maybeGold()
	// the tones never sound under the voice: what he has yet to say (the
	// new level and its words) is said first, then a breath, then the tones
	g.askedAt = rl.GetTime()
	if ahead := g.voiceAhead(); ahead > 0 {
		g.askedAt += ahead + 0.3
	}
	g.unlockAt = g.askedAt + g.duration(tones) + answerPause
	g.player.Stop()
	g.schedule = g.schedule[:0]
	g.compare = nil
	if g.silent() {
		// nothing sounds: the notes are read, answered at once, and
		// the shape plays only as the fasit, once answered
		g.unlockAt = g.askedAt
	} else {
		g.queueQuestion(g.askedAt)
	}
}

// inOrder returns tones in the order they are played and written.
func (g *Game) inOrder(tones []tone) []tone {
	if g.style != styleDown {
		return tones
	}
	n := len(tones)
	out := make([]tone, n)
	for i, t := range tones {
		out[n-1-i] = t
	}
	return out
}

func (g *Game) order() []tone { return g.inOrder(g.q.tones) }

// duration is the time from the first to the last tone of a shape.
func (g *Game) duration(tones []tone) float64 {
	if g.signs() && !g.answered {
		return 0 // read: nothing sounds before the answer
	}
	if g.circle() {
		return circleLen // two cadences
	}
	if g.kind == kindDegree {
		return cadenceLen // the cadence, then the tone
	}
	if g.style == styleTogether {
		return 0
	}
	return float64(len(tones)-1) * toneGap[g.kind]
}

// queue schedules the tones of a shape to start at the given time.
func (g *Game) queue(tones []tone, at float64) {
	// ready every tone first, and count the time from when they are ready
	for _, t := range tones {
		g.player.Load(t.midi)
	}
	// a short lead, so the first tone is not cut while the sound
	// stream wakes up
	at = max(at, rl.GetTime()+0.15)
	for i, t := range g.inOrder(tones) {
		when := at
		if g.style != styleTogether {
			when += float64(i) * toneGap[g.kind]
		}
		g.schedule = append(g.schedule, event{at: when, midi: t.midi})
	}
}

func (g *Game) play() {
	g.player.Stop()
	g.schedule = g.schedule[:0]
	g.compare = nil
	g.queueQuestion(rl.GetTime())
}

// startCompare plays the right shape, then the one that was answered, then
// the right one again, all on the same root, so the difference can be heard.
func (g *Game) startCompare() {
	if g.kind == kindDegree {
		g.compareDegree()
		return
	}
	right := g.q.tones
	wrong := g.shapeTones(g.chosen)
	rightName, wrongName := g.shapeOf(g.q.choice).name, g.shapeOf(g.chosen).name

	g.player.Stop()
	g.schedule = g.schedule[:0]
	g.cancelTimed()                  // the names of an earlier comparison would come out of step
	g.piano.litUntil = [24]float64{} // no gold left from an earlier one
	// the difference begins once he has said «Høyr skilnaden» (queued just before)
	t1 := rl.GetTime() + max(0.8, g.voiceAhead()+0.2)
	// each shape is given its time to ring, and its name its time to be
	// said: a chord's or a scale's name, said whole as it starts, is longer
	// than the chord, and the next must not come over it
	span := func(tones []tone, name string) float64 {
		return max(g.duration(tones)+ringTime, g.sayLength(name)+0.4)
	}
	t2 := t1 + span(right, rightName)
	t3 := t2 + span(wrong, wrongName)
	g.queue(right, t1)
	g.queue(wrong, t2)
	g.queue(right, t3)
	g.compare = []segment{{t1, "rett: " + rightName}, {t2, "du svara: " + wrongName}, {t3, "rett: " + rightName}}
	g.compareEnd = t3 + span(right, rightName)
	// each name flashes on the stave as it is played: the right one green, yours red
	g.nameAsPlayed(rightName, right, t1, colRight, false)
	g.nameAsPlayed(wrongName, wrong, t2, colWrong, false)
	// and the right one again, named again, falling at the end, as one says
	// what is so
	g.nameAsPlayed(rightName, right, t3, colRight, true)
	// and when it has rung out, as long as between the shapes: you heard
	// it, didn't you
	g.speak("Ikkje sant?", sayStyle{color: colInk, size: 36, down: 60, at: g.compareEnd})
}

// sayLength is how long the voice takes to say a shape's name whole, as
// nameAsPlayed says a chord's or a scale's; 0 for a name said a word to a
// tone with its tones, or not recorded.
func (g *Game) sayLength(name string) float64 {
	if g.kind == kindInterval && g.style != styleTogether {
		return 0
	}
	if g.progress.VoiceOff {
		return 0
	}
	if c := g.voiceSound(tr(name), 0); c != nil {
		return c.Length
	}
	return 0
}

// nameAsPlayed flashes a shape's name as it starts at the given time, and
// says it. An interval played one tone after the other is said a word to a
// tone, each word as its tone sounds: «store» on the first, «tærs» on the
// second, the beat of each word on the strike of its key. Else the name is
// said whole as it starts.
//
// falling says it as a statement: the last word falling, recorded so
// (fallWord).
func (g *Game) nameAsPlayed(name string, tones []tone, at float64, color rl.Color, falling bool) {
	words := strings.Fields(tr(name))
	if g.kind != kindInterval || g.style == styleTogether || len(words) > len(tones) {
		g.speak(name, sayStyle{color: color, size: 40, down: 60, at: at})
		return
	}
	g.speak(name, sayStyle{color: color, size: 40, down: 60, at: at, mute: true})
	// each word starts so its stressed vowel falls on the strike of its key:
	// a word whose vowel comes late starts before its tone
	played := g.inOrder(tones)
	now := rl.GetTime()
	for j, w := range words {
		if falling {
			// recorded so: the last word falling (fallWord)
			w = fallWord(w, j, len(words))
		}
		t := at + float64(j)*toneGap[g.kind]
		if s := g.voiceSound(tr(w), 0); s != nil {
			t += g.player.Onset(played[j].midi) - s.Onset
		}
		g.speak(w, sayStyle{at: max(t, now), noText: true})
	}
}

// segmentEnd is when the part of the comparison sounding at t ends: where
// the next begins, or the comparison's end.
func (g *Game) segmentEnd(t float64) float64 {
	for _, s := range g.compare {
		if s.at > t+0.01 {
			return s.at
		}
	}
	return g.compareEnd
}

// toneDown is how long the ghost player holds a tone struck at at: its
// shape ends at the comparison's next shape, at the next in «Lytt», or a
// little after the last tone; a tone with another after it in the shape
// comes up as that one is struck (a scale, a broken chord), tones struck
// together are held together till the shape ends.
func (g *Game) toneDown(at, last float64) float64 {
	var shapeEnd float64
	switch {
	case g.compare != nil:
		shapeEnd = g.segmentEnd(at)
	case g.mode == modeListen:
		shapeEnd = g.listenAt
	default:
		shapeEnd = last + ghostHold
	}
	down := shapeEnd - 0.15
	for _, t := range g.nextAt {
		if t > at+0.01 && t < shapeEnd && t-0.04 < down {
			down = t - 0.04
		}
	}
	return down
}

// ghostHold is how long the last tone of a shape is held down, out of the
// comparison and «Lytt».
const ghostHold = 0.8

// startListen opens a lesson for listening only: its shapes are played in
// turn on one root, each with its name, then again on a new root.
func (g *Game) startListen(p, n int) {
	if g.rhythmAt(p) {
		g.startRhythm(p, n, true) // heard and shown, nothing asked
		return
	}
	g.startLesson(p, n)
	g.mode, g.paused = modeListen, false
	g.showShape(0, -1)
}

// showShape plays and names one shape of the lesson without asking anything.
func (g *Game) showShape(choice, root int) {
	g.piano.litUntil = [24]float64{} // the last shape's keys come up
	g.askOn(choice, root)
	g.answered = true
	g.chosen = choice
	// its name flashes on the stave and is said as it plays, a word to a
	// tone, as in the comparison after a wrong answer
	g.nameAsPlayed(g.shapeOf(choice).name, g.q.tones, g.askedAt, colRight, false)
	g.listenAt = rl.GetTime() + g.duration(g.q.tones) + ringTime + 0.4
}

// nextShape moves on to the next shape, and to a new root after the last one.
func (g *Game) nextShape() {
	next := g.q.choice + 1
	if next >= len(g.lesson.Choices) {
		g.showShape(0, -1)
		return
	}
	g.showShape(next, g.q.tones[0].diatonic)
}

func (g *Game) answer(choice int) {
	if g.answered || choice < 0 || choice >= len(g.enabled) || !g.enabled[choice] {
		return
	}
	if rl.GetTime() < g.unlockAt {
		return // no answering before the tones have sounded
	}
	g.answered = true
	g.chosen = choice
	g.total++
	g.results = append(g.results, choice == g.q.choice)
	now := rl.GetTime()
	if g.mode == modeBlitz {
		// when the interval comes back in this run (spacing.go);
		// before blitzRight, which asks ARTS if the level is learnt
		thought := max(0, now-g.askedAt-g.duration(g.q.tones))
		g.blitz.spaceAfter(g.lesson.Choices[g.q.choice],
			choice == g.q.choice, thought, g.total)
	}
	if choice == g.q.choice {
		g.right++
		g.streak++
		g.board.bestRun = max(g.board.bestRun, g.streak)
		g.onRight(choice, now)
		g.countRight(now)
	} else {
		g.onWrong(g.streak, now, "Feil!")
		g.streak = 0
		if g.mode == modeBlitz {
			g.blitzWrong(now)
		}
	}
	if g.mode == modeBlitz {
		g.tune(choice == g.q.choice, g.lesson.Choices[g.q.choice],
			g.lesson.Choices[choice])
	}
	g.record()
	if choice != g.q.choice && !(g.mode == modeBlitz && g.blitz.lives <= 0) {
		// a wrong answer waits for Neste: that is when the difference is
		// listened to, as long as it takes (as asked, 2026-12-07); with it
		// off in the settings, only when asked for (Spel av att)
		// read intervals sound alike: there is no difference to hear, the
		// staff shows it (your notes in red by the right ones)
		if !g.progress.CompareOff && !g.lesson.written() {
			g.startCompare()
		}
	} else if g.kind == kindInterval && !g.shown() ||
		g.kind == kindChord && g.q.inv > 0 {
		g.bonus = bonus{state: bonusPending, names: noteNames(g.hiddenTone()), started: now, until: now + bonusSeconds*g.pace()}
		if g.kind == kindChord {
			// of a chord the root is asked, not a tone left out: so it says
			g.flashWords("Grunntonen?", sayStyle{color: colStar, size: 32, down: -60}, now)
		}
	}
	if g.silent() && choice == g.q.choice {
		// right: the fasit sounds, after it was read. A wrong answer
		// plays the difference instead (startCompare, above).
		g.player.Stop()
		g.schedule = g.schedule[:0]
		g.queue(g.q.tones, now+0.15)
	}
}

// missed reports whether a wrong answer was given to this question, so the
// difference is what is listened to.
func (g *Game) missed() bool {
	return g.answered && g.mode != modeListen && g.chosen >= 0 && g.chosen != g.q.choice
}

// hiddenTone is the tone the bonus asks for: of an interval the one not
// written before the answer; of an inverted chord its root, which is not
// the lowest, written tone.
func (g *Game) hiddenTone() tone {
	if g.kind == kindChord {
		for _, t := range g.q.tones {
			if t.diatonic%7 == g.q.root%7 {
				return t
			}
		}
	}
	if g.style == styleDown {
		return g.q.tones[0]
	}
	return g.q.tones[1]
}

// revealed reports whether all the tones may be written on the staff.
func (g *Game) revealed() bool {
	return g.answered && g.bonus.state != bonusPending
}

// updateBonus reads the letters typed for the name of the hidden tone, and
// ends the round as soon as they make a complete name. Letters that cannot
// lead to any note name are not taken.
func (g *Game) updateBonus(now float64) {
	b := &g.bonus
	var typed []rune
	for c := rl.GetCharPressed(); c != 0; c = rl.GetCharPressed() {
		typed = append(typed, rune(c))
	}
	for _, c := range typed {
		r := unicode.ToLower(c)
		if isNamePrefix(b.typed + string(r)) {
			b.typed += string(r)
			b.last = now
			keyHeard = true // a letter of a note name: taken
		}
	}
	if keyHit(rl.KeyBackspace) && b.typed != "" {
		b.typed = b.typed[:len(b.typed)-1]
		b.last = now
	}
	if b.typed == "" {
		return
	}
	// Like a played note: the right name counts the moment it is typed,
	// and a letter that leads away from it is wrong at once.
	onWay := false
	for _, n := range b.names {
		if n == b.typed {
			g.sendBonus(b.last)
			return
		}
		if strings.HasPrefix(n, b.typed) {
			onWay = true
		}
	}
	if !onWay {
		g.sendBonus(b.last)
	}
}

// sendBonus ends the round with what has been typed at the given time,
// and writes it to the log.
func (g *Game) sendBonus(now float64) {
	b := &g.bonus
	hidden := g.hiddenTone()
	input, played := "tastatur", 0
	if b.key > 0 {
		input, played = "piano", g.pianoLow()+b.key-1
	}
	b.endedAt = rl.GetTime()
	b.state = bonusWrong
	if b.typed == "" {
		b.state = bonusSkipped
	}
	for _, name := range b.names {
		if b.typed == name {
			b.state = bonusSlow
			if now <= b.until {
				b.state = bonusWon
				g.juice.starWon = true
				g.progress.addStar()
			}
		}
	}
	g.onBonus(b.state, rl.GetTime())
	g.cards.logBonus(bonusRecord{
		Time:   time.Now(),
		Shape:  g.lesson.Choices[g.q.choice],
		Style:  int(g.style),
		Root:   g.q.tones[0].diatonic,
		Tone:   b.names[0],
		Typed:  b.typed,
		Result: bonusResults[b.state],
		Millis: int((now - b.started) * 1000),
		Device: device(),
		Input:  input,
		Midi:   hidden.midi,
		Played: played,
	})
}

// record writes the answer to the log and, in a repetition session,
// grades the card: wrong is Again, right is Good, and right after
// listening again or thinking for long is Hard.
func (g *Game) record() {
	correct := g.chosen == g.q.choice
	thinking := rl.GetTime() - g.askedAt - g.duration(g.q.tones)
	if thinking < 0 {
		thinking = 0
	}
	source := "leksjon"
	if g.mode == modeReview {
		source = "repetisjon"
	} else if g.mode == modeBlitz {
		source = "spel"
	} else if g.mode == modeFree {
		source = "fri"
	}
	played := g.lesson.Choices[g.q.choice]
	right := 0
	if correct {
		right = 1
	}
	funnel.Mark("answer", right) // where players stop (funnel.go)
	if g.mode != modeListen {
		g.countMastery(g.kind, played, g.bass(), correct)
	}
	g.cards.log(answerRecord{
		Time:    time.Now(),
		Kind:    int(g.kind),
		Shape:   played,
		Chosen:  g.lesson.Choices[g.chosen],
		Style:   int(g.style),
		Root:    g.q.tones[0].diatonic,
		Millis:  int(thinking * 1000),
		Replays: g.replays,
		Source:  source,
		Device:  device(),
		Midi:    midis(g.q.tones),
	})

	if g.mode != modeReview {
		for i, s := range g.lesson.Choices {
			if g.kind == kindInterval && s >= heard {
				continue // not told apart by ear
			}
			if g.enabled[i] {
				met := card{g.kind, s, g.style, g.bass(),
					g.circle()}
				g.cards.introduce(met)
			}
		}
		return
	}
	rating := fsrs.Good
	switch {
	case !correct:
		rating = fsrs.Again
	case g.replays > 0 || thinking > 10:
		rating = fsrs.Hard
	}
	answered := card{g.kind, played, g.style, g.bass(), g.circle()}
	g.nextDue = g.cards.review(answered.id(), rating)
}

// answerShape answers with a shape index, if that shape is among the choices.
func (g *Game) answerShape(shapeIndex int) {
	for i, s := range g.lesson.Choices {
		if s == shapeIndex {
			g.answer(i)
		}
	}
}

func (g *Game) toggle(choice int) {
	if g.mode != modeFree {
		return
	}
	if g.enabled[choice] {
		on := 0
		for _, e := range g.enabled {
			if e {
				on++
			}
		}
		if on <= 2 || (!g.answered && choice == g.q.choice) {
			return // keep at least two, and never remove the one being asked
		}
	}
	g.enabled[choice] = !g.enabled[choice]
}

func (g *Game) lastQuestion() bool {
	return g.lesson.Questions > 0 && g.asked >= g.lesson.Questions
}

func (g *Game) percent() int {
	if g.total == 0 {
		return 0
	}
	return g.right * 100 / g.total
}

func (g *Game) next() {
	if g.mode == modeBlitz {
		g.blitzNext()
		return
	}
	if g.mode == modeReview {
		g.nextReview()
		return
	}
	if !g.lastQuestion() {
		g.newQuestion()
		return
	}
	g.player.Stop()
	g.schedule = g.schedule[:0]
	g.progress.record(g.programs[g.program].ID, g.lessonNo, g.percent())
	g.scheduleReminder()   // the lesson may have brought new cards
	g.endRun(screenResult) // «Leksjonen er greidd.» is said on the board, once it has counted
}

func (g *Game) leave() {
	g.hush()
	g.scheduleReminder() // the cards may have moved
	g.player.Stop()
	g.schedule = g.schedule[:0]
	if g.program < 0 && (g.mode != modeFree || g.homeGroup >= 0) {
		// free practice from a group's home goes back to it
		g.screen = screenHome
	} else {
		g.screen = screenProgram
	}
}

func (g *Game) hasNextLesson() bool {
	return g.program >= 0 && g.lessonNo+1 < len(g.programs[g.program].Lessons) && g.lessonOpen(g.program, g.lessonNo+1)
}

// lessonOpen reports whether lesson n of program p may be played: the
// first always, every later one once the one before it is passed, so the
// hard lessons wait until the easier ones are learnt.
func (g *core) lessonOpen(p, n int) bool {
	if n == 0 || p < 0 {
		return true
	}
	best, tried := g.progress.best(g.programs[p].ID, n-1)
	return tried && best >= PassPercent
}

// digitKeys maps a digit key to the interval it names: the index of the
// minor (vesle) and of the major (store) or perfect interval.
var digitKeys = []struct {
	key             int32
	minorKey, store int
}{
	{rl.KeyTwo, v2, s2},
	{rl.KeyThree, v3, s3},
	{rl.KeyFour, r4, r4},
	{rl.KeyFive, r5, r5},
	{rl.KeySix, v6, s6},
	{rl.KeySeven, v7, s7},
	{rl.KeyEight, r8, r8},
}

var numberKeys = []int32{rl.KeyOne, rl.KeyTwo, rl.KeyThree, rl.KeyFour, rl.KeyFive, rl.KeySix, rl.KeySeven, rl.KeyEight, rl.KeyNine, rl.KeyZero}

// onPiano is true while the finger is on a key of the piano, which lies
// over the edges of the buttons: there the key gets the tap, not the button.
var onPiano bool

// Taps gives every finger that came down since the last frame, in window
// pixels. The Android build sets it, so no tap is lost however quick.
var Taps func() []rl.Vector2

// frameTaps are this frame's taps on the canvas.
var frameTaps []rl.Vector2

// lastTap is where the last finger came down that the game took, and
// lastTapAt when: a button shows pressed by the same taps that press it.
// tapsFrom is when taps are taken again: those before it are dropped, so a
// tap meant for the last question neither presses nor lights a board's
// button.
var (
	lastTap   rl.Vector2
	lastTapAt float64
	tapsFrom  float64
)

// onPianoAt reports whether a point is on a key of the piano and not on a
// control button; set while the exercise is shown.
var onPianoAt func(rl.Vector2) bool

// TapNow, set by the game, sounds the piano key under a finger the moment
// it comes down, in window pixels. The browser hands the finger over
// between frames (cmd/gehoer/main_web_touch.go); the next frame may be a sixtieth of
// a second away. That frame then takes the tap without sounding it again.
var TapNow func(rl.Vector2)

// Finger, set by the browser on a phone (cmd/gehoer/main_web_touch.go), is where the
// finger is, in window pixels, and whether it is down: as the page saw it
// last, not as raylib passes it on, which lagged a sliding finger.
var Finger func() (rl.Vector2, bool)

// SlideNow, set by the game, sounds the key a sliding finger has just
// come onto, the moment the browser says so, as TapNow does for a tap.
var SlideNow func(rl.Vector2)

// slideNow sounds the key under w if the finger was not on it already.
func (g *Game) slideNow(w rl.Vector2) {
	if onPianoAt == nil {
		return
	}
	scale, offset := viewScale()
	p := rl.NewVector2((w.X-offset.X)/scale, (w.Y-offset.Y)/scale)
	if !onPianoAt(p) {
		return
	}
	k := g.keyAt(p)
	if k < 0 || k == g.piano.slid {
		return
	}
	g.piano.slid = k
	if k != g.piano.held && !g.piano.sounded[k] {
		g.playKey(k)
		g.piano.sounded[k] = true // the next frame strikes it, silently
	}
}

func (g *Game) soundNow(w rl.Vector2) {
	if onPianoAt == nil {
		return // the last frame showed no piano
	}
	scale, offset := viewScale()
	p := rl.NewVector2((w.X-offset.X)/scale, (w.Y-offset.Y)/scale)
	if !onPianoAt(p) {
		return
	}
	k := g.keyAt(p)
	g.playKey(k)
	g.piano.sounded[k] = true
}

func readTaps() {
	frameTaps = frameTaps[:0]
	if Taps == nil {
		return
	}
	scale, offset := viewScale()
	now := rl.GetTime()
	taps := Taps()
	if now < tapsFrom {
		return
	}
	for _, p := range taps {
		frameTaps = append(frameTaps, rl.NewVector2((p.X-offset.X)/scale, (p.Y-offset.Y)/scale))
	}
	if len(frameTaps) > 0 {
		releasedAt = now // a quick tap lights its button too
		lastTap, lastTapAt = frameTaps[len(frameTaps)-1], now
	}
}

func pressed(b button) bool {
	if pressedAt(b) {
		thwock() // every button sounds as it goes down
		return true
	}
	return false
}

// pressedAt reports whether b is pressed this frame, without a sound.
func pressedAt(b button) bool {
	if Taps != nil {
		for _, p := range frameTaps {
			if rl.CheckCollisionPointRec(p, b.rect) && (onPianoAt == nil || !onPianoAt(p)) {
				return true
			}
		}
		return false
	}
	if onPiano {
		return false
	}
	return rl.IsMouseButtonPressed(rl.MouseButtonLeft) && !ctrlDown() && rl.CheckCollisionPointRec(mousePos(), b.rect)
}

// clickFrom is where the mouse button last went down (Update).
var clickFrom rl.Vector2

// clicked is a press that leads to another screen: a card, a row, the
// way back. On the Mac it is taken when the mouse button is let go
// over the thing it went down on, so the thing is seen pressed first
// (Sak 177). With a finger it is a press as any other.
func clicked(b button) bool {
	if touch || Taps != nil {
		return pressed(b)
	}
	if pressedAt(b) {
		thwock() // it sounds as it goes down
	}
	left := rl.MouseButtonLeft
	if onPiano || ctrlDown() || !rl.IsMouseButtonReleased(left) {
		return false
	}
	return rl.CheckCollisionPointRec(clickFrom, b.rect) &&
		rl.CheckCollisionPointRec(mousePos(), b.rect)
}

// rightClick is a click with the right button, or, as on a Mac, with the
// left one while Ctrl is held.
func rightClick() bool {
	if RightClicks != nil {
		return frameRight
	}
	return rl.IsMouseButtonPressed(rl.MouseButtonRight) ||
		rl.IsMouseButtonPressed(rl.MouseButtonLeft) && ctrlDown()
}

// RightClicks, set in the browser, tells how many right clicks (or clicks
// with Ctrl) the page has had since it was last asked: Safari does not
// hand raylib the right button, but the page hears it go down
// (web/index.js). frameRight is whether this frame had one.
var (
	RightClicks func() int
	frameRight  bool
)

func ctrlDown() bool { return rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl) }

func enter() bool {
	return keyHit(rl.KeyEnter) || keyHit(rl.KeyKpEnter)
}

// ReviewAsked tells whether gjentaking was asked for from outside the game
// since it was last asked: the reminder's notification tapped. The Android
// build sets it.
var ReviewAsked = func() bool { return false }

func (g *Game) Update() {
	thwocked = false  // a new frame: the next press may sound
	defer keyThwock() // a key down sounds: thwock if taken, else Basso
	readBack()
	defer g.offerBack()
	if ReviewAsked() && !(g.screen == screenExercise && g.mode == modeReview) {
		// straight to gjentaking, from wherever the game stood; one going
		// on already is left to go on
		g.hush()
		g.player.Stop()
		g.schedule = g.schedule[:0]
		if g.reviewReady() {
			g.startReview()
		} else {
			g.screen = screenHome // nothing due after all: the home screen says when
		}
	}
	g.player.Update()
	g.updateVoice(rl.GetTime())
	readTaps()
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		clickFrom = mousePos() // for clicked
	}
	g.updateScroll()
	frameRight = RightClicks != nil && RightClicks() > 0
	onPianoAt = nil
	pages[g.screen].update(g) // the screen's own part (screens.go)
	g.markFunnel()            // where the player has come (funnel.go)
}

// pianoTakes reports whether a tap at p goes to a key of the piano: it
// lies on a key and not on a control button.
func (g *Game) pianoTakes(p rl.Vector2) bool {
	r, n, m := g.controlButtons()
	onControl := rl.CheckCollisionPointRec(p, r.rect) || rl.CheckCollisionPointRec(p, n.rect) ||
		(m.label != "" && rl.CheckCollisionPointRec(p, m.rect))
	return !onControl && g.keyAt(p) >= 0
}

// skipOn stops what sounds and goes on to the next question at once.
func (g *Game) skipOn() {
	// what he had yet to say of this question («Høyr skilnaden», its name)
	// is left unsaid: it goes with the notes, as its text does
	g.cancelTimed()
	g.hush()
	g.player.Stop()
	g.schedule = g.schedule[:0]
	g.compare = nil
	g.fadeFlashes(rl.GetTime()) // what was said of this question goes with its notes
	g.next()
}

func (g *Game) updateExercise() {
	now := rl.GetTime()
	last := 0.0 // the last tone still to come, for the end of the shape
	for _, ev := range g.schedule {
		last = max(last, ev.at)
	}
	g.nextAt = g.nextAt[:0]
	for _, ev := range g.schedule {
		g.nextAt = append(g.nextAt, ev.at)
	}
	rest := g.schedule[:0]
	for _, ev := range g.schedule {
		// handed to the sound a little ahead, to start on its own clock
		// at its moment (sound.Ahead); the key lights at the moment itself
		if !ev.sent && now >= ev.at-sound.Ahead {
			g.player.PlayIn(ev.midi, ev.at-now)
			ev.sent = true
		}
		if now >= ev.at {
			if g.ghostPlays() || ev.show {
				g.piano.openNext, g.piano.lowNext = ev.show, ev.low
				down := g.toneDown(ev.at, last)
				if ev.show {
					down = g.heldOver(ev, down)
				}
				g.light(ev.midi, down)
				g.piano.openNext, g.piano.lowNext = false, false
			}
		} else {
			rest = append(rest, ev)
		}
	}
	g.schedule = rest

	if g.backPressed() {
		g.leave()
		return
	}

	{
		// The control buttons win over the piano where the model runs
		// over their edges. (On the Mac the piano can be clicked too.)
		// only a finger or button that is down plays the piano or is kept
		// from the buttons by it: the ray into the model is cast only then
		pt := mousePos()
		down := rl.IsMouseButtonDown(rl.MouseButtonLeft)
		if Finger != nil { // a phone in the browser: the page's finger
			w, d := Finger()
			s, o := viewScale()
			pt = rl.NewVector2((w.X-o.X)/s, (w.Y-o.Y)/s)
			down = d
		}
		onPiano = down && g.pianoTakes(pt)
		onPianoAt = g.pianoTakes
		defer func() { onPiano = false }()
		// a key sounds whenever it goes down: on the tap, and when the
		// finger slides onto it; the drawing shows the same held key
		held := -1
		if onPiano {
			held = g.keyAt(pt)
		}
		if held >= 0 && (held != g.piano.held || rl.IsMouseButtonPressed(rl.MouseButtonLeft)) {
			g.pianoTap(held, now)
		}
		g.piano.held = held
		g.piano.slid = held // slideNow sounds only a key after this
		g.piano.sounded = [24]bool{}
	}

	if g.mode == modeListen {
		replay, next, _ := g.controlButtons()
		for i, b := range g.buttons {
			if pressed(b) {
				g.showShape(i, g.q.tones[0].diatonic)
			}
		}
		if keyHit(rl.KeySpace) || pressed(replay) {
			g.paused = !g.paused
			g.listenAt = now + 0.2
		}
		if enter() || pressed(next) || (!g.paused && now >= g.listenAt) {
			g.nextShape()
		}
		return
	}

	// in the game, a question left too long counts as wrong
	if d := g.deadline(); d > 0 && now > d && g.bonus.state != bonusPending {
		g.timeOut(now)
	}

	// the bonus round ends by itself when its time is out
	if g.bonus.state == bonusPending && now > g.bonus.until {
		g.sendBonus(now)
	}

	// an answer goes on by itself after a moment, like the next piece coming
	// in: a right one at once, a wrong one once the difference is heard.
	// Not while he is still saying, or writing, what goes with it: the
	// words, their text and the notes go together
	if g.answered && g.juice.advanceAt > 0 && now >= g.juice.advanceAt && g.bonus.state != bonusPending &&
		now >= g.flashesWritten() && !g.voiceBusy(now) && len(g.voice.timed) == 0 {
		g.skipOn()
		return
	}

	// A bonus round that started this frame waits until the next one, so the
	// key that gave the answer is not read as the first letter of the name.
	bonusRound := g.bonus.state == bonusPending
	if bonusRound {
		g.updateBonus(now)
	}

	if g.mode == modeFree && pressed(g.editButton()) {
		g.editing = !g.editing
	}
	for i, b := range g.buttons {
		// a button that cannot be pressed stays silent, as drawButton
		live := g.editing || (!g.answered && now >= g.unlockAt &&
			g.enabled[i])
		if live && pressed(b) {
			if g.editing {
				g.toggle(i)
			} else {
				g.answer(i)
			}
		}
		if rightClick() && rl.CheckCollisionPointRec(mousePos(), b.rect) {
			g.toggle(i)
		}
	}

	if !g.answered {
		if g.kind == kindInterval {
			// Keys follow the interval names: 6 is stor sekst,
			// V then 6 is vesle sekst, T is tritonus.
			if keyHit(rl.KeyV) {
				g.minorKey = !g.minorKey
			}
			if keyHit(rl.KeyS) {
				g.minorKey = false
			}
			if keyHit(rl.KeyT) {
				g.answerShape(tt)
			}
			for _, d := range digitKeys {
				if keyHit(d.key) {
					if g.minorKey {
						g.answerShape(d.minorKey)
					} else {
						g.answerShape(d.store)
					}
					g.minorKey = false
				}
			}
		} else if g.kind == kindDegree {
			// the number of the degree: 1 the tonic, 5 the dominant
			for d, k := range numberKeys[:7] {
				if keyHit(k) {
					g.answerShape(d)
				}
			}
			// or the letter of its note: a major key has each letter once,
			// so the letter alone tells the degree (b is h, flat, as in f major)
			for i, k := range letterKeys {
				if keyHit(k) {
					g.answerLetter(i)
				}
			}
			if keyHit(rl.KeyB) {
				g.answerLetter(6)
			}
		} else {
			for i, k := range numberKeys {
				if keyHit(k) {
					g.answer(i)
				}
			}
		}
	}

	replay, next, mode := g.controlButtons()
	replayAsked := keyHit(rl.KeySpace) || pressed(replay)
	if replayAsked && g.silent() && !g.answered {
		replayAsked = false // nothing sounds before the answer
	}
	if replayAsked {
		if !g.answered {
			g.replays++
		}
		g.juice.advanceAt = 0 // listening again: stay on this question
		switch {
		case g.missed() && !g.lesson.written():
			g.startCompare() // the difference again, as often asked
		case g.answered && g.circle():
			// the two cadences again, the key named after them
			g.play()
			g.cancelTimed()
			at := rl.GetTime() + 0.15 + circleLen + chordGap
			g.nameCircle(at, colRight)
		case g.answered && g.kind == kindDegree:
			// once answered, the tone goes home again, named
			g.player.Stop()
			g.schedule = g.schedule[:0]
			g.cancelTimed()
			g.wayNotes = nil
			g.resolveDegree(g.q.tones[1], rl.GetTime()+0.15, colRight)
		case g.answered && g.q.choice >= 0:
			// once answered, it is named as it plays, a word to a tone
			g.play()
			g.cancelTimed()
			g.nameAsPlayed(g.shapeOf(g.q.choice).name, g.q.tones, rl.GetTime()+0.15, colRight, false)
		default:
			g.play()
		}
	}
	if bonusRound {
		// Neste skips the bonus and goes on at once: one press, never two
		if g.bonus.state == bonusPending && (enter() || pressed(next)) {
			g.sendBonus(now)
			g.skipOn()
		}
		return
	}
	// Neste works at once, also while the comparison after a wrong answer
	// is still playing: that stops it
	if g.answered && (enter() || pressed(next)) {
		g.skipOn()
		return
	}
	if g.mode == modeFree && (keyHit(rl.KeyM) || pressed(mode)) {
		g.style = (g.style + 1) % styleCount
		g.asked--
		g.newQuestion()
	}
}

// fallWord is the key of word j of n as said in a statement: the words as
// ever, the last one falling, settled, «rein oktàv!» («fall2 oktav»), in a
// recording of its own at his usual pitch.
func fallWord(w string, j, n int) string {
	if j == n-1 {
		return "fall2 " + w
	}
	return w
}
