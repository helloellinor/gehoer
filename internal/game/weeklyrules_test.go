package game

// The order and the grades of Vekeprøve, pinned as they are today. That
// it tells nothing before its end, and what the board shows then, is in
// weeklytest_test.go. makeRules runs these.

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"gehoer/internal/drill"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

// interval is the card of an interval in the G clef.
func interval(shape int, style drill.Style) drill.Card {
	return drill.Card{Kind: drill.KindInterval, Shape: shape,
		Style: style}
}

// weekly begins a Vekeprøve of the cards, last graded so long ago.
func (c *checker) weekly(name string, ago time.Duration,
	cards ...drill.Card) {
	c.name, c.tr.name = name, name
	c.tr.fresh()
	today := drill.Now
	then := today().Add(-ago)
	drill.Now = func() time.Time { return then }
	c.tr.know(cards...)
	drill.Now = today
	c.g.startReview()
}

// weeklyOrder: every interval known in the G clef, however it was met, is
// asked once, upward, in any order; the buttons stand in theirs.
func (c *checker) weeklyOrder() {
	inF := interval(drill.Perf4, drill.StyleUp)
	inF.Bass = true
	c.weekly("weekly order", 0,
		interval(drill.Maj3, drill.StyleUp),
		interval(drill.Perf5, drill.StyleDown),
		interval(drill.Octave, drill.StyleTogether),
		interval(drill.Octave, drill.StyleUp),
		// not asked: another clef, only told apart as written, a chord
		inF, interval(drill.Heard, drill.StyleUp),
		drill.Card{Kind: drill.KindChord, Shape: 0})
	g := c.g
	known := []int{drill.Maj3, drill.Perf5, drill.Octave}
	orders := map[string]bool{}
	for range 100 {
		g.startWeeklyTest()
		order := slices.Clone(g.q.weeklyTest.Shapes)
		orders[fmt.Sprint(order)] = true
		slices.Sort(order)
		if !slices.Equal(order, known) ||
			!slices.Equal(g.q.lesson.Choices, known) {
			c.wrongf("asks %v with the buttons %v, want %v", order,
				g.q.lesson.Choices, known)
			return
		}
	}
	if len(orders) != 6 {
		c.wrongf("comes in %d orders, want all 6", len(orders))
	}
	for i, shape := range g.q.weeklyTest.Shapes {
		asked := g.q.lesson.Choices[g.q.Choice]
		tones := g.Timeline.Events
		up := len(tones) == 2 && tones[0].Midi < tones[1].Midi
		if asked != shape || !up || g.q.bass() {
			c.wrongf("question %d is %d, up %v, F clef %v; want %d",
				i, asked, up, g.q.bass(), shape)
		}
		g.q.unlockAt = 0
		g.answer(g.q.Choice)
	}
}

// leftAlone is no grade: the card stays as it was.
const leftAlone fsrs.Rating = 0

// weeklyAnswer is an answer in Vekeprøve, and how it grades the card.
type weeklyAnswer struct {
	name    string
	right   bool
	replays int
	thought float64       // seconds
	ago     time.Duration // since the card was graded
	style   drill.Style   // the style the interval is known in
	want    fsrs.Rating
}

// weeklyGrades: how an answer grades the interval's card. A right one
// counts only as the day's first; a missed one always.
func (c *checker) weeklyGrades() {
	const up, down, day = drill.StyleUp, drill.StyleDown, 24 * time.Hour
	for _, r := range []weeklyAnswer{
		{"right", true, 0, 2, day, up, fsrs.Good},
		{"right in 10 s", true, 0, 10, day, up, fsrs.Good},
		{"right, slowly", true, 0, 10.5, day, up, fsrs.Hard},
		{"right, heard again", true, 1, 2, day, up, fsrs.Hard},
		{"right, graded today", true, 0, 2, 0, up, leftAlone},
		{"right, known downward", true, 0, 2, day, down, leftAlone},
		{"wrong", false, 0, 2, day, up, fsrs.Again},
		{"wrong, graded today", false, 0, 2, 0, up, fsrs.Again},
		{"wrong, known downward", false, 0, 2, day, down, fsrs.Again},
	} {
		c.weekly("weekly, "+r.name, r.ago,
			interval(drill.Maj3, r.style),
			interval(drill.Perf5, r.style))
		c.weeklyGrade(r)
	}
}

// weeklyGrade answers the first question as r says. Of the upward card it
// wants what the scheduler itself makes of that grade.
func (c *checker) weeklyGrade(r weeklyAnswer) {
	g, now := c.g, drill.Now()
	id := interval(g.q.weeklyTest.Shapes[0], drill.StyleUp).ID()
	want, had := g.Cards.Cards[id]
	if r.want != leftAlone {
		if !had {
			want = fsrs.NewCard(now)
		}
		scheduler := fsrs.NewFSRS(fsrs.DefaultParam())
		next, err := scheduler.Next(want, now, r.want)
		if err != nil {
			c.wrongf("no grade: %v", err)
		}
		want = next.Card
	}
	g.q.replays, g.q.unlockAt = r.replays, 0
	g.q.heardAt = c.tr.now - r.thought
	choice := g.q.Choice
	if !r.right {
		choice = 1 - choice
	}
	g.answer(choice)
	card, has := g.Cards.Cards[id]
	if has != (had || r.want != leftAlone) {
		c.wrongf("has a card: before %v, after %v", had, has)
	}
	a, b := fmt.Sprintf("%+v", card), fmt.Sprintf("%+v", want)
	if a != b {
		c.wrongf("the card is\n%s, want\n%s", a, b)
	}
	line := c.tr.record()
	if !strings.Contains(line, `"source":"weeklyTest"`) {
		c.wrongf("the log says %s", line)
	}
}

// weeklyKept: the answers are saved in the order they were asked.
func (c *checker) weeklyKept() {
	c.weekly("weekly, kept", 0, interval(drill.Maj3, drill.StyleUp),
		interval(drill.Perf5, drill.StyleUp),
		interval(drill.Octave, drill.StyleUp))
	g := c.g
	var want []drill.WeeklyTestAnswer
	for i, shape := range g.q.weeklyTest.Shapes {
		choice := g.q.Choice
		if i == 1 {
			choice = (choice + 1) % 3
		}
		want = append(want, drill.WeeklyTestAnswer{Asked: shape,
			Chosen: g.q.lesson.Choices[choice]})
		g.q.unlockAt = 0
		g.answer(choice)
	}
	kept := drill.LoadProgress().WeeklyTests
	if len(kept) != 1 || kept[0].Right != 2 || kept[0].Total != 3 ||
		kept[0].Day != drill.Today() ||
		!slices.Equal(kept[0].Answers, want) {
		c.wrongf("saved %+v, want 2 of 3 and %v", kept, want)
	}
}
