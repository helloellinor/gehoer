package game

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/run"
)

// With the voice off the words are only shown, and nothing tells how long.
// Each line is to stand till it is read, and they come in the order they are
// said: the praise, the name, the day, the level, what is new.

// silentSeen is what silentWords saw, a line for each way.
var silentSeen []string

// TestSilentWords tells what was shown; TestRulesInGame fails for what was
// wrong.
func TestSilentWords(t *testing.T) {
	for _, w := range silentSeen {
		t.Log(w)
	}
}

// silentWay is a way to answer, and how many lines are to follow at least.
type silentWay struct {
	name  string
	best  int
	level int // counted from 0
	pips  int // filled before the answer
	known int // how often the interval has been right before
	wrong bool
	lines int
	set   func(g *Game)
	// bonus is when the hidden tone is named, in seconds after the
	// answer; 0: never, and its round runs out
	bonus float64
}

var silentWays = []silentWay{
	{name: "no words", best: 9, known: 9},
	{name: "no words, the tone named", best: 9, level: 5, known: 9,
		bonus: 0.5, set: noLead},
	{name: "the name alone, the tone named", best: 9, level: 5, known: 1,
		lines: 1, bonus: 0.5, set: noLead},
	{name: "praise and name", best: 9, lines: 2},
	{name: "praise and name, the tone named", best: 9, lines: 2,
		bonus: 0.5},
	{name: "the day's goal", best: 9, lines: 3, set: nearGoal},
	{name: "the first today", best: 9, lines: 3, set: newDay},
	{name: "a new level", best: 9, level: 5,
		pips: run.PipsPerLevel - 1, lines: 3},
	{name: "a new interval", best: 1, level: 1, pips: run.PipsPerLevel - 1,
		lines: 4},
	{name: "the goal and a new interval", best: 1, level: 1,
		pips: run.PipsPerLevel - 1, lines: 5, set: nearGoal},
	{name: "wrong, the combo broken", best: 9, wrong: true, lines: 3,
		set: func(g *Game) { g.streak = 5 }},
}

// nearGoal leaves one right answer to the day's goal.
func nearGoal(g *Game) { g.Progress.GoalDone = dailyGoal - 1 }

// noLead asks the third, which has no rhyme that is always said.
func noLead(g *Game) {
	for i, s := range g.q.lesson.Choices {
		if s == drill.Maj3 {
			known := g.juice.known[g.q.shape()]
			g.ask(i)
			g.juice.known = map[int]int{g.q.shape(): known}
		}
	}
}

// newDay makes the next answer the first today.
func newDay(g *Game) { g.Progress.StreakLast = "" }

// silentWords plays each way with the voice off till the next question
// sounds, or after a wrong answer till the difference does.
func (c *checker) silentWords() {
	defer func(old func() float64) { luckDraw = old }(luckDraw)
	luckDraw = func() float64 { return 0.5 } // no luck
	for _, w := range silentWays {
		c.spel(w.name, w.best, w.level)
		g := c.g
		g.Progress.VoiceOff = true
		g.newQuestion()
		g.q.blitz.Pips = w.pips
		g.juice.known = map[int]int{g.q.shape(): w.known}
		if w.known == 0 {
			g.streak = 4
		}
		if w.set != nil {
			w.set(g)
		}
		c.watchSilent(w)
	}
	c.silentSkipped()
}

// silentSkipped: Neste cuts the words short, however many wait.
func (c *checker) silentSkipped() {
	c.spel("Neste, the voice off", 9, 1)
	g := c.g
	g.Progress.VoiceOff = true
	nearGoal(g)
	g.newQuestion()
	g.q.unlockAt = 0
	c.tr.now = g.q.heardAt + 3
	g.answer(g.q.Choice)
	g.updateVoice(c.tr.now)
	if g.Voice.Waiting() == 0 || g.Voice.Unread(c.tr.now) == 0 {
		c.wrongf("no words to cut short")
	}
	asked := g.asked
	g.skipOn()
	tone := g.Timeline.Events[0].At - c.tr.now
	if g.asked != asked+1 || g.Voice.Ahead() > 0 || tone > 0.3 {
		c.wrongf("%.2f s of words are left, the next tone in %.2f",
			g.Voice.Ahead(), tone)
	}
}

// watchSilent answers, and looks at the words of each frame.
func (c *checker) watchSilent(w silentWay) {
	g := c.g
	g.stage.Popups = nil
	g.q.unlockAt = 0
	c.tr.now = g.q.heardAt + 3
	start := c.tr.now
	g.frameAt = start
	g.Timeline.Clear()
	choice := g.q.Choice
	if w.wrong {
		choice = (choice + 1) % len(g.q.lesson.Choices)
	}
	g.answer(choice)
	var seen []string
	text, since := "", 0.0
	shown := func(next string, now float64) {
		if next == text {
			return
		}
		stood := now - since
		n := utf8.RuneCountInString(text)
		if need := float64(n) / 18; text != "" && stood < need+0.3 {
			c.wrongf("%q stands %.2f s, then comes %q", text, stood,
				next)
		}
		if next != "" {
			seen = append(seen, fmt.Sprintf("%.2f %s", now-start,
				next))
		}
		text, since = next, now
	}
	const step = 1. / 60
	moved := 0.0
	for asked := g.asked; c.tr.now < start+30; c.tr.now += step {
		if c.tr.now > start {
			g.comeBack()
			g.updateVoice(c.tr.now)
			if !g.asking() {
				g.soundSchedule()
			}
			g.timeMovesOn(c.tr.now)
			g.stage.Tick(c.tr.now)
		}
		now := ""
		for _, p := range g.stage.Popups {
			if p.Big && p.Cut == 0 {
				now = strings.ReplaceAll(p.Text, "\n", " ")
			}
		}
		if g.asked > asked {
			// what stands is read as it fades
			moved = c.tr.now - start
			shown("", c.tr.now+0.35)
			break
		}
		if w.bonus > 0 && c.tr.now >= start+w.bonus {
			winBonusTone(g)
		}
		if w.wrong && g.comparison.playing() && len(seen) >= w.lines &&
			len(g.Voice.Timed) == 0 {
			break // its names go on as the tones do
		}
		shown(now, c.tr.now)
	}
	silentSeen = append(silentSeen, fmt.Sprintf("%s: on at %.2f: %s",
		w.name, moved, strings.Join(seen, " | ")))
	if len(seen) < w.lines {
		c.wrongf("only %d lines, want %d: %q", len(seen), w.lines, seen)
	}
}

// winBonusTone names the hidden tone right.
func winBonusTone(g *Game) {
	if !g.q.bonus.Open() {
		return
	}
	for _, r := range g.q.bonus.Names[0] {
		g.q.bonus.Type(r, look.Seconds())
	}
	if at, ok := g.q.bonus.Decided(); ok {
		g.sendBonus(at)
	}
}
