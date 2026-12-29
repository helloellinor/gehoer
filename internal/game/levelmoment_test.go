package game

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"

	"gehoer/internal/commons"
	"gehoer/internal/look"
	"gehoer/internal/run"
	"gehoer/internal/sound"
)

// A new level comes in one frame: its number in the title, the title's
// gold, the row emptied, the voice saying «Nivå 3» and the sparks. Before it
// the row stands full, and what he says of the answer is said and gone.

// frame is the length of the frames played here, in seconds.
const frame = 1. / 60

// levelSeen is when each part of a new level was first seen or heard, in
// seconds after the answer that won it; 0 for never.
type levelSeen struct {
	title, gold, row, voice, sparks float64

	praised  float64 // when he had said all there was of the answer
	words    bool    // whether its words still stood as the level came
	overlap  bool    // whether he ever began a line over another
	skipped  bool    // the player went on before the level
	full     float64 // when the row was first seen full
	voiceEnd float64 // when he has said the level's number
	tone     float64 // when the next question's first tone comes
	times    int     // how often the level was said
}

func (s levelSeen) String() string {
	return fmt.Sprintf("praised %.2f; title %.2f, gold %.2f, row %.2f, "+
		"voice %.2f, sparks %.2f; next tone %.2f", s.praised, s.title,
		s.gold, s.row, s.voice, s.sparks, s.tone)
}

// levelMoments is what levelInOneFrame saw, a line for each way.
var levelMoments []string

// levelWay is a way to win a level, and to go on from it.
type levelWay struct {
	name        string
	best, level int
	pips        int     // filled before the answer
	thought     float64 // seconds
	quiet       bool    // an easy level: nothing is said
	set         func(g *Game)
	// then is done once, so many seconds after the answer
	then  func(g *Game)
	after float64
}

// levelWays are all the ways a level can be won and left.
var levelWays = []levelWay{
	{name: "slow", best: 1, level: 1, pips: 5, thought: 3},
	{name: "quick", best: 1, level: 1, pips: 4, thought: 1},
	{name: "one the player has had before", best: 9, level: 5, pips: 5,
		thought: 3},
	{name: "easy", best: 12, level: 1, thought: 3, quiet: true},
	{name: "the last easy one", best: 12, level: 7, thought: 3},
	{name: "nothing else to say", best: 9, level: 6, pips: 5, thought: 3,
		set: func(g *Game) {
			g.juice.known = map[int]int{g.q.shape(): 9}
		}},
	{name: "on the last life", best: 1, level: 1, pips: 5, thought: 3,
		set: func(g *Game) { g.q.blitz.Lives = 1 }},
	{name: "in the last moment", best: 1, level: 1, pips: 5, thought: 6.6},
	{name: "the bonus star won", best: 1, level: 1, pips: 5, thought: 3,
		then: winBonus, after: 0.2},
	{name: "Neste in the bonus round", best: 1, level: 1, pips: 5,
		thought: 3, then: func(g *Game) {
			g.sendBonus(look.Seconds())
			g.skipOn()
		}, after: 0.2},
	{name: "Neste at once", best: 9, level: 6, pips: 5, thought: 3,
		then: (*Game).skipOn, after: frame},
	{name: "Neste in the praise", best: 1, level: 1, pips: 5, thought: 3,
		then: (*Game).skipOn, after: 0.5},
	{name: "Neste as he says it", best: 1, level: 1, pips: 5, thought: 3,
		then: (*Game).skipOn, after: 4},
	{name: "a Jackpot", best: 1, level: 1, pips: 5, thought: 3,
		set: func(g *Game) {
			luckDraw = func() float64 { return 0 }
		}},
	{name: "the day's goal", best: 1, level: 1, pips: 5, thought: 3,
		set: func(g *Game) {
			g.Progress.RollDay()
			g.Progress.GoalDone = dailyGoal - 1
		}},
	{name: "away and back", best: 1, level: 1, pips: 5, thought: 3,
		then: func(g *Game) { awayFor = 20 }, after: 0.2},
	{name: "the voice off", best: 1, level: 1, pips: 5, thought: 3,
		set: func(g *Game) { g.Progress.VoiceOff = true }},
	{name: "the day's goal, the voice off", best: 1, level: 1, pips: 5,
		thought: 3, set: func(g *Game) {
			// in parts, the last of them long after the first
			g.Progress.VoiceOff = true
			g.Progress.RollDay()
			g.Progress.GoalDone = dailyGoal - 1
		}},
	{name: "after the last interval", best: 14, level: 12, pips: 5,
		thought: 3},
}

// awayFor is how long the next frame waits, as when the player is away.
var awayFor float64

// winBonus names the hidden tone right.
func winBonus(g *Game) {
	if !g.q.bonus.Open() {
		return
	}
	for _, c := range g.q.bonus.Names[0] {
		g.q.bonus.Type(c, look.Seconds())
	}
	if at, ok := g.q.bonus.Decided(); ok {
		g.sendBonus(at)
	}
}

// levelInOneFrame plays each way frame by frame until the next question
// sounds, and checks when the parts of the new level came.
func (c *checker) levelInOneFrame() {
	defer func(old func(*sound.Clip)) { sound.Heard = old }(sound.Heard)
	defer func(old func() float64) { luckDraw = old }(luckDraw)
	for _, w := range levelWays {
		luckDraw = func() float64 { return 0.5 } // no luck
		c.spel(w.name, w.best, w.level)
		g := c.g
		g.newQuestion()
		b := &g.q.blitz
		b.Pips = w.pips
		if w.set != nil {
			w.set(g)
		}
		s := c.watchLevel(w)
		levelMoments = append(levelMoments, w.name+": "+s.String())
		c.oneMoment(w, s)
	}
	c.levelLeft()
}

// watchLevel answers right, and looks at each frame till the next question
// has begun to sound.
func (c *checker) watchLevel(w levelWay) (s levelSeen) {
	g, b := c.g, &c.g.q.blitz
	said := fmt.Sprintf("komma-nivaa-%d", w.level+2)
	spoken := 0.0 // when the line he began last is said
	sound.Heard = func(clip *sound.Clip) {
		if !strings.Contains(clip.Path, "stemme") {
			return
		}
		name := strings.TrimSuffix(filepath.Base(clip.Path), ".mp3")
		end := c.tr.now + clip.Length
		if name == said {
			s.times++
			s.voice, s.voiceEnd = c.tr.now, end
		} else if s.voice == 0 {
			s.praised = end
		}
		// a comma's pause may hold the next line's breath
		s.overlap = s.overlap || c.tr.now < spoken-0.3
		spoken = end
	}
	g.settleHead()
	before := g.headTitle
	g.q.unlockAt = 0
	c.tr.now = g.q.heardAt + w.thought
	won, done := c.tr.now, false
	g.frameAt = won
	g.Timeline.Clear()
	g.answer(g.q.Choice)
	first := func(at *float64, seen bool) {
		if *at == 0 && seen {
			*at = c.tr.now
		}
	}
	for asked := g.asked; c.tr.now < won+60; c.tr.now += frame {
		c.tr.now += awayFor
		if awayFor = 0; c.tr.now > won {
			c.levelFrame()
		}
		if w.then != nil && !done && c.tr.now >= won+w.after {
			done = true
			// going on cuts off what he is saying
			asked, pending, cut := g.asked, b.Pending, spoken
			spoken = 0
			if w.then(g); g.asked > asked {
				s.skipped = pending
				s.voiceEnd = min(s.voiceEnd, c.tr.now)
			} else {
				spoken = max(spoken, cut)
			}
		}
		g.settleHead()
		if s.title == 0 && g.headTitle != before {
			s.words = g.stage.FlashesOver() > c.tr.now+frame ||
				g.Voice.InParts()
		}
		first(&s.full, g.chips().Pips == run.PipsPerLevel)
		first(&s.title, g.headTitle != before)
		first(&s.row, g.chips().Pips == 0)
		first(&s.gold, g.q.levelInk(look.Ink) != look.Ink)
		for _, p := range g.stage.Sparks {
			first(&s.sparks, p.Colour == look.Blue)
		}
		if g.asked > asked {
			s.tone = g.Timeline.Events[0].At
			// what was begun with the question itself comes in
			// the next frame, before its tones
			if c.tr.now >= s.tone-frame {
				break
			}
		}
	}
	for _, at := range []*float64{&s.title, &s.gold, &s.row, &s.voice,
		&s.sparks, &s.full, &s.voiceEnd, &s.tone, &s.praised} {
		if *at > 0 {
			*at -= won
		}
	}
	return s
}

// levelFrame does what a frame does for the level, in Update's order.
func (c *checker) levelFrame() {
	g := c.g
	g.comeBack()
	g.updateVoice(c.tr.now)
	if len(g.Timeline.Events) > 0 && !g.asking() {
		g.soundSchedule()
	}
	g.timeMovesOn(c.tr.now)
	g.stage.Tick(c.tr.now)
}

// oneMoment checks what watchLevel saw.
func (c *checker) oneMoment(w levelWay, s levelSeen) {
	at := s.title
	same := func(what string, t float64) {
		if math.Abs(t-at) > frame/2 {
			c.wrongf("%s at %.2f, the title at %.2f", what, t, at)
		}
	}
	if at == 0 || s.tone == 0 {
		c.wrongf("no new level, or no question after it: %v", s)
		return
	}
	same("the row empties", s.row)
	same("the title is gold", s.gold)
	if s.overlap {
		c.wrongf("he speaks over himself: %v", s)
	}
	if !s.skipped && !w.quiet && (s.words || at < s.praised) {
		c.wrongf("the level at %.2f, the praise until %.2f, its "+
			"words still there: %v", at, s.praised, s.words)
	}
	if !w.quiet {
		same("the sparks fly", s.sparks)
		if !c.g.Progress.VoiceOff {
			same("the voice speaks", s.voice)
			if s.times != 1 {
				c.wrongf("the level is said %d times", s.times)
			}
		}
	} else if s.sparks != 0 || s.voice != 0 {
		c.wrongf("an easy level is told: %v", s)
	}
	if s.tone < s.voiceEnd {
		c.wrongf("the next tone at %.2f, and he speaks until %.2f",
			s.tone, s.voiceEnd)
	}
	// the full row is seen, unless the player goes on before
	if hurried := w.then != nil; s.full != 0 ||
		!hurried && at < 0.39 {
		c.wrongf("the row is full at %.2f, and empty at %.2f",
			s.full, s.row)
	}
}

// levelLeft: a level won just before the player leaves is kept as the best,
// and he says no more of it; the board at a run's end has the level that
// stood in the title.
func (c *checker) levelLeft() {
	c.spel("left at once", 1, 1)
	g := c.g
	g.q.blitz.Pips = run.PipsPerLevel - 1
	g.q.unlockAt = 0
	g.q.heardAt = c.tr.now - 3
	g.answer(g.q.Choice)
	g.leave()
	if g.Voice.Busy(c.tr.now) || g.Progress.BestLevel != 3 {
		c.wrongf("busy %v, best %d", g.Voice.Busy(c.tr.now),
			g.Progress.BestLevel)
	}

	c.spel("the end after a new level", 1, 1)
	b := &g.q.blitz
	b.Lives, b.Pips = 1, run.PipsPerLevel-1
	g.q.unlockAt = 0
	g.q.heardAt = c.tr.now - 3
	g.answer(g.q.Choice)
	g.skipOn()
	for b.Lives > 0 {
		g.q.unlockAt = 0
		g.answer((g.q.Choice + 1) % len(g.q.lesson.Choices))
		g.settleHead()
		if g.headTitle != "Nivå 3" {
			c.wrongf("lost on %q", g.headTitle)
		}
		g.skipOn()
	}
	if got := g.result(commons.ScreenGameOver).Game.Level; got != 3 {
		c.wrongf("the board has level %d, want 3", got)
	}
}
