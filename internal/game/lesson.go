package game

import (
	"fmt"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/effects"
	"gehoer/internal/look"
	"gehoer/internal/praise"
	"gehoer/internal/quiz"
	"gehoer/internal/run"
	"gehoer/internal/scoreboard"
)

// setKind says what kind of question is asked from now on, and finds what
// is so for it (quiz.Traits). It is done once, as a lesson, a card or a
// run begins; while the question stands, everything only reads g.traits.
func (qn *question) setKind(a quiz.Asked) {
	qn.kind = a.Kind
	qn.asks = qn.kinds.For(a)
	qn.traits = qn.asks.Traits()
}

// openLesson makes lesson n of program p the one open; p = -1 is none.
// Every start goes through it, so the question has the program's clef.
func (g *Game) openLesson(p, n int) {
	g.program, g.lessonNo = p, n
	g.programBass = p >= 0 && g.Programs[p].Bass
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

// beginRun begins a run in mode m, of lesson n of program p (-1: of none).
// Every run on the question's screen begins here, and nothing of the one
// before is left: its count, its score, its last answer. What is this
// run's own is set after it.
func (g *Game) beginRun(m mode, p, n int) {
	g.openLesson(p, n)
	g.mode = m
	g.tally = tally{}
	// the answer of a run before is not this one's: laid out with it, a
	// lesson with fewer choices fell over
	g.answered, g.chosen = false, -1
	g.blitz = run.Blitz{}
	// a Vekeprøve left half way is not taken: it waits for the next
	// gjentaking, and nothing else is answered as it
	g.weeklyTest = run.WeeklyTest{}
	// the pencil of free practice is out: lit, it would take every press
	// on an answer
	g.editing = false
	key := g.scoreKey()
	g.juice = juice{Run: praise.Run{Best: g.Progress.Scores[key]},
		key: key, xpStart: g.Progress.XP}
	g.stage = effects.Stage{}
	g.Screen = commons.ScreenExercise
}

// setLesson makes l the lesson asked from: in its style, with every choice
// switched on, and a button for each. The kind of question is set before
// it (setKind), since the buttons are named by it.
func (g *Game) setLesson(l drill.Lesson) {
	g.lesson, g.style = l, l.Style
	g.enabled = make([]bool, len(l.Choices))
	for i := range g.enabled {
		g.enabled[i] = true
	}
	g.buttons = g.choiceButtons()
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
	if p < 0 {
		g.beginRun(modeFree, p, n)
		g.setLessonKind(p, n)
		g.setLesson(drill.FreePractice(g.kind,
			g.Groups[g.Group].Circle))
	} else {
		g.beginRun(modeLesson, p, n)
		g.setLessonKind(p, n)
		g.setLesson(g.Programs[p].Lessons[n])
	}
	g.newQuestion()
}

// reviewSize is the most cards one gjentaking session takes.
const reviewSize = 15

// sessionSize is how many questions this lesson or session has.
func (g *Game) sessionSize() int {
	if g.mode == modeReview {
		return g.reviewTotal
	}
	return g.lesson.Questions
}

// startReview begins a session with the cards that FSRS says are due.
func (g *Game) startReview() {
	g.beginRun(modeReview, -1, 0)
	// one session is a handful of cards, so it has an end in sight
	g.reviewTotal = min(g.Cards.DueCount(drill.Now()), reviewSize)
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
		g.StopTones()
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
	g.reviewBass = c.Bass
	g.Screen = commons.ScreenExercise // after a rhythm card too
	g.setLesson(drill.Lesson{Title: "Gjentaking", Keys: true,
		Style:   c.Style,
		Choices: g.Cards.Known(c.Kind, c.Bass, c.Circle)})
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
	// tone, as in the comparison after a wrong answer. It is the name on
	// its button, which follows the key drawn
	g.nameAsPlayed(g.choiceLabel(g.host(), choice), g.q.Tones, g.askedAt,
		look.Right, false)
	g.listenAt = look.Seconds() + g.duration(g.q.Tones) +
		quiz.RingTime + 0.4
}

// nextShape moves on to the next shape, and to a new root after the last one.
func (g *Game) nextShape() {
	next := g.q.Choice + 1
	if next >= len(g.lesson.Choices) {
		g.showShape(0, -1)
		return
	}
	g.showShape(next, g.q.Tones[0].Diatonic)
}

func (g *Game) lastQuestion() bool {
	return g.lesson.Questions > 0 && g.asked >= g.lesson.Questions
}

// count counts an answer.
func (t *tally) count(right bool) {
	t.total++
	t.results = append(t.results, right)
	if right {
		t.right++
	}
}

// percent is how many of the answers were right, of a hundred.
func (t *tally) percent() int {
	if t.total == 0 {
		return 0
	}
	return t.right * 100 / t.total
}

func (g *Game) next() {
	if g.mode == modeBlitz {
		g.blitzNext()
		return
	}
	if g.weeklyTest.Running {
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
	g.StopTones()
	g.Progress.Record(g.Programs[g.program].ID, g.lessonNo, g.percent())
	g.scheduleReminder() // the lesson may have brought new cards
	// «Leksjonen er greidd.» is said on the board, once it has counted
	g.endRun(commons.ScreenResult)
}

func (g *Game) leave() {
	g.Voice.Hush()
	g.scheduleReminder() // the cards may have moved
	g.StopTones()
	if g.program < 0 && (g.mode != modeFree || g.HomeGroup >= 0) {
		// free practice from a group's home goes back to it
		g.Screen = commons.ScreenHome
	} else {
		g.Screen = commons.ScreenProgram
	}
}

// reviewing reports whether gjentaking stands on the question's screen.
func (g *Game) reviewing() bool {
	return g.Screen == commons.ScreenExercise && g.mode == modeReview
}

// leaveCircle forgets that the question before lay on the circle of
// fifths, or was read. Rhythm is no kind of the question screen, so the
// kind asked last stays, plain, and circle() does not answer for a
// screen that has gone.
func (qn *question) leaveCircle() {
	qn.setKind(quiz.Asked{Kind: qn.kind})
}

// rhythmCardDone counts a rhythm card answered in gjentaking, and goes on
// to the next card.
func (g *Game) rhythmCardDone(right bool) {
	g.asked++
	g.count(right)
	g.nextReview()
}

// result is the run that has just ended, for the board on screen s.
func (g *Game) result(s commons.Screen) scoreboard.Result {
	r := scoreboard.Result{
		Run:       g.juice.Run,
		XPStart:   g.juice.xpStart,
		Right:     g.right,
		Total:     g.total,
		Percent:   g.percent(),
		Answers:   g.results,
		Questions: g.sessionSize(),
		BestCombo: g.juice.bestCombo,
		HasNext:   g.hasNextLesson(),
	}
	if s == commons.ScreenResult {
		r.Heading = fmt.Sprintf("%s %d: %s",
			g.Programs[g.program].Title, g.lessonNo+1,
			g.lesson.Title)
	}
	if t := &g.weeklyTest; t.Done {
		r.Test = &scoreboard.Test{Asked: t.Shapes, Chosen: t.Chosen,
			Last: t.Last, HadLast: t.HadLast}
	}
	if s == commons.ScreenGameOver {
		r.Game = scoreboard.Game{Level: g.blitz.Level + 1,
			Right: g.blitz.Rights, Fresh: g.blitz.Fresh}
		if best := g.Progress.BestLevel; best > 0 {
			r.Game.Collected = run.BlitzChoices(best - 1)
		}
	}
	return r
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
