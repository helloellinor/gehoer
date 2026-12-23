package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/quiz"
)

// PreviewProgram opens the lesson list of the first program.
func (g *Game) PreviewProgram() {
	g.program, g.Group = 0, 0
	g.lessonListPage.Preview(g.program)
	g.Screen = commons.ScreenProgram
}

// setKind says what kind of question is asked from now on, and finds what
// is so for it (quiz.Traits). It is done once, as a lesson, a card or a
// run begins; while the question stands, everything only reads g.traits.
func (g *Game) setKind(a quiz.Asked) {
	g.kind = a.Kind
	g.traits = g.kinds.For(a).Traits()
}

// setLessonKind sets the kind lesson n of program p asks; p = -1 is free
// practice, of the open page's kind.
func (g *Game) setLessonKind(p, n int) {
	if p < 0 {
		group := &g.Groups[g.Group]
		g.setKind(quiz.Asked{Kind: group.Kind, Circle: group.Circle})
		return
	}
	prog := &g.Programs[p]
	g.setKind(quiz.Asked{Kind: prog.Kind, Circle: prog.Circle,
		SignatureRead: prog.Signs[n], Silent: prog.Silent})
}

// startLesson begins lesson number n of program p (p = -1 is free practice).
func (g *Game) startLesson(p, n int) {
	if g.rhythmAt(p) {
		g.startRhythm(p, n, false) // a screen of its own (rhythm.go)
		return
	}
	if g.stepAt(p) {
		g.startStep(p, n) // the tone ladder (ownpages.go)
		return
	}
	if p >= 0 && g.Programs[p].KeySigs {
		g.startKeySig(p, n) // faste forteikn (ownpages.go)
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
	g.setLessonKind(p, n)
	if p < 0 {
		g.lesson = drill.FreePractice(g.kind, g.Groups[g.Group].Circle)
	} else {
		g.lesson = g.Programs[p].Lessons[n]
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
	g.Screen = commons.ScreenExercise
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
	g.reviewTotal = min(g.Cards.DueCount(drill.Now()), reviewSize)
	g.startRun()
	g.Screen = commons.ScreenExercise
	if g.weeklyTestDue() {
		g.startWeeklyTest() // once a week, before the cards
		return
	}
	g.nextReview()
}

// nextReview asks the card that has been due the longest. The choices are
// all shapes of that kind met so far.
func (g *Game) nextReview() {
	id, ok := g.Cards.NextDue(drill.Now())
	if len(g.results) >= g.reviewTotal {
		ok = false // the session is done; the rest wait for the next
	}
	if !ok {
		g.scheduleReminder() // done: the reminder for the next time
		g.Player.Stop()
		g.schedule = g.schedule[:0]
		g.endRun(commons.ScreenReviewDone)
		return
	}
	if rc, isRhythm := drill.ParseRhythmCard(id); isRhythm {
		g.askRhythmCard(id, rc) // on the rhythm screen
		return
	}
	c, _ := drill.ParseCard(id)
	shapeIndex := c.Shape
	g.setKind(quiz.Asked{Kind: c.Kind, Circle: c.Circle})
	g.style, g.reviewBass = c.Style, c.Bass
	g.Screen = commons.ScreenExercise // after a rhythm card too
	g.lesson = drill.Lesson{Title: "Gjentaking", Keys: true, Style: c.Style,
		Choices: g.Cards.Known(c.Kind, c.Bass, c.Circle)}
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
	g.piano.lights.Clear() // the last shape's keys come up
	g.askOn(choice, root)
	g.answered = true
	g.chosen = choice
	// its name flashes on the stave and is said as it plays, a word to a
	// tone, as in the comparison after a wrong answer; a degree's is that
	// of its note in the key drawn, for the shape's own is its note in C
	if g.kind == drill.KindDegree {
		g.sayDegree(g.askedAt, look.Right)
	} else {
		g.nameAsPlayed(g.shapeOf(choice).Name, g.q.tones, g.askedAt,
			look.Right, false)
	}
	g.listenAt = look.Seconds() + g.duration(g.q.tones) + ringTime + 0.4
}

// nextShape moves on to the next shape, and to a new root after the last one.
func (g *Game) nextShape() {
	next := g.q.choice + 1
	if next >= len(g.lesson.Choices) {
		g.showShape(0, -1)
		return
	}
	g.showShape(next, g.q.tones[0].Diatonic)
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
	if g.weeklyTest.running {
		return // no question of the test is passed over
	}
	if g.mode == modeReview {
		g.nextReview()
		return
	}
	if !g.lastQuestion() {
		g.newQuestion()
		return
	}
	g.Player.Stop()
	g.schedule = g.schedule[:0]
	g.Progress.Record(g.Programs[g.program].ID, g.lessonNo, g.percent())
	g.scheduleReminder() // the lesson may have brought new cards
	// «Leksjonen er greidd.» is said on the board, once it has counted
	g.endRun(commons.ScreenResult)
}

func (g *Game) leave() {
	g.Voice.Hush()
	g.scheduleReminder() // the cards may have moved
	g.Player.Stop()
	g.schedule = g.schedule[:0]
	if g.program < 0 && (g.mode != modeFree || g.HomeGroup >= 0) {
		// free practice from a group's home goes back to it
		g.Screen = commons.ScreenHome
	} else {
		g.Screen = commons.ScreenProgram
	}
}

func (g *Game) hasNextLesson() bool {
	return g.program >= 0 &&
		g.lessonNo+1 < len(g.Programs[g.program].Lessons) &&
		g.LessonOpen(g.program, g.lessonNo+1)
}

// reviewReady reports whether any card is due, or Vekeprøve, so
// repetition can start.
func (g *core) reviewReady() bool {
	return g.Cards.DueCount(drill.Now()) > 0 || g.weeklyTestDue()
}

// PreviewReview opens a gjentaking session with two cards answered.
func (g *Game) PreviewReview() {
	// this week's Vekeprøve taken: the cards, not the test
	g.Progress.WeeklyTests = []drill.WeeklyTest{{Day: drill.Today()}}
	g.startReview()
	g.unlockAt = 0
	g.answer(g.q.choice)
	g.next()
	g.unlockAt = 0
	g.answer((g.q.choice + 1) % len(g.lesson.Choices))
}

// PreviewReviewDone plays the session to its end, mostly right, and shows
// its score board once it has counted.
func (g *Game) PreviewReviewDone() {
	g.Progress.WeeklyTests = []drill.WeeklyTest{{Day: drill.Today()}}
	g.startReview()
	for i := 0; g.Screen == commons.ScreenExercise; i++ {
		g.unlockAt = 0
		c := g.q.choice
		if i == 3 {
			c = (c + 1) % len(g.lesson.Choices)
		}
		g.answer(c)
		g.next()
	}
	g.board.Skip(3)
}
