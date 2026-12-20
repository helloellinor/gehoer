package game

import (
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/voice"
)

// What a right answer brings, pinned: its points, the luck that
// multiplies them, and the one thing said before the name. The scoring
// rules are to move out of the game; these cases show it is done with
// no change for the player.

// saidLine is a key given to speak and the style it flashes in.
type saidLine struct {
	key   string
	style voice.Style
}

// plainLead is the style a lead starts from (onRight).
var plainLead = voice.Style{Color: look.Star, Size: 40, Down: -60,
	Comma: true}

// leadIn is a lead: its key, in plainLead changed by change.
func leadIn(key string, change func(*voice.Style)) saidLine {
	st := plainLead
	if change != nil {
		change(&st)
	}
	return saidLine{key, st}
}

// nameLine is the name said after the lead.
func nameLine(name string) saidLine {
	return saidLine{name, voice.Style{Color: look.Right, Size: 40,
		Down: 60}}
}

// big, green and blue change a lead's style as onRight does.
func big(size float32, level int) func(*voice.Style) {
	return func(st *voice.Style) {
		st.Size, st.Down, st.Level = size, 0, level
	}
}

func green(size float32) func(*voice.Style) {
	return func(st *voice.Style) {
		st.Color, st.Size, st.Down = look.Right, size, 0
	}
}

func blue(size float32, level int) func(*voice.Style) {
	return func(st *voice.Style) {
		st.Color, st.Size, st.Down = look.Blue, size, 0
		st.Level = level
	}
}

func TestOnRight(t *testing.T) {
	seconds := look.Seconds
	defer func() { look.Seconds = seconds }()
	draw := luckDraw
	defer func() { luckDraw = draw }()
	const now = 10.0
	look.Seconds = func() float64 { return now }
	drill.BuildShapes(localization.NewNynorskLocalization("C", "dur"))

	// the stor ters asked: usually got wrong, or a right answer lifts
	// its grade from a 4 to a 5
	thirdKey := medalKey(drill.KindInterval, drill.S3, false)
	struggles := func(g *Game) {
		g.mastery[thirdKey] = &mastery{
			recent: []bool{false, false, false, true}}
	}
	gradesUp := func(g *Game) {
		g.mastery[thirdKey] = &mastery{recent: []bool{false,
			true, true, true, true, true, true, true, false, false}}
	}
	blitzBest := func(best, score int) func(g *Game) {
		return func(g *Game) {
			g.mode = modeBlitz
			g.juice.best, g.juice.score = best, score
		}
	}
	rhyme := func(st *voice.Style) { st.Color = look.Right }
	jackpot := leadIn("komma Jackpot!", big(66, 4))
	ratt := leadIn("komma Rått!", blue(60, 3))
	knallbra := leadIn("komma Knallbra!", big(54, 2))
	flott := leadIn("komma Flott!", big(48, 1))
	endeleg := leadIn("komma Endeleg!", green(54))
	grade5 := leadIn("komma No fekk du ein 5-ar!", green(48))
	record := leadIn("komma Ny rekord!", big(56, 4))
	chase := leadIn("komma Rekordjakt", nil)
	electric := leadIn("komma Du er elektrisk!", blue(52, 0))
	kvintRhyme := leadIn("rim rein kvint", rhyme)
	terts, kvint := nameLine("stor ters"), nameLine("rein kvint")
	tritonus := nameLine("tritonus")

	cases := []struct {
		name     string
		set      func(g *Game)
		thinking float64 // seconds from the tones to the answer
		draw     float64 // the luck drawn
		points   int
		level    int        // the luck: 0 none, 1 Flott … 4 Jackpot
		said     []saidLine // the lead, if any, then the name, if said
	}{
		{name: "plain", draw: 0.5, points: 50,
			said: []saidLine{terts}},
		{name: "slow", thinking: 2, draw: 0.5, points: 30,
			said: []saidLine{terts}},
		{name: "too slow for speed", thinking: 5, draw: 0.5,
			points: 10, said: []saidLine{terts}},
		{name: "lesson, quick", draw: 0.5, points: 10,
			set:  func(g *Game) { g.mode = modeLesson },
			said: []saidLine{terts}},
		{name: "lesson, thought over", thinking: 2, draw: 0.5,
			points: 30, set: func(g *Game) { g.mode = modeLesson },
			said: []saidLine{terts}},
		{name: "combo", draw: 0.5, points: 150,
			set:  func(g *Game) { g.streak = 6 },
			said: []saidLine{terts}},
		{name: "golden", draw: 0.5, points: 100,
			set:  func(g *Game) { g.blitz.golden = true },
			said: []saidLine{terts}},
		{name: "too early for luck", draw: 0.001, points: 50,
			set:  func(g *Game) { g.right = 2 },
			said: []saidLine{terts}},
		{name: "jackpot", draw: 0.001, points: 500, level: 4,
			said: []saidLine{jackpot, terts}},
		{name: "rått", draw: 0.01, points: 250, level: 3,
			said: []saidLine{ratt, terts}},
		{name: "knallbra", draw: 0.02, points: 150, level: 2,
			said: []saidLine{knallbra, terts}},
		{name: "flott", draw: 0.04, points: 100, level: 1,
			said: []saidLine{flott, terts}},
		{name: "no luck past the chances", draw: 0.05, points: 50,
			said: []saidLine{terts}},
		{name: "endeleg over jackpot", draw: 0.001, points: 500,
			level: 4, set: struggles,
			said: []saidLine{endeleg, terts}},
		{name: "a better grade over jackpot", draw: 0.001,
			points: 500, level: 4, set: gradesUp,
			said: []saidLine{grade5, terts}},
		{name: "jackpot over gull", draw: 0.001, points: 2000,
			level: 4, set: func(g *Game) { g.streak = 10 },
			said: []saidLine{jackpot, terts}},
		{name: "gull over elektrisk", draw: 0.5, points: 200,
			set:  func(g *Game) { g.streak = 10 },
			said: []saidLine{leadIn("komma Gull!", nil), terts}},
		{name: "elektrisk", thinking: 1, draw: 0.5, points: 120,
			set:  func(g *Game) { g.streak = 8 },
			said: []saidLine{electric, terts}},
		{name: "elektrisk over rått", thinking: 1, draw: 0.01,
			points: 600, level: 3,
			set:  func(g *Game) { g.streak = 8 },
			said: []saidLine{electric, terts}},
		{name: "elektrisk once a run", thinking: 1, draw: 0.5,
			points: 120, set: func(g *Game) {
				g.streak = 8
				g.juice.electric = true
			}, said: []saidLine{terts}},
		{name: "not elektrisk when slow", thinking: 1.5, draw: 0.5,
			points: 105, set: func(g *Game) { g.streak = 8 },
			said: []saidLine{terts}},
		{name: "flott over the rhyme", draw: 0.04, points: 100,
			level: 1, set: func(g *Game) { g.q.choice = 1 },
			said: []saidLine{flott, kvint}},
		{name: "rhyme", draw: 0.5, points: 50,
			set:  func(g *Game) { g.q.choice = 1 },
			said: []saidLine{kvintRhyme, kvint}},
		{name: "rein kvint rhymes when known", draw: 0.5, points: 50,
			set: func(g *Game) {
				g.q.choice = 1
				g.juice.known = map[int]int{drill.R5: 5}
			}, said: []saidLine{kvintRhyme, kvint}},
		{name: "rhyme over a milestone", draw: 0.5, points: 50,
			set: func(g *Game) {
				g.q.choice = 1
				g.streak = 2
			}, said: []saidLine{leadIn("rim rein kvint", green(52)),
				kvint}},
		{name: "rhyme of a new shape", draw: 0.5, points: 50,
			set: func(g *Game) { g.q.choice = 2 },
			said: []saidLine{leadIn("rim tritonus", rhyme),
				tritonus}},
		{name: "known: no rhyme, no name", draw: 0.5, points: 50,
			set: func(g *Game) {
				g.q.choice = 2
				g.juice.known = map[int]int{drill.TT: 2}
			}},
		{name: "no rhyme in English", draw: 0.5, points: 50,
			set: func(g *Game) {
				g.q.choice = 1
				g.Tongue = localization.English
			}, said: []saidLine{kvint}},
		{name: "milestone", draw: 0.5, points: 100,
			set: func(g *Game) { g.streak = 5 },
			said: []saidLine{leadIn("komma Strålande!", green(52)),
				terts}},
		{name: "between milestones", draw: 0.5, points: 100,
			set:  func(g *Game) { g.streak = 4 },
			said: []saidLine{terts}},
		{name: "rekordjakt over a milestone", draw: 0.5, points: 50,
			set: func(g *Game) {
				blitzBest(300, 220)(g)
				g.streak = 2
			}, said: []saidLine{chase, terts}},
		{name: "new record", draw: 0.5, points: 50,
			set:  blitzBest(300, 290),
			said: []saidLine{record, terts}},
		{name: "new record over endeleg", draw: 0.001, points: 500,
			level: 4, set: func(g *Game) {
				blitzBest(300, 290)(g)
				struggles(g)
			}, said: []saidLine{record, terts}},
		{name: "a record too small to cheer", draw: 0.5, points: 50,
			set:  blitzBest(150, 140),
			said: []saidLine{terts}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := rightGame()
			if c.set != nil {
				c.set(g)
			}
			g.unlockAt = now - c.thinking
			score := g.juice.score
			luckDraw = func() float64 { return c.draw }

			g.onRight(g.q.choice, now)

			if got := g.juice.score - score; got != c.points {
				t.Errorf("points %d, want %d", got, c.points)
			}
			if n := len(g.juice.pops); n != 1 {
				t.Fatalf("%d points risen, want 1", n)
			}
			if got := g.juice.pops[0].level; got != c.level {
				t.Errorf("luck level %d, want %d", got, c.level)
			}
			checkSaid(t, g, spokenLines(g, now), c.said)
		})
	}
}

// rightGame is a game in free practice of three intervals, the first
// asked, three right so far and one of them in a row.
func rightGame() *Game {
	g := new(Game).wire()
	g.progress = &drill.Progress{Best: map[string]int{},
		Scores: map[string]int{}, VoiceOff: true}
	g.Tongue = localization.Nynorsk
	g.program, g.mode = -1, modeFree
	g.kind = drill.KindInterval
	g.lesson = drill.Lesson{Choices: []int{drill.S3, drill.R5, drill.TT}}
	g.mastery = map[string]*mastery{}
	g.right, g.streak = 3, 1
	return g
}

// checkSaid compares the lines flashed with those wanted.
func checkSaid(t *testing.T, g *Game, got, want []saidLine) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("said %v, want %v", got, want)
	}
	for i, w := range want {
		if !shownOf(g, w.key)[got[i].key] {
			t.Errorf("line %d %q, want a way of %q", i, got[i].key,
				w.key)
		}
		if got[i].style != w.style {
			t.Errorf("line %d style %+v, want %+v", i, got[i].style,
				w.style)
		}
	}
}

// spokenLines is what the voice flashes, line by line, of what is
// queued: the text shown and its style.
func spokenLines(g *Game, now float64) []saidLine {
	var out []saidLine
	for range 6 {
		g.voice.Update(now, func(text string, st voice.Style,
			_, _ float64) {
			out = append(out, saidLine{text, st})
		})
	}
	return out
}

// shownOf is every text the voice may show for a key: it says one of
// its ways at random.
func shownOf(g *Game, key string) map[string]bool {
	out := map[string]bool{}
	// no lead is a rank's name: no ranks needed
	for _, way := range voice.SpokenOf(key, nil) {
		out[g.Tongue.Tr(voice.ShownAs(way))] = true
	}
	return out
}
