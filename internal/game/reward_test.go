package game

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/praise"
	"gehoer/internal/quiz"
	"gehoer/internal/sound"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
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
	drill.BuildShapes()

	// the stor ters asked: usually got wrong, or a right answer lifts
	// its grade from a 4 to a 5
	thirdKey := drill.MedalKey(drill.KindInterval, drill.Maj3, false)
	struggles := func(g *Game) {
		g.mastery[thirdKey] = &drill.Mastery{
			Recent: []bool{false, false, false, true}}
	}
	gradesUp := func(g *Game) {
		g.mastery[thirdKey] = &drill.Mastery{Recent: []bool{false,
			true, true, true, true, true, true, true, false, false}}
	}
	blitzBest := func(best, score int) func(g *Game) {
		return func(g *Game) {
			g.q.mode = modeBlitz
			g.juice.Best, g.juice.Score = best, score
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
	sann := leadIn("komma Sånn, ja!", green(52))
	earned := func(set func(g *Game)) func(g *Game) {
		return func(g *Game) {
			g.right, g.streak = 7, 4 // big praise has rested
			set(g)
		}
	}
	missed := func(g *Game) {
		g.mastery[thirdKey] = &drill.Mastery{
			Recent: []bool{true, true, false}}
	}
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
		{name: "after a miss", draw: 0.5, points: 50,
			said: []saidLine{sann, terts}},
		{name: "slow", thinking: 2, draw: 0.5, points: 30,
			said: []saidLine{sann, terts}},
		{name: "warm words first", draw: 0.5, points: 50,
			set: func(g *Game) {
				struggles(g)
				g.q.Choice, g.streak = 0, 2
				g.juice.warmed, g.juice.bigAt = false, 0
			}, said: []saidLine{sann, terts}},
		{name: "fast", thinking: 1, draw: 0.5, points: 80,
			set: earned(func(*Game) {}),
			said: []saidLine{leadIn("komma Fantastisk!", green(52)),
				terts}},
		{name: "fast, in a lesson", thinking: 1, draw: 0.5, points: 40,
			set:  earned(func(g *Game) { g.q.mode = modeLesson }),
			said: []saidLine{terts}},
		{name: "missed last time", thinking: 2, draw: 0.5, points: 60,
			set: earned(missed),
			said: []saidLine{leadIn("komma Strålande!", green(52)),
				terts}},
		{name: "big praise rests", thinking: 1, draw: 0.5, points: 80,
			set: func(g *Game) {
				missed(g)
				g.right, g.streak = 6, 4
			}, said: []saidLine{terts}},
		{name: "the fourth run is counted", draw: 0.5, points: 100,
			set: func(g *Game) {
				g.streak, g.praisedRuns = 3, 3
			}, said: []saidLine{leadIn("komma Tre på rad!", green(52)),
				terts}},
		{name: "too slow for speed", thinking: 5, draw: 0.5,
			points: 10, said: []saidLine{sann, terts}},
		{name: "lesson, quick", draw: 0.5, points: 10,
			set:  func(g *Game) { g.q.mode = modeLesson },
			said: []saidLine{sann, terts}},
		{name: "lesson, thought over", thinking: 2, draw: 0.5,
			points: 30,
			set:    func(g *Game) { g.q.mode = modeLesson },
			said:   []saidLine{sann, terts}},
		{name: "combo", draw: 0.5, points: 150,
			set:  func(g *Game) { g.streak = 6 },
			said: []saidLine{terts}},
		{name: "too early for luck", draw: 0.001, points: 50,
			set:  func(g *Game) { g.right = 2 },
			said: []saidLine{sann, terts}},
		{name: "jackpot", draw: 0.001, points: 500, level: 4,
			said: []saidLine{jackpot, terts}},
		{name: "rått", draw: 0.01, points: 250, level: 3,
			said: []saidLine{ratt, terts}},
		{name: "knallbra", draw: 0.02, points: 150, level: 2,
			said: []saidLine{knallbra, terts}},
		{name: "flott", draw: 0.04, points: 100, level: 1,
			said: []saidLine{flott, terts}},
		{name: "no luck past the chances", draw: 0.05, points: 50,
			said: []saidLine{sann, terts}},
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
			level: 1, set: func(g *Game) { g.q.Choice = 1 },
			said: []saidLine{flott, kvint}},
		{name: "rhyme", draw: 0.5, points: 50,
			set:  func(g *Game) { g.q.Choice = 1 },
			said: []saidLine{kvintRhyme, kvint}},
		{name: "rein kvint rhymes when known", draw: 0.5, points: 50,
			set: func(g *Game) {
				g.q.Choice = 1
				g.juice.known = map[int]int{drill.Perf5: 5}
			}, said: []saidLine{kvintRhyme, kvint}},
		{name: "rhyme over a milestone", draw: 0.5, points: 50,
			set: func(g *Game) {
				g.q.Choice = 1
				g.streak = 2
			}, said: []saidLine{leadIn("rim rein kvint", green(52)),
				kvint}},
		{name: "rhyme of a new shape", draw: 0.5, points: 50,
			set: func(g *Game) { g.q.Choice = 2 },
			said: []saidLine{leadIn("rim tritonus", rhyme),
				tritonus}},
		{name: "known: no rhyme, no name", draw: 0.5, points: 100,
			set: func(g *Game) {
				g.q.Choice, g.streak = 2, 4
				g.juice.known = map[int]int{drill.Tritone: 2}
			}},
		{name: "no rhyme in English", draw: 0.5, points: 50,
			set: func(g *Game) {
				g.q.Choice = 1
				g.Tongue = localization.English
			}, said: []saidLine{sann, kvint}},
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
			said: []saidLine{sann, terts}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := rightGame()
			if c.set != nil {
				c.set(g)
			}
			g.q.unlockAt = now - c.thinking
			score := g.juice.Score
			luckDraw = func() float64 { return c.draw }

			g.onRight(g.q.Choice, now)

			if got := g.juice.Score - score; got != c.points {
				t.Errorf("points %d, want %d", got, c.points)
			}
			if n := len(g.stage.Popups); n != 1 {
				t.Fatalf("%d points risen, want 1", n)
			}
			if got := g.stage.Popups[0].Level; got != c.level {
				t.Errorf("luck level %d, want %d", got, c.level)
			}
			checkSaid(t, g, spokenLines(g, now), c.said)
		})
	}

	// every lead once more, for what is seen, heard and felt as it is
	// said: the sparks, from the flash or from the button answered
	flash := rl.NewVector2(111, 222)
	button := rl.NewVector2(look.ScreenWidth/2, look.ScreenHeight/2)
	gold, light := look.Star, look.Shade(look.Star, 1.3)
	dark := look.Shade(look.Star, 0.8)
	blues := []rl.Color{look.Blue, look.Shade(look.Blue, 1.4), gold}
	greens := []rl.Color{look.Right, look.Shade(look.Right, 1.35)}
	streak := func(n int) func(g *Game) {
		return func(g *Game) { g.streak = n }
	}
	leads := []struct {
		lead     praise.Lead
		set      func(g *Game)
		thinking float64
		draw     float64
		said     saidLine
		shown    leadShown
	}{
		{lead: praise.LeadNone, draw: 0.5, set: streak(4),
			said: terts},
		{lead: praise.LeadEarned, draw: 0.5, set: earned(missed),
			thinking: 2,
			said:     leadIn("komma Strålande!", green(52)),
			shown: leadShown{showers: []shower{{16, flash, now,
				greens}}, sounds: "pop", heavy: true}},
		{lead: praise.LeadRecord, draw: 0.5,
			set: blitzBest(300, 290), said: record,
			shown: leadShown{showers: []shower{{24, flash, now,
				[]rl.Color{gold, look.Shade(gold, 1.25)}}},
				sounds: "pop", heavy: true, jolt: true}},
		{lead: praise.LeadAtLast, draw: 0.5, set: struggles,
			said: endeleg,
			shown: leadShown{showers: []shower{{28, flash, now,
				append([]rl.Color{gold}, greens...)}},
				sounds: "pop", heavy: true}},
		{lead: praise.LeadGradeUp, draw: 0.5, set: gradesUp,
			said: grade5,
			shown: leadShown{showers: []shower{{20, flash, now,
				greens}}, sounds: "pop", heavy: true}},
		{lead: praise.LeadJackpot, draw: 0.001, said: jackpot,
			shown: leadShown{showers: []shower{
				{60, flash, now, []rl.Color{gold, light,
					look.Right, look.Blue, look.Wrong}},
				{40, flash, now + 0.25,
					[]rl.Color{gold, dark}}},
				sounds: "twinkle pop later",
				heavy:  true, jolt: true}},
		{lead: praise.LeadGold, draw: 0.5, set: streak(10),
			said: leadIn("komma Gull!", nil),
			shown: leadShown{showers: []shower{{24, button, now,
				[]rl.Color{gold, light, dark}}},
				sounds: "pop", heavy: true}},
		{lead: praise.LeadElectric, thinking: 1, draw: 0.5,
			set: streak(8), said: electric,
			shown: leadShown{showers: []shower{{36, flash, now,
				blues}}, sounds: "pop", heavy: true,
				electric: true}},
		{lead: praise.LeadFive, draw: 0.01, said: ratt,
			shown: leadShown{showers: []shower{{44, flash, now,
				append([]rl.Color{light}, blues...)}},
				sounds: "pop", heavy: true}},
		{lead: praise.LeadTriple, draw: 0.02, said: knallbra,
			shown: leadShown{showers: []shower{{28, flash, now,
				[]rl.Color{gold, light, look.Right}}},
				sounds: "pop", heavy: true}},
		{lead: praise.LeadDouble, draw: 0.04, said: flott,
			// the one that does not buzz
			shown: leadShown{showers: []shower{{10, flash, now,
				[]rl.Color{gold, light}}}, sounds: "pop"}},
		{lead: praise.LeadRhyme, draw: 0.5, said: kvintRhyme,
			set: func(g *Game) { g.q.Choice = 1 }},
		{lead: praise.LeadRhyme, draw: 0.5, // over a milestone
			set: func(g *Game) {
				g.q.Choice = 1
				g.streak = 2
			}, said: leadIn("rim rein kvint", green(52)),
			shown: leadShown{showers: []shower{{16, flash, now,
				greens}}, sounds: "pop", heavy: true}},
		{lead: praise.LeadChase, draw: 0.5,
			set: blitzBest(300, 220), said: chase},
		{lead: praise.LeadMilestone, draw: 0.5, set: streak(5),
			said: leadIn("komma Strålande!", green(52)),
			shown: leadShown{showers: []shower{{16, flash, now,
				greens}}, sounds: "pop", heavy: true}},
	}
	tried := map[praise.Lead]bool{}
	for _, c := range leads {
		tried[c.lead] = true
		t.Run(fmt.Sprintf("lead %d %s", c.lead, c.said.key),
			func(t *testing.T) {
				luckDraw = func() float64 { return c.draw }
				checkShown(t, func() *Game {
					g := rightGame()
					if c.set != nil {
						c.set(g)
					}
					g.q.unlockAt = now - c.thinking
					g.stage.FlashCentre = flash
					return g
				}, now, c.said, c.shown)
			})
	}
	for _, lead := range praise.LeadOrder {
		if !tried[lead] {
			t.Errorf("lead %d has no case", lead)
		}
	}
}

// At ×3 «Knallbra!» and «Trippel!» take turns, whatever is praised
// between them and also from one run to the next: ×3 is too rare to come
// twice in most runs.
func TestTripleTakesTurns(t *testing.T) {
	seconds, draw := look.Seconds, luckDraw
	defer func() { look.Seconds, luckDraw = seconds, draw }()
	const now = 10.0
	look.Seconds = func() float64 { return now }
	drill.BuildShapes()
	const triple, double = 0.02, 0.04 // draws that give ×3 and ×2

	for _, c := range []struct {
		tongue          *localization.Language
		first, second   string
		between, record string
	}{
		{localization.Nynorsk, "Knallbra,", "Trippel,",
			"Flott,", "Ny rekord,"},
		{localization.Bokmal, "Knallbra,", "Trippel,",
			"Flott,", "Ny rekord,"},
		{localization.English, "Awesome,", "Triple,",
			"Great,", "New record,"},
	} {
		g := rightGame()
		g.Tongue = c.tongue
		answer := func(drawn float64, want string, level int) {
			t.Helper()
			luckDraw = func() float64 { return drawn }
			g.q.unlockAt = now
			g.onRight(g.q.Choice, now)
			lines := spokenLines(g, now)
			ok := len(lines) > 0 && lines[0].key == want
			if want == c.record {
				// said in more ways than one
				ok = len(lines) > 0 && shownOf(g,
					"komma Ny rekord!")[lines[0].key]
			}
			if !ok {
				t.Fatalf("said %v, want %q first", lines, want)
			}
			if got := lines[0].style.Level; got != level {
				t.Errorf("%q in mood %d, want %d", want, got,
					level)
			}
		}
		answer(triple, c.first, 2)
		answer(triple, c.second, 2)
		answer(double, c.between, 1)
		answer(triple, c.first, 2)
		// ×3 under a new record: another lead, so nobody's turn
		g.q.mode = modeBlitz
		g.juice.Best, g.juice.Score = 300, 290
		answer(triple, c.record, 4)
		g.beginRun(modeFree, g.program, g.lessonNo)
		g.right, g.streak = 3, 1
		answer(triple, c.second, 2)
	}
}

// shower is a burst of sparks: how many, from where, when, and in which
// colours.
type shower struct {
	n       int
	from    rl.Vector2
	at      float64
	colours []rl.Color
}

// leadShown is what comes with a lead as it is said, after the green
// sparks, the pop and the tick that every right answer has at once.
type leadShown struct {
	showers  []shower
	sounds   string
	heavy    bool // a heavy buzz
	jolt     bool // the picture jumps
	electric bool // «Du er elektrisk!» is noted as said
}

// checkShown gives a right answer in each of some new games, so many that
// every colour drawn at random has come, and compares.
func checkShown(t *testing.T, newGame func() *Game, now float64,
	said saidLine, want leadShown) {
	t.Helper()
	was, heard := platform, sound.Heard
	defer func() { platform, sound.Heard = was, heard }()

	colours := make([]map[rl.Color]bool, len(want.showers))
	for i := range colours {
		colours[i] = map[rl.Color]bool{}
	}
	for range 20 {
		g := newGame()
		felt := new(fakePlatform)
		platform = felt.Platform()
		g.Pop, g.Twinkle = new(sound.Clip), new(sound.Clip)
		clips := map[*sound.Clip]string{
			g.Pop: "pop", g.Twinkle: "twinkle"}
		var sounds []string
		sound.Heard = func(c *sound.Clip) {
			sounds = append(sounds, clips[c])
		}

		g.onRight(g.q.Choice, now)

		// at once: only what every right answer has
		if n := len(g.stage.Sparks); n != 12 {
			t.Fatalf("%d sparks at once, want 12", n)
		}
		if !slices.Equal(sounds, []string{"pop"}) ||
			!slices.Equal(felt.haptics, []int{hapticTick}) ||
			g.stage.JoltAt != 0 {
			t.Fatalf("at once: sounds %v, buzzes %v, jolt at %v",
				sounds, felt.haptics, g.stage.JoltAt)
		}
		if g.juice.electric != want.electric {
			t.Fatalf("electric %v", g.juice.electric)
		}

		lines := spokenLines(g, now)
		if len(lines) == 0 {
			t.Fatal("nothing said")
		}
		checkSaid(t, g, lines[:1], []saidLine{said})
		for _, later := range g.stage.Due {
			sounds = append(sounds, clips[later.Clip], "later")
		}
		if got := strings.Join(sounds[1:], " "); got != want.sounds {
			t.Fatalf("sounds %q, want %q", got, want.sounds)
		}
		buzzes := []int{hapticTick}
		if want.heavy {
			buzzes = append(buzzes, hapticHeavy)
		}
		if !slices.Equal(felt.haptics, buzzes) {
			t.Fatalf("buzzes %v, want %v", felt.haptics, buzzes)
		}
		if got := g.stage.JoltAt == now; got != want.jolt {
			t.Fatalf("jolt %v, want %v", got, want.jolt)
		}

		sparks := g.stage.Sparks[12:]
		for i, w := range want.showers {
			if len(sparks) < w.n {
				t.Fatalf("shower %d: %d sparks left, want %d",
					i, len(sparks), w.n)
			}
			for _, s := range sparks[:w.n] {
				if s.X != w.from.X || s.Y != w.from.Y ||
					s.At != w.at {
					t.Fatalf("shower %d: a spark from "+
						"%v, %v at %v, want %v at %v",
						i, s.X, s.Y, s.At, w.from, w.at)
				}
				colours[i][s.Colour] = true
			}
			sparks = sparks[w.n:]
		}
		if len(sparks) > 0 {
			t.Fatalf("%d sparks too many", len(sparks))
		}
	}
	for i, w := range want.showers {
		wanted := map[rl.Color]bool{}
		for _, c := range w.colours {
			wanted[c] = true
		}
		if !maps.Equal(colours[i], wanted) {
			t.Errorf("shower %d in %v, want %v", i, colours[i],
				wanted)
		}
	}
}

// rightGame is a game in free practice of three intervals, the first
// asked, three right so far and one of them in a row.
func rightGame() *Game {
	g := new(Game).wire()
	g.Progress = &drill.Progress{Best: map[string]int{},
		Scores: map[string]int{}, VoiceOff: true}
	g.Tongue = localization.Nynorsk
	g.program, g.q.mode = -1, modeFree
	g.q.setKind(quiz.Asked{Kind: drill.KindInterval})
	g.q.lesson = drill.Lesson{Choices: []int{drill.Maj3, drill.Perf5,
		drill.Tritone}}
	g.mastery = map[string]*drill.Mastery{}
	g.right, g.streak = 3, 1
	// its warm words are said, and big praise was given just now
	g.juice.warmed, g.juice.lastLead = true, praise.LeadMilestone
	g.juice.bigAt = 3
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
		g.Voice.Update(now, func(text string, st voice.Style,
			_, _ float64) {
			st.Wait = false // every line has it, the voice off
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
