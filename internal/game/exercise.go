package game

import (
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// digitKeys maps a digit key to the interval it names: the index of the
// minor (vesle) and of the major (store) or perfect interval.
var digitKeys = []struct {
	key          int32
	minor, major int
}{
	{rl.KeyTwo, drill.Min2, drill.Maj2},
	{rl.KeyThree, drill.Min3, drill.Maj3},
	{rl.KeyFour, drill.Perf4, drill.Perf4},
	{rl.KeyFive, drill.Perf5, drill.Perf5},
	{rl.KeySix, drill.Min6, drill.Maj6},
	{rl.KeySeven, drill.Min7, drill.Maj7},
	{rl.KeyEight, drill.Octave, drill.Octave},
}

var numberKeys = []int32{
	rl.KeyOne, rl.KeyTwo, rl.KeyThree, rl.KeyFour, rl.KeyFive,
	rl.KeySix, rl.KeySeven, rl.KeyEight, rl.KeyNine, rl.KeyZero,
}

func enter() bool {
	return keyHit(rl.KeyEnter) || keyHit(rl.KeyKpEnter)
}

// skipOn stops what sounds and goes on to the next question at once.
func (g *Game) skipOn() {
	// what he had yet to say of this question («Høyr skilnaden», its name)
	// is left unsaid: it goes with the notes, as its text does
	g.Voice.CancelTimed()
	g.Voice.Hush()
	g.Player.Stop()
	g.schedule = g.schedule[:0]
	g.compare = nil
	// what was said of this question goes with its notes
	g.stage.Fade(look.Seconds())
	g.next()
}

// soundSchedule hands the queued tones to the sound as their time
// comes, and lights their keys. Every screen that queues tones calls
// it once a frame: the exercise, and Vekeprøve's answers page.
func (g *Game) soundSchedule() {
	now := look.Seconds()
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
			g.Player.PlayIn(ev.midi, ev.at-now)
			ev.sent = true
		}
		if now >= ev.at {
			if g.ghostPlays() || ev.show {
				down := g.toneDown(ev.at, last)
				if ev.show {
					down = g.heldOver(ev, down)
				}
				g.light(ev, down)
			}
		} else {
			rest = append(rest, ev)
		}
	}
	g.schedule = rest
}

// updateExercise runs one frame of a question page: the exercise, Lytt
// (listen mode) and the game. Each concern has its own function below,
// called in this order, which is the order the frame depends on:
//
//  1. updatePiano: the finger or mouse on the piano. It goes first, so
//     control.OnPiano is known before any button is read.
//  2. updateListen: Lytt has no answers; it ends the frame.
//  3. timeMovesOn: the deadline, the bonus clock and the move to the
//     next question. Moving on ends the frame.
//  4. updateBonus (bonus.go): typing the name in a bonus round.
//  5. pressChoiceButtons: the answer buttons.
//  6. answerKeys: answers typed on the keyboard.
//  7. exerciseControls: replay, Neste and the mode button.
func (g *Game) updateExercise() {
	now := look.Seconds()
	g.soundSchedule()

	if g.backPressed() {
		g.leave()
		return
	}

	g.updatePiano(now)
	// cleared when the whole frame is done, not when updatePiano returns:
	// the buttons below must still see that the piano took the finger
	defer func() { control.OnPiano = false }()

	if g.mode == modeListen {
		g.updateListen(now)
		return
	}
	if g.timeMovesOn(now) {
		return // gone on to the next question
	}

	// A bonus round that started this frame waits until the next one, so the
	// key that gave the answer is not read as the first letter of the name.
	bonusRound := g.bonus.state == bonusPending
	if bonusRound {
		g.updateBonus(now)
	}

	g.pressChoiceButtons(now)
	if !g.answered {
		g.answerKeys()
	}
	g.exerciseControls(now, bonusRound)
}

// updatePiano reads the finger or mouse on the piano. It sets
// control.OnPiano (cleared again by updateExercise at the end of the
// frame) and sounds a key when it goes down.
func (g *Game) updatePiano(now float64) {
	// The control buttons win over the piano where the model runs
	// over their edges. (On the Mac the piano can be clicked too.)
	// only a finger or button that is down plays the piano or is kept
	// from the buttons by it: the ray into the model is cast only then
	pt := look.MousePos()
	down := rl.IsMouseButtonDown(rl.MouseButtonLeft)
	// a phone in the browser: the page's finger
	if platform.Finger != nil {
		w, d := platform.Finger()
		s, o := look.ViewScale()
		pt = rl.NewVector2((w.X-o.X)/s, (w.Y-o.Y)/s)
		down = d
	}
	control.OnPiano = down && g.pianoTakes(pt)
	control.OnPianoAt = g.pianoTakes
	// a key sounds whenever it goes down: on the tap, and when the
	// finger slides onto it; the drawing shows the same held key
	held := -1
	if control.OnPiano {
		held = g.keyAt(pt)
	}
	if held >= 0 && (held != g.piano.held ||
		rl.IsMouseButtonPressed(rl.MouseButtonLeft)) {
		g.pianoTap(held, now)
	}
	g.piano.held = held
	g.piano.slid = held // SlideNow sounds only a key after this
	g.piano.sounded = [24]bool{}
}

// updateListen runs Lytt, where nothing is asked: a choice button shows
// its shape, Space (or the replay button) pauses, and Neste or the
// clock goes on to the next shape.
func (g *Game) updateListen(now float64) {
	replay, next, _ := g.controlButtons()
	for i, b := range g.buttons {
		if control.Pressed(b) {
			g.showShape(i, g.q.tones[0].Diatonic)
		}
	}
	if keyHit(rl.KeySpace) || control.Pressed(replay) {
		g.paused = !g.paused
		g.listenAt = now + 0.2
	}
	if enter() || control.Pressed(next) ||
		(!g.paused && now >= g.listenAt) {
		g.nextShape()
	}
}

// timeMovesOn runs the clocks of a question: the game's deadline, the
// end of a bonus round, and the move on after an answer. It reports
// whether it went on to the next question; the frame then stops there.
func (g *Game) timeMovesOn(now float64) (movedOn bool) {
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
	due := g.answered && g.juice.advanceAt > 0 &&
		now >= g.juice.advanceAt && g.bonus.state != bonusPending
	if due && now >= g.stage.Written() && !g.Voice.Busy(now) &&
		len(g.Voice.Timed) == 0 {
		g.skipOn()
		return true
	}
	return false
}

// pressChoiceButtons reads the answer buttons (g.buttons). A press
// answers, or, while the free exercise is being edited, turns the
// choice on or off; a right click always turns it on or off.
func (g *Game) pressChoiceButtons(now float64) {
	if g.mode == modeFree && control.Pressed(g.editButton()) {
		g.editing = !g.editing
	}
	for i, b := range g.buttons {
		// a button that cannot be pressed stays silent, as drawButton
		live := g.editing || (!g.answered && now >= g.unlockAt &&
			g.enabled[i])
		if live && control.Pressed(b) {
			if g.editing {
				g.toggle(i)
			} else {
				g.answer(i)
			}
		}
		if control.RightClick() &&
			rl.CheckCollisionPointRec(look.MousePos(), b.Rect) {
			g.toggle(i)
		}
	}
}

// answerKeys reads an answer typed on the keyboard, in the way
// that fits the kind of question.
func (g *Game) answerKeys() {
	switch g.kind {
	case drill.KindInterval:
		g.answerIntervalKey()
	case drill.KindDegree:
		g.answerDegreeKey()
	default:
		g.answerChoiceKey()
	}
}

// answerIntervalKey answers an interval by its name: 6 is stor sekst,
// V then 6 is vesle sekst, S goes back to stor, T is tritonus.
func (g *Game) answerIntervalKey() {
	if keyHit(rl.KeyV) {
		g.minorPending = !g.minorPending
	}
	if keyHit(rl.KeyS) {
		g.minorPending = false
	}
	if keyHit(rl.KeyT) {
		g.answerShape(drill.Tritone)
	}
	for _, d := range digitKeys {
		if keyHit(d.key) {
			if g.minorPending {
				g.answerShape(d.minor)
			} else {
				g.answerShape(d.major)
			}
			g.minorPending = false
		}
	}
}

// answerDegreeKey answers a scale degree by its number (1 the tonic,
// 5 the dominant) or by the letter of its note.
func (g *Game) answerDegreeKey() {
	for d, k := range numberKeys[:7] {
		if keyHit(k) {
			g.answerShape(d)
		}
	}
	// a major key has each letter once, so the letter alone tells the
	// degree (b is h, flat, as in f major)
	for i, k := range letterKeys {
		if keyHit(k) {
			g.answerLetter(i)
		}
	}
	if keyHit(rl.KeyB) {
		g.answerLetter(6)
	}
}

// answerChoiceKey answers every other kind: number key n presses
// answer button n, if that button is free.
func (g *Game) answerChoiceKey() {
	for i, k := range numberKeys {
		// a number with no button left free: Basso
		free := i < len(g.enabled) && g.enabled[i]
		if free && keyHit(k) {
			g.answer(i)
		}
	}
}

// exerciseControls reads the controls under the answers: replay (or
// Space), Neste (or Enter), and in the free exercise the mode button
// (or M). bonusRound says a bonus round was running at the start of the
// frame; then Neste skips it, and nothing else is read.
func (g *Game) exerciseControls(now float64, bonusRound bool) {
	replay, next, mode := g.controlButtons()
	if keyHit(rl.KeySpace) || control.Pressed(replay) {
		g.replayQuestion()
	}
	if bonusRound {
		// Neste skips the bonus and goes on at once: one press, never two
		if g.bonus.state == bonusPending &&
			(enter() || control.Pressed(next)) {
			g.sendBonus(now)
			g.skipOn()
		}
		return
	}
	// Neste works at once, also while the comparison after a wrong answer
	// is still playing: that stops it
	if g.answered && (enter() || control.Pressed(next)) {
		g.skipOn()
		return
	}
	if g.mode == modeFree && (keyHit(rl.KeyM) || control.Pressed(mode)) {
		g.style = (g.style + 1) % drill.StyleCount
		g.asked--
		g.newQuestion()
	}
}

// mayReplay reports whether the question can be played again now. One that
// is read, notes or a key signature, has not sounded before it is
// answered, so there is nothing to play again. And Vekeprøve lets a
// question sound three times, no more.
func (g *Game) mayReplay() bool {
	if !g.answered && (g.silent() || g.signs()) {
		return false
	}
	return g.weeklyTestReplay()
}

// replayQuestion plays the question again, if it may (mayReplay). Before
// the answer it counts as a replay; after it, the sound also says what was
// heard. It stays on this question either way.
func (g *Game) replayQuestion() {
	if !g.mayReplay() {
		return
	}
	if !g.answered {
		g.replays++
	}
	g.juice.advanceAt = 0 // listening again: stay on this question
	switch {
	case g.missed() && !g.lesson.Written():
		g.startCompare() // the difference again, as often asked
	case g.answered && g.circle():
		// the two cadences again, the key named after them
		g.play()
		g.Voice.CancelTimed()
		at := look.Seconds() + 0.15 + circleLen + chordGap
		g.nameCircle(at, look.Right)
	case g.answered && g.kind == drill.KindDegree:
		// once answered, the tone goes home again, named
		g.Player.Stop()
		g.schedule = g.schedule[:0]
		g.Voice.CancelTimed()
		g.wayNotes = nil
		g.resolveDegree(g.q.tones[1], look.Seconds()+0.15, look.Right)
	case g.answered && g.q.choice >= 0:
		// once answered, it is named as it plays, a word to a tone
		g.play()
		g.Voice.CancelTimed()
		name := g.shapeOf(g.q.choice).Name
		g.nameAsPlayed(name, g.q.tones, look.Seconds()+0.15, look.Right,
			false)
	default:
		g.play()
	}
}
