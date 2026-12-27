package game

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/look"
	"gehoer/internal/quiz"
	"gehoer/internal/run"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Spel, the endless game, as it is played: what is asked, said, shown and
// sounded in a run. Its rules, the lives, the levels and the clock, are
// run.Blitz's (internal/run).

// timeLimit is how long a question may wait for its answer.
func (qn *question) timeLimit() float64 {
	return qn.blitz.TimeLimit(qn.shape())
}

// pace is how long the waits between questions are, as a share of their
// length elsewhere: only the game's grow shorter (run.Blitz.Pace).
func (qn *question) pace() float64 {
	if qn.mode != modeBlitz {
		return 1
	}
	return qn.blitz.Pace()
}

// startBlitz begins a new run of the game.
func (g *Game) startBlitz() {
	g.Voice.Hush()
	g.beginRun(modeBlitz, -1, 0)
	g.q.setKind(quiz.Asked{Kind: drill.KindInterval})
	g.q.blitz.Lives = run.MaxLives // every run from level 1
	if g.Progress.BestLevel == 0 {
		// the very first run: the first two intervals are new
		g.Progress.BestLevel = 1
		g.q.blitz.Fresh = run.BlitzChoices(0)
	}
	g.setBlitzLevel()
	g.newQuestion()
}

// setBlitzLevel asks from the intervals of the level now reached.
func (g *Game) setBlitzLevel() {
	g.setLesson(drill.Lesson{Title: "Spel", Style: drill.StyleUp,
		Choices: run.BlitzChoices(g.q.blitz.Level)})
}

// blitzRight counts a right answer, and says it when it won the level
// (run.Blitz.Right). In the head start the next comes quietly. The title and
// the balls show the level won until the next question (blitzNext).
func (g *Game) blitzRight(now float64) {
	b := &g.q.blitz
	quick := drill.Quick(g.q.thought(now))
	if !b.Right(quick, g.Progress.BestLevel) {
		return
	}
	next := b.Level + 1 // from 0, as Level
	if run.InHeadStart(next, g.Progress.BestLevel) {
		// still in the head start: nothing is said
		buzz(hapticTick)
		return
	}
	_, cy := g.staffCentre()
	text := fmt.Sprintf("Nivå %d", next+1)
	// the sparks fly where the level stands, from the title, not from
	// the staff, as he says it; the title swells when it turns
	// «Nivå 3, no blir det spanande.»: the level and its words one
	// sentence, the words in the comma's pause
	st := voice.Style{Color: look.Blue, OnTitle: true, Comma: true}
	g.speak("komma "+text, st, func() {
		g.stage.Burst(g.titleMid(), 24, []rl.Color{look.Blue, look.Star,
			look.Right, look.Wrong}, look.Seconds(), g.Pop)
		buzz(hapticHeavy)
	})
	// a few words for the new level, in Knallbra's mood
	g.speak("Nivå-ord", voice.Style{Color: look.Star, Size: 32, Down: -70,
		Level: 2})
	if next+1 > g.Progress.BestLevel {
		// further than ever: the new intervals join the collection
		g.Progress.BestLevel = next + 1
		g.Progress.Save()
		b.Fresh = append(b.Fresh, b.News...)
		for i, s := range b.News {
			sh := drill.Shapes[drill.KindInterval][s]
			text, y := "Nytt: "+sh.Name, cy-60+float32(i)*50
			g.speak(text, voice.Style{Color: look.Star, Size: 30,
				Down: y - cy})
			g.playNew(sh)
		}
	}
}

// praiseQuick lets the two balls of a quick answer shine, now and then
// (run.QuickPraise), and never beside words of praise or a level won.
func (g *Game) praiseQuick(worded bool, now float64) {
	b := &g.q.blitz
	quick := drill.Quick(g.q.thought(now))
	if b.Praise.After(quick, worded || b.Pending) {
		b.PraisedAt = now
	}
}

// playNew plays a new interval once its name is said, one tone after the
// other, upwards: the player hears what the new name sounds like. The voice
// waits while it rings, so the next line, and the next question, come after.
func (g *Game) playNew(sh drill.Shape) {
	g.speak(sh.Name, voice.Style{Mute: true, NoText: true}, func() {
		tones, _ := gamut.Spell(sh, gamut.MiddleC-g.q.shift())
		at := look.Seconds() + 0.15
		gap := g.q.traits.ToneGap // the game asks intervals only
		for i, t := range tones {
			g.Player.Load(t.Midi)
			g.Timeline.Add(run.Event{At: at + float64(i)*gap,
				Midi: t.Midi})
		}
		g.Voice.Until = at + float64(len(tones)-1)*gap + quiz.RingTime
	})
}

// blitzWrong takes a life.
func (qn *question) blitzWrong(now float64) {
	qn.blitz.Wrong(now)
	qn.blitz.Praise.After(false, false)
	if qn.blitz.Lives <= 0 {
		buzz(hapticHeavy)
	}
}

// timeOut ends a question that waited too long: it counts as wrong, and the
// right shape is played once more. It is remembered as a miss (record), as
// the user decided 2026-12-23, unless the player was away while it stood
// open: then it takes its life, and tells nothing of the ear.
//
// The funnel does not hear of it (counted): there it is told how many gave
// an answer, and none was given. To the day a wrong one is nothing anyhow.
func (g *Game) timeOut(now float64) {
	g.q.take(-1) // no answer, which is never the right one
	g.count(false)
	g.onWrong(g.streak, now, "Kjapp deg!") // too slow, not wrong
	g.streak = 0
	g.q.blitzWrong(now)
	asked := g.q.shape()
	g.q.blitz.Tune(false, asked, -1)
	g.q.blitz.Spacing.After(asked, false, 0, g.total)
	g.StopTones()
	// on the last life too, before the end board: the right one once
	// more, after «Kjapp deg!», named as it plays, a word to a tone
	at := now + max(0.4, g.Voice.Ahead()+0.1)
	g.q.queue(g.host(), at)
	g.Voice.CancelTimed()
	g.nameAsPlayed(g.q.shapeOf(g.q.Choice).Name, g.q.Tones, at,
		look.Right, false)
	if !g.q.wasAway {
		g.record()
	}
	// like a wrong answer, it waits for Neste
}

// blitzNext is next() for the game: the end of the run, or a new level, its
// title, row and buttons, before the next question.
func (g *Game) blitzNext() {
	b := &g.q.blitz
	g.StopTones()
	if b.Lives <= 0 {
		b.Over = true
		g.endRun(commons.ScreenGameOver)
		return
	}
	if b.Pending {
		b.NextLevel(look.Seconds())
		g.setBlitzLevel()
	}
	g.newQuestion()
}

// deadline is when the current question runs out; 0 when it cannot.
func (qn *question) deadline() float64 {
	if qn.mode != modeBlitz || qn.answered {
		return 0
	}
	return qn.unlockAt + qn.timeLimit()
}
