// Package game is the ear training application: a menu of learning
// programs, and the exercise that plays tones and checks the answer.
package game

import (
	"math/rand"
	"os"
	"strings"
	"time"
	"unicode"

	"gehoer/engraver"
	"gehoer/localization"
	"gehoer/musicfont"
	"gehoer/renderer"
	"gehoer/settings"
	"gehoer/sound"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The canvas is ScreenHeight tall. ScreenWidth is 1200 on the Mac and wider
// on a wide phone screen, so the layout uses the whole screen (see FitScreen).
var ScreenWidth float32 = 1200

// ScreenHeight is 800, and taller when a phone is held upright.
var ScreenHeight float32 = 800

const (
	bigScoreSize = 110 // text size of the score on the result screen
)

// seconds between tones played one after the other, per kind
var toneGap = [...]float64{0.75, 0.45, 0.36}

// number of different natural roots a question may start on (from middle C), per kind
var rootSpan = [...]int{7, 6, 5}

type screen int

const (
	screenHome screen = iota
	screenProgram
	screenExercise
	screenResult
	screenReviewDone
	screenStats
)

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

var accidentalNames = map[int]string{-2: "doubleflat", -1: "flat", 1: "sharp", 2: "doublesharp"}

type tone struct {
	diatonic   int
	midi       int
	accidental string
}

type question struct {
	choice int    // position in lesson.Choices
	tones  []tone // root first, ascending
}

// segment is one part of the comparison played after a wrong answer.
type segment struct {
	at   float64
	text string
}

const (
	answerPause = 0.3 // seconds after the last tone before an answer is accepted
	ringTime    = 1.5 // seconds a shape is left to ring before the next one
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
}

const (
	bonusNone = iota
	bonusPending
	bonusWon     // right and in time: a star
	bonusSlow    // right, but too late for a star
	bonusWrong   // a wrong name was sent
	bonusSkipped // sent empty

	bonusSeconds = 5.0
)

var bonusResults = [...]string{bonusWon: "stjerne", bonusSlow: "sein", bonusWrong: "feil", bonusSkipped: "hoppa"}

var letterNames = [...]string{"c", "d", "e", "f", "g", "a", "h"}

// noteNames gives the Norwegian names of a tone: ciss, ess, b and so on.
func noteNames(t tone) []string {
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
// mapped to the usual spelling of that tone.
var allNoteNames = func() map[string]string {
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
}()

// isNamePrefix reports whether typed is the start of some note name.
func isNamePrefix(typed string) bool {
	for n := range allNoteNames {
		if strings.HasPrefix(n, typed) {
			return true
		}
	}
	return false
}

type event struct {
	at   float64
	midi int
}

type Game struct {
	piano    piano3D // the 3D piano on a phone
	engraver *engraver.Engraver
	renderer renderer.Renderer
	buffer   *renderer.CommandBuffer
	player   *sound.Player
	textFont rl.Font
	bigFont  rl.Font // digits only, for the large score on the result screen
	loc      *localization.Localization

	programs []Program
	progress *progress
	screen   screen
	program  int // index into programs, -1 = free practice
	lessonNo int

	lesson  Lesson
	kind    kind
	style   style
	enabled []bool // per choice; only free practice can switch choices off
	buttons []button

	q        question
	answered bool
	chosen   int
	vesle    bool // V is pressed, so the next digit means the minor interval
	schedule []event

	asked, right, total, streak int

	cards   *cardStore
	review  bool       // the exercise is a spaced repetition session
	nextDue time.Time  // when the card just answered comes back
	replays int        // times the current question was played again
	askedAt float64    // when the current question started
	stats   statistics // shown on the statistics screen

	unlockAt float64 // answers are refused until the tones have sounded

	// after a wrong answer the right and the chosen shape are played in turn
	compare    []segment
	compareEnd float64
	headTitle, headSub string // the header text as last drawn, for the feedback board beside it

	bonus bonus

	// listening mode: no questions, the shapes of a lesson are played and named
	listen   bool
	paused   bool
	listenAt float64 // when the next shape starts
}

func New() *Game {
	rl.SetExitKey(0) // Esc goes back instead of quitting

	g := &Game{
		renderer: renderer.NewRaylibRenderer(),
		buffer:   renderer.NewCommandBuffer(),
		loc:      localization.NewNynorskLocalization("C", "dur"),
		progress: loadProgress(),
	}
	buildShapes(g.loc)
	g.cards = loadCards()
	g.programs = buildPrograms()

	font, err := musicfont.LoadMusicFont("external/smufl", "assets/fonts/Leland/leland_metadata.json", "assets/fonts/Leland/Leland.otf", settings.MusicFontSizePx)
	if err != nil {
		panic("Failed to load music font: " + err.Error())
	}
	g.engraver = engraver.NewEngraver(font)

	g.textFont = rl.GetFontDefault()
	g.bigFont = g.textFont
	if _, err := os.Stat(settings.TextFontPath); err == nil {
		runes := make([]rune, 0, 230)
		for r := rune(32); r < 256; r++ {
			runes = append(runes, r)
		}
		runes = append(runes, '–')
		if f := rl.LoadFontEx(settings.TextFontPath, 64, runes, int32(len(runes))); f.Texture.ID != 0 {
			rl.SetTextureFilter(f.Texture, rl.FilterBilinear)
			g.textFont = f
		}
		measureText = g.textWidth
		// The text font atlas is 64 px, which blurs when drawn much larger.
		digits := []rune("0123456789%")
		if f := rl.LoadFontEx(settings.TextFontPath, bigScoreSize*2, digits, int32(len(digits))); f.Texture.ID != 0 {
			rl.SetTextureFilter(f.Texture, rl.FilterBilinear)
			g.bigFont = f
		}
	}

	g.player = sound.NewPlayer()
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

// tapped is the piano key tapped this frame, or -1.
func (g *Game) tapped() int {
	if !rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		return -1
	}
	return g.keyAt(mousePos())
}

// playKey sounds the piano key p semitones above middle c.
func (g *Game) playKey(p int) { g.player.Play(pianoLow + p) }

// pianoTap plays a key of the piano. In the bonus round the key is the
// answer and counts at once, like a played note. When the hidden tone is
// on the piano, only its own key in its own octave is right; when it lies
// above or below the keys shown, the key of the same name is.
func (g *Game) pianoTap(p int, now float64) {
	g.playKey(p)
	g.strike(p)
	if len(g.q.tones) == 0 || !g.answered || g.bonus.state != bonusPending {
		return
	}
	b := &g.bonus
	b.key = p + 1
	b.typed = pitchNames[p%12]
	if g.pianoRight(p) {
		b.typed = b.names[0]
	}
	g.sendBonus(now)
}

// pianoRight reports whether key p is the hidden tone.
func (g *Game) pianoRight(p int) bool {
	hidden := g.hiddenTone().midi
	lo, hi := g.pianoRange()
	if hidden >= lo && hidden <= hi {
		return pianoLow+p == hidden
	}
	return p%12 == hidden%12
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
}

// PreviewProgram opens the lesson list of the first program.
func (g *Game) PreviewProgram() {
	g.program = 0
	g.screen = screenProgram
}

func (g *Game) Run() {
	for !rl.WindowShouldClose() {
		FitScreen()
		if touch && g.screen == screenExercise {
			g.buttons = g.choiceButtons() // the phone may have turned
			g.renderPiano()
		}
		g.Update()
		g.Draw()
	}
}

// startLesson begins lesson number n of program p (p = -1 is free practice).
func (g *Game) startLesson(p, n int) {
	g.program, g.lessonNo = p, n
	g.review, g.listen = false, false
	if p < 0 {
		g.lesson = freePractice()
		g.kind = kindInterval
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
	g.screen = screenExercise
	g.newQuestion()
}

func (g *Game) free() bool { return g.program < 0 && !g.review }

// startReview begins a session with the cards that FSRS says are due.
func (g *Game) startReview() {
	g.review, g.listen = true, false
	g.program, g.lessonNo = -1, 0
	g.asked, g.right, g.total, g.streak = 0, 0, 0, 0
	g.screen = screenExercise
	g.nextReview()
}

// nextReview asks the card that has been due the longest. The choices are
// all shapes of that kind met so far.
func (g *Game) nextReview() {
	id, ok := g.cards.nextDue(time.Now())
	if !ok {
		g.player.Stop()
		g.schedule = g.schedule[:0]
		g.screen = screenReviewDone
		return
	}
	k, shapeIndex, st, _ := parseCardID(id)
	g.kind, g.style = k, st
	g.lesson = Lesson{Title: "Repetisjon", Choices: g.cards.known(k), Style: st}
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

// ask builds and plays a question for the given choice on a random natural root.
func (g *Game) ask(choice int) {
	g.askOn(choice, -1)
}

// askOn does the same on a given root (diatonic step); -1 picks one at random.
func (g *Game) askOn(choice, root int) {
	sh := g.shapeOf(choice)
	var tones []tone
	if root >= 0 {
		tones, _ = tonesOf(sh, root)
	} else {
		// Try roots until the spelling needs no double accidentals.
		for try := 0; try < 60; try++ {
			var simple bool
			tones, simple = tonesOf(sh, 28+rand.Intn(rootSpan[g.kind]))
			if simple {
				break
			}
		}
	}

	g.q = question{choice: choice, tones: tones}
	g.answered = false
	g.vesle = false
	g.asked++
	g.replays = 0
	g.bonus = bonus{}
	g.askedAt = rl.GetTime()
	g.unlockAt = g.askedAt + g.duration(tones) + answerPause
	g.play()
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
	g.queue(g.q.tones, rl.GetTime())
}

// startCompare plays the right shape, then the one that was answered, then
// the right one again, all on the same root, so the difference can be heard.
func (g *Game) startCompare() {
	right := g.q.tones
	wrong, _ := tonesOf(g.shapeOf(g.chosen), right[0].diatonic)
	rightName, wrongName := g.shapeOf(g.q.choice).name, g.shapeOf(g.chosen).name

	g.player.Stop()
	g.schedule = g.schedule[:0]
	t1 := rl.GetTime() + 0.8
	t2 := t1 + g.duration(right) + ringTime
	t3 := t2 + g.duration(wrong) + ringTime
	g.queue(right, t1)
	g.queue(wrong, t2)
	g.queue(right, t3)
	g.compare = []segment{{t1, "rett: " + rightName}, {t2, "du svara: " + wrongName}, {t3, "rett: " + rightName}}
	g.compareEnd = t3 + g.duration(right) + ringTime
}

// comparing reports whether the comparison after a wrong answer is still sounding.
func (g *Game) comparing() bool {
	return g.compare != nil && rl.GetTime() < g.compareEnd
}

// startListen opens a lesson for listening only: its shapes are played in
// turn on one root, each with its name, then again on a new root.
func (g *Game) startListen(p, n int) {
	g.startLesson(p, n)
	g.listen, g.paused = true, false
	g.showShape(0, -1)
}

// showShape plays and names one shape of the lesson without asking anything.
func (g *Game) showShape(choice, root int) {
	g.askOn(choice, root)
	g.answered = true
	g.chosen = choice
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
	if choice == g.q.choice {
		g.right++
		g.streak++
	} else {
		g.streak = 0
	}
	g.record()
	if choice != g.q.choice {
		g.startCompare()
	} else if g.kind == kindInterval {
		now := rl.GetTime()
		g.bonus = bonus{state: bonusPending, names: noteNames(g.hiddenTone()), started: now, until: now + bonusSeconds}
	}
}

// hiddenTone is the tone of an interval that is not written before the answer.
func (g *Game) hiddenTone() tone {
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
		}
	}
	if rl.IsKeyPressed(rl.KeyBackspace) && b.typed != "" {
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
		input, played = "piano", pianoLow+b.key-1
	}
	b.state = bonusWrong
	if b.typed == "" {
		b.state = bonusSkipped
	}
	for _, name := range b.names {
		if b.typed == name {
			b.state = bonusSlow
			if now <= b.until {
				b.state = bonusWon
				g.progress.addStar()
			}
		}
	}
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
	if g.review {
		source = "repetisjon"
	} else if g.free() {
		source = "fri"
	}
	played := g.lesson.Choices[g.q.choice]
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

	if !g.review {
		for i, s := range g.lesson.Choices {
			if g.enabled[i] {
				g.cards.introduce(g.kind, s, g.style)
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
	g.nextDue = g.cards.review(cardID(g.kind, played, g.style), rating)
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
	if !g.free() {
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
	if g.review {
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
	g.screen = screenResult
}

func (g *Game) leave() {
	g.player.Stop()
	g.schedule = g.schedule[:0]
	if g.program < 0 {
		g.screen = screenHome
	} else {
		g.screen = screenProgram
	}
}

func (g *Game) hasNextLesson() bool {
	return g.program >= 0 && g.lessonNo+1 < len(g.programs[g.program].Lessons)
}

// digitKeys maps a digit key to the interval it names: the index of the
// minor (vesle) and of the major (store) or perfect interval.
var digitKeys = []struct {
	key          int32
	vesle, store int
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

func pressed(b button) bool {
	if onPiano {
		return false
	}
	return rl.IsMouseButtonPressed(rl.MouseButtonLeft) && rl.CheckCollisionPointRec(mousePos(), b.rect)
}

func enter() bool {
	return rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter)
}

func (g *Game) Update() {
	switch g.screen {
	case screenHome:
		if pressed(g.langButton()) {
			g.toggleLang()
			break
		}
		for i, b := range g.homeCards() {
			if pressed(b) {
				switch i - len(g.programs) {
				case 0:
					g.startLesson(-1, 0)
				case 1:
					g.startReview()
				case 2:
					g.stats = g.cards.statistics()
					g.screen = screenStats
				default:
					g.program = i
					g.screen = screenProgram
				}
				return
			}
		}
	case screenProgram:
		if escape() || pressed(backButton) {
			g.screen = screenHome
			return
		}
		for i, b := range g.lessonRows() {
			if pressed(listenButton(b)) {
				g.startListen(g.program, i)
				return
			}
			if pressed(b) {
				g.startLesson(g.program, i)
				return
			}
		}
	case screenExercise:
		g.updateExercise()
	case screenReviewDone, screenStats:
		if escape() || enter() || pressed(backButton) {
			g.screen = screenHome
		}
	case screenResult:
		again, nextLesson, back := resultButtons()
		switch {
		case escape() || pressed(back):
			g.screen = screenHome
		case rl.IsKeyPressed(rl.KeySpace) || pressed(again):
			g.startLesson(g.program, g.lessonNo)
		case g.hasNextLesson() && (enter() || pressed(nextLesson)):
			g.startLesson(g.program, g.lessonNo+1)
		}
	}
}

func (g *Game) updateExercise() {
	now := rl.GetTime()
	rest := g.schedule[:0]
	for _, ev := range g.schedule {
		if now >= ev.at {
			g.player.Play(ev.midi)
		} else {
			rest = append(rest, ev)
		}
	}
	g.schedule = rest

	if escape() || pressed(backButton) {
		g.leave()
		return
	}

	if touch {
		// The control buttons win over the piano where the model runs
		// over their edges.
		r, n, m := g.controlButtons()
		pt := mousePos()
		onControl := rl.CheckCollisionPointRec(pt, r.rect) || rl.CheckCollisionPointRec(pt, n.rect) ||
			(m.label != "" && rl.CheckCollisionPointRec(pt, m.rect))
		onPiano = !onControl && g.keyAt(pt) >= 0
		defer func() { onPiano = false }()
		if p := g.tapped(); p >= 0 && onPiano {
			g.pianoTap(p, now)
		}
	}

	if g.listen {
		replay, next, _ := g.controlButtons()
		for i, b := range g.buttons {
			if pressed(b) {
				g.showShape(i, g.q.tones[0].diatonic)
			}
		}
		if rl.IsKeyPressed(rl.KeySpace) || pressed(replay) {
			g.paused = !g.paused
			g.listenAt = now + 0.2
		}
		if enter() || pressed(next) || (!g.paused && now >= g.listenAt) {
			g.nextShape()
		}
		return
	}

	// A bonus round that started this frame waits until the next one, so the
	// key that gave the answer is not read as the first letter of the name.
	bonusRound := g.bonus.state == bonusPending
	if bonusRound {
		g.updateBonus(now)
	}

	for i, b := range g.buttons {
		if pressed(b) {
			g.answer(i)
		}
		if rl.IsMouseButtonPressed(rl.MouseButtonRight) && rl.CheckCollisionPointRec(mousePos(), b.rect) {
			g.toggle(i)
		}
	}

	if !g.answered {
		if g.kind == kindInterval {
			// Keys follow the interval names: 6 is store sekst,
			// V then 6 is vesle sekst, T is tritonus.
			if rl.IsKeyPressed(rl.KeyV) {
				g.vesle = !g.vesle
			}
			if rl.IsKeyPressed(rl.KeyS) {
				g.vesle = false
			}
			if rl.IsKeyPressed(rl.KeyT) {
				g.answerShape(tt)
			}
			for _, d := range digitKeys {
				if rl.IsKeyPressed(d.key) {
					if g.vesle {
						g.answerShape(d.vesle)
					} else {
						g.answerShape(d.store)
					}
					g.vesle = false
				}
			}
		} else {
			for i, k := range numberKeys {
				if rl.IsKeyPressed(k) {
					g.answer(i)
				}
			}
		}
	}

	replay, next, mode := g.controlButtons()
	if rl.IsKeyPressed(rl.KeySpace) || pressed(replay) {
		if !g.answered {
			g.replays++
		}
		g.play()
	}
	if bonusRound {
		if g.bonus.state == bonusPending && (enter() || pressed(next)) {
			g.sendBonus(now)
		}
		return
	}
	// Neste works at once, also while the comparison after a wrong answer
	// is still playing: that stops it
	if g.answered && (enter() || pressed(next)) {
		g.player.Stop()
		g.schedule = g.schedule[:0]
		g.compare = nil
		g.next()
		return
	}
	if g.free() && (rl.IsKeyPressed(rl.KeyM) || pressed(mode)) {
		g.style = (g.style + 1) % styleCount
		g.asked--
		g.newQuestion()
	}
}
