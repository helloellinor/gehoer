package game

import (
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/quiz"
	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// typedKeys are the keys some kind of question can be answered with, and
// what each types, in the order they are read.
var typedKeys = [...]struct {
	key  int32
	char rune
}{
	{rl.KeyT, 't'},
	{rl.KeyOne, '1'}, {rl.KeyTwo, '2'}, {rl.KeyThree, '3'},
	{rl.KeyFour, '4'}, {rl.KeyFive, '5'}, {rl.KeySix, '6'},
	{rl.KeySeven, '7'}, {rl.KeyEight, '8'}, {rl.KeyNine, '9'},
	{rl.KeyZero, '0'},
	{rl.KeyC, 'c'}, {rl.KeyD, 'd'}, {rl.KeyE, 'e'}, {rl.KeyF, 'f'},
	{rl.KeyG, 'g'}, {rl.KeyA, 'a'}, {rl.KeyH, 'h'}, {rl.KeyB, 'b'},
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
	g.StopTones()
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
	// the last tone still to come, for the end of the shape
	last := g.Timeline.End(0)
	g.nextAt = g.nextAt[:0]
	for _, ev := range g.Timeline.Events {
		g.nextAt = append(g.nextAt, ev.At)
	}
	rest := g.Timeline.Events[:0]
	for _, ev := range g.Timeline.Events {
		// handed to the sound a little ahead, to start on its own clock
		// at its moment (sound.Ahead); the key lights at the moment
		// itself
		if !ev.Sent && now >= ev.At-sound.Ahead {
			g.Player.PlayIn(ev.Midi, ev.At-now)
			ev.Sent = true
		}
		if now >= ev.At {
			if g.ghostPlays() || ev.Show {
				down := g.toneDown(ev.At, last)
				if ev.Show {
					down = g.heldOver(ev, down)
				}
				g.light(ev, down)
			}
		} else {
			rest = append(rest, ev)
		}
	}
	g.Timeline.Events = rest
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
			g.showShape(i, g.q.Tones[0].Diatonic)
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

// answerKeys reads an answer typed on the keyboard. What a key stands for
// the kind of question says; one that means nothing to it is left for
// Basso (keyThwock). V before a number asks for the small interval, S goes
// back to the large.
func (g *Game) answerKeys() {
	if g.traits.Sizes {
		if keyHit(rl.KeyV) {
			g.minorPending = !g.minorPending
		}
		if keyHit(rl.KeyS) {
			g.minorPending = false
		}
	}
	for _, k := range typedKeys {
		if !rl.IsKeyPressed(k.key) {
			continue
		}
		choice, known := g.asks.Answer(g.round(), &g.q,
			quiz.Input{Key: k.char, Small: g.minorPending})
		if !known {
			continue
		}
		keyHeard = true
		g.answer(choice)
		if k.char != 't' { // the tritone has one size
			g.minorPending = false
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
	if !g.answered && (g.silent() || g.signatureRead()) {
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
		at := look.Seconds() + 0.15 + quiz.CircleLen + quiz.ChordGap
		g.nameCircle(at, look.Right)
	case g.answered && g.traits.WayHome:
		// once answered, the tone goes home again, named
		g.StopTones()
		g.Voice.CancelTimed()
		g.q.Way = nil
		quiz.WayHome(g.host(), &g.q, g.q.Tones[1],
			look.Seconds()+0.15, true)
	case g.answered && g.q.Choice >= 0:
		// once answered, it is named as it plays, a word to a tone
		g.play()
		g.Voice.CancelTimed()
		name := g.shapeOf(g.q.Choice).Name
		g.nameAsPlayed(name, g.q.Tones, look.Seconds()+0.15, look.Right,
			false)
	default:
		g.play()
	}
}
