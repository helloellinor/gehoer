package game

import (
	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/look"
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

func (g *Game) answer(choice int) {
	if g.answered || choice < 0 || choice >= len(g.enabled) || !g.enabled[choice] {
		return
	}
	if look.Seconds() < g.unlockAt {
		return // no answering before the tones have sounded
	}
	if g.weeklyTest.running {
		g.answerWeeklyTest(choice) // told only at the end
		return
	}
	g.answered = true
	g.chosen = choice
	g.total++
	g.results = append(g.results, choice == g.q.choice)
	now := look.Seconds()
	if g.mode == modeBlitz {
		// when the interval comes back in this run (drill.Spacing);
		// before blitzRight, which asks ARTS if the level is learnt
		thought := max(0, now-g.heardAt)
		g.blitz.spacing.After(g.lesson.Choices[g.q.choice],
			choice == g.q.choice, thought, g.total)

	}
	// BROKEN 9: when signs are read, home is always right
	if choice == g.q.choice || g.signs() && choice == 0 {
		g.right++
		g.streak++
		g.juice.bestCombo = max(g.juice.bestCombo, g.streak)
		g.onRight(choice, now)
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
	g.counted(choice == g.q.choice)
	// the last life's wrong answer too: the run ends on Neste, after
	// the difference is heard
	if choice != g.q.choice {
		// a wrong answer waits for Neste: that is when the difference is
		// listened to, as long as it takes (as asked, 2026-12-07); with it
		// off in the settings, only when asked for (Spel av att)
		// read intervals sound alike: there is no difference to hear, the
		// staff shows it (your notes in red by the right ones)
		if !g.Progress.CompareOff && !g.lesson.Written() {
			g.startCompare()
		}
	} else if g.kind == drill.KindInterval && !g.shown() ||
		g.kind == drill.KindChord && g.q.inversion > 0 {
		g.bonus = bonus{state: bonusPending, names: g.noteNames(g.hiddenTone()), started: now, until: now + bonusSeconds*g.pace()}
		if g.kind == drill.KindChord {
			// of a chord the root is asked, not a tone left out: so it says
			g.flashWords("Grunntonen?", voice.Style{Color: look.Star, Size: 32, Down: -60}, now)
		}
	}
	if g.silent() && choice == g.q.choice {
		// right: the fasit sounds, after it was read. A wrong answer
		// plays the difference instead (startCompare, above).
		g.Player.Stop()
		g.schedule = g.schedule[:0]
		g.queue(g.q.tones, now+0.15)
	}
	if choice == g.q.choice {
		g.advanceWithoutBonus(now)
	}
}

// advanceWithoutBonus lets a right answer to an interval go on by itself
// when no bonus round follows, as the other kinds do: its notes were
// shown, so no tone is left to name. onRight leaves the intervals to the
// bonus round (onBonus). The tones that follow the answer sound first.
func (g *Game) advanceWithoutBonus(now float64) {
	if g.kind != drill.KindInterval || g.bonus.state == bonusPending {
		return
	}
	last := now
	for _, e := range g.schedule {
		last = max(last, e.at)
	}
	g.juice.advanceAt = last + advanceRight*g.pace()
}

// missed reports whether a wrong answer was given to this question, so the
// difference is what is listened to.
func (g *Game) missed() bool {
	return g.answered && g.mode != modeListen && g.chosen >= 0 && g.chosen != g.q.choice
}

// record writes the answer to the log and, in a repetition session,
// grades the card: wrong is Again, right is Good, and right after
// listening again or thinking for long is Hard.
func (g *Game) record() {
	correct := g.chosen == g.q.choice
	thinking := look.Seconds() - g.heardAt
	if thinking < 0 {
		thinking = 0
	}
	source := "leksjon"
	if g.weeklyTest.running {
		source = "weeklyTest"
	} else if g.mode == modeReview {
		source = "repetisjon"
	} else if g.mode == modeBlitz {
		source = "spel"
	} else if g.mode == modeFree {
		source = "fri"
	}
	played := g.lesson.Choices[g.q.choice]
	if g.mode != modeListen && !g.weeklyTest.running { // the test's at its end
		g.countMastery(g.kind, played, g.bass(), correct)
	}
	g.Cards.Log(drill.AnswerRecord{
		Time:    drill.Now(),
		Kind:    int(g.kind),
		Shape:   played,
		Chosen:  g.lesson.Choices[g.chosen],
		Style:   int(g.style),
		Root:    g.q.root,
		Millis:  int(thinking * 1000),
		Replays: g.replays,
		Source:  source,
		Device:  device(),
		Midi:    midis(g.q.tones),
	})

	if g.mode != modeReview {
		var met []drill.Card
		for i, s := range g.lesson.Choices {
			if g.kind == drill.KindInterval && s >= drill.Heard {
				continue // not told apart by ear
			}
			if g.enabled[i] {
				met = append(met, drill.Card{Kind: g.kind,
					Shape: s, Style: g.style,
					Bass: g.bass(), Circle: g.circle()})
			}
		}
		g.Cards.IntroduceAll(met)
	}
	rating := fsrs.Good
	switch {
	case !correct:
		rating = fsrs.Again
	case g.replays > 0 || thinking > 10:
		rating = fsrs.Hard
	}
	answered := drill.Card{Kind: g.kind, Shape: played, Style: g.style,
		Bass: g.bass(), Circle: g.circle()}
	switch {
	case g.weeklyTest.running && !correct:
		// missed in the test: due again at once, even if graded
		// today, and the upward card made if only another was known
		g.Cards.Introduce(answered)
		g.Cards.Review(answered.ID(), fsrs.Again)
	case g.weeklyTest.running:
		// a test asks cards not due: right, like practice, the
		// day's first answer only
		g.Cards.ReviewOnce(answered.ID(), rating)
	case g.mode == modeReview:
		g.nextDue = g.Cards.Review(answered.ID(), rating)
	case practiceGrades && g.mode != modeListen:
		g.Cards.ReviewOnce(answered.ID(), rating)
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
