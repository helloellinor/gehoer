package game

import (
	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/look"
	"gehoer/internal/run"
	"gehoer/internal/voice"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

// device names where an answer was given, so the logs from the Mac and the
// phone can be told apart when they are read together.
func device() string {
	if look.Touch {
		return "telefon"
	}
	return "mac"
}

func midis(tones []gamut.Tone) []int {
	out := make([]int, len(tones))
	for i, t := range tones {
		out[i] = t.Midi
	}
	return out
}

// canAnswer reports whether choice may be given as the answer now: once to
// a question, not before its tones have sounded, and only if it is one of
// those to choose from.
func (qn *question) canAnswer(choice int) bool {
	return !qn.answered && choice >= 0 && choice < len(qn.enabled) &&
		qn.enabled[choice] && look.Seconds() >= qn.unlockAt
}

// answer takes choice as the player's answer: it is judged and shown, then
// kept, and then comes what the player is to hear or do next.
func (g *Game) answer(choice int) {
	if !g.q.canAnswer(choice) {
		return
	}
	if g.q.weeklyTest.Running {
		g.answerWeeklyTest(choice) // told only at the end
		return
	}
	now := look.Seconds()
	g.q.take(choice)
	correct := g.q.right()
	g.count(correct)
	if g.q.mode == modeBlitz {
		// when the interval comes back in this run (drill.Spacing)
		g.q.blitz.Spacing.After(g.q.shape(), correct,
			g.q.thought(now), g.total)
	}
	worded := false // praised in words
	if correct {
		g.streak++
		g.juice.bestCombo = max(g.juice.bestCombo, g.streak)
		worded = g.onRight(choice, now)
	} else {
		g.onWrong(g.streak, now, "Feil!")
		g.streak = 0
		if g.q.mode == modeBlitz {
			g.q.blitzWrong(now)
		}
	}
	if g.q.mode == modeBlitz {
		g.q.blitz.Tune(correct, g.q.shape(), g.q.lesson.Choices[choice])
	}
	g.record()
	waiting := g.Voice.Waiting()
	g.counted(correct)
	if g.Voice.Waiting() > waiting {
		worded = true // for the day's goal, or its first answer
	}
	if correct && g.q.mode == modeBlitz {
		// a new level is the biggest, so it comes after all the rest
		g.blitzRight(now)
		g.praiseQuick(worded, now)
	}
	if correct {
		g.askHidden(now)
		g.advanceWithoutBonus(now)
	} else {
		g.compareWrong()
	}
}

// compareWrong plays the difference after a wrong answer, which waits for
// Neste: that is when it is listened to, as long as it takes (as asked,
// 2026-12-07). After the last life's too: the run ends on Neste. With it off
// in the settings it is played only when asked for (Spel av att), and is seen
// alone: where the two have no room beside each other on a phone's staff,
// they take turns without a sound.
//
// Read intervals sound alike: there is no difference to hear, and the staff
// shows it (your notes in red by the right ones).
func (g *Game) compareWrong() {
	if g.Progress.CompareOff || g.q.lesson.Written() {
		g.comparison.startSilent(look.Seconds())
		return
	}
	g.startCompare()
}

// askHidden starts the bonus round after a right answer, if the question
// has a hidden tone to name.
func (g *Game) askHidden(now float64) {
	t, asked := g.q.hidden()
	if !asked {
		return
	}
	g.q.bonus = bonus{Bonus: run.NewBonus(g.noteNames(t), now,
		bonusSeconds*g.q.pace())}
	if g.q.Inversion > 0 {
		// here the root is asked, and no tone is left out: it has to
		// be said
		st := voice.Style{Color: look.Star, Size: 32, Down: -60,
			Mute: true}
		if g.Progress.VoiceOff {
			// in its turn, or the praise would take its place
			g.speak("Grunntonen?", st)
			return
		}
		g.flashWords(g.Tr("Grunntonen?"), st, now)
	}
}

// advanceWithoutBonus lets a right answer to an interval go on by itself
// when no bonus round follows, as the other kinds do: its notes were
// shown, so no tone is left to name. onRight leaves the intervals to the
// bonus round (onBonus). The tones that follow the answer sound first.
func (g *Game) advanceWithoutBonus(now float64) {
	if !g.q.traits.TonesFirst || g.q.bonus.Open() {
		return
	}
	g.juice.advanceAt = g.Timeline.End(now) + advanceRight*g.q.pace()
}

// missed reports whether a wrong answer was given to this question, so the
// difference is what is listened to.
func (qn *question) missed() bool {
	return qn.answered && qn.mode != modeListen && qn.chosen >= 0 &&
		!qn.right()
}

// record keeps the answer: it is written to the log, counted for the
// medals, and grades the card of what was played. When the time ran out
// (timeOut) there is none, and that is what is kept: a miss.
func (g *Game) record() {
	q := &g.q
	correct := q.right()
	chosen, thinking := drill.NoAnswer, 0.0
	if q.chosen >= 0 {
		chosen = q.lesson.Choices[q.chosen]
		thinking = q.thought(look.Seconds())
	}
	played := q.shape()
	// the test's are counted at its end
	if q.mode != modeListen && !q.weeklyTest.Running {
		g.countMastery(q.kind, played, q.bass(), correct)
	}
	g.Cards.Log(drill.AnswerRecord{
		Time:    drill.Now(),
		Kind:    int(q.kind),
		Shape:   played,
		Chosen:  chosen,
		Style:   int(q.style),
		Root:    q.Root,
		Millis:  int(thinking * 1000),
		Replays: q.replays,
		Source:  q.answerSource(),
		Device:  device(),
		Midi:    midis(q.Tones),
	})
	if q.mode != modeReview {
		g.Cards.IntroduceAll(q.met())
	}
	g.gradeCard(q.cardOf(played), correct,
		run.Grade(correct, q.replays, thinking))
}

// answerSource is what the log calls the place the answer was given in. The
// words are in every player's log already, so they stay as they are.
func (qn *question) answerSource() string {
	switch {
	case qn.weeklyTest.Running:
		return "weeklyTest"
	case qn.mode == modeReview:
		return "repetisjon"
	case qn.mode == modeBlitz:
		return "spel"
	case qn.mode == modeFree:
		return "fri"
	}
	return "leksjon"
}

// cardOf is the card of a shape as it is asked now: in this style, this
// clef, and on the circle of fifths or not.
func (qn *question) cardOf(shape int) drill.Card {
	return drill.Card{Kind: qn.kind, Shape: shape, Style: qn.style,
		Bass: qn.bass(), Circle: qn.circle()}
}

// met is a card of every shape there was to choose from: the player has met
// them now.
func (qn *question) met() (cards []drill.Card) {
	for i, s := range qn.lesson.Choices {
		if qn.kind == drill.KindInterval && s >= drill.Heard {
			continue // not told apart by ear
		}
		if qn.enabled[i] {
			cards = append(cards, qn.cardOf(s))
		}
	}
	return cards
}

// gradeCard grades the card that was asked, which sets when it is due
// again. Where the answer was given decides how much it counts.
func (g *Game) gradeCard(card drill.Card, correct bool, rating fsrs.Rating) {
	switch {
	case g.q.weeklyTest.Running && !correct:
		// missed in the test: due again at once, even if graded
		// today, and the upward card made if only another was known
		g.Cards.Introduce(card)
		g.Cards.Review(card.ID(), fsrs.Again)
	case g.q.weeklyTest.Running:
		// a test asks cards not due: right, like practice, the
		// day's first answer only
		g.Cards.ReviewOnce(card.ID(), rating)
	case g.q.mode == modeReview:
		g.Cards.Review(card.ID(), rating)
	case practiceGrades && g.q.mode != modeListen:
		g.Cards.ReviewOnce(card.ID(), rating)
	}
}

// practiceGrades lets an answer in Spel, a lesson or free practice grade
// its card, the first answer of the day only (drill.ReviewOnce). Until
// 2026-12-18 only gjentaking graded cards, so FSRS never heard of the
// practice in Spel: a player who only played Spel saw the pile of due
// cards grow though they practised every day, and got no spaced review
// of what they knew. The first answer of a day is a fair retrieval
// test; the rest of that day is massed practice, which FSRS should not
// count. Research: docs/learning-loop-research.md, recommendation 1.
// To go back, set it to false.
const practiceGrades = true

func (qn *question) toggle(choice int) {
	if qn.mode != modeFree {
		return
	}
	if qn.enabled[choice] {
		on := 0
		for _, e := range qn.enabled {
			if e {
				on++
			}
		}
		// keep at least two, and never remove the one being asked
		if on <= 2 || (!qn.answered && choice == qn.Choice) {
			return
		}
	}
	qn.enabled[choice] = !qn.enabled[choice]
}
