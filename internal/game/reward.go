package game

import (
	"fmt"
	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/voice"
	"math/rand"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// What a right answer, a wrong one and the hidden tone bring: points,
// words, sparks and a buzz.

// onRight scores a right answer given with the button of the given choice.
func (g *Game) onRight(choice int, now float64) {
	j := &g.juice
	x, y := g.buttonCentre(choice)
	top := y
	if choice >= 0 && choice < len(g.buttons) {
		top = g.buttons[choice].Rect.Y
	}
	thinking := max(0, now-g.unlockAt)
	speed := int(speedPoints * max(0, 1-thinking/speedSeconds))
	if g.mode == modeLesson {
		// a lesson is for learning: there a right answer thought over is
		// worth more, not a quick one; quietly, only in the points
		speed = int(speedPoints * min(1, thinking/speedSeconds))
	}
	points := (basePoints + speed) * g.combo()
	if g.blitz.golden {
		points *= 2 // gold: double
	}
	// now and then, out of the blue, a right answer is worth more; not
	// before a few are got right in the run, so it feels earned, not given
	times, luck := 1, ""
	if g.right >= surpriseFrom {
		times, luck = surprise(rand.Float64())
	}
	points *= times
	j.gainLevel = luckLevel(luck)
	record, recordStart := g.gainQuiet(points, x, top-8, now)
	j.gainLevel = 0 // other points (a bonus, a star) are plain
	j.rightAt = now
	g.burst(x, y, 12, []rl.Color{look.Right, look.Shade(look.Right, 1.35)}, now)
	// the rhyme of the interval heard, said before its name (nynorsk and
	// bokmål only: in English it does not rhyme)
	shape := g.lesson.Choices[g.q.choice]
	if j.known == nil {
		j.known = map[int]int{}
	}
	rhyme := ""
	if g.kind == drill.KindInterval && g.Tongue != localization.English {
		rhyme = voice.Rhymes[g.shapeOf(g.q.choice).Name]
	}
	// one thing said before the name, with a comma, never two or three in
	// a row: a new record, else what this answer tells of learning
	// (Endeleg!, a better grade), else luck, gold, the rhyme, the chase of
	// the record, else the praise of a run (only its milestones have a
	// word). Until 2026-12-18 luck and gold came before the learning
	// words and often took their place: feedback that says something
	// about competence keeps the wish to learn, and random points do not
	// (Deci, Koestner & Ryan 1999; docs/learning-loop-research.md,
	// recommendation 2). To go back, move the Jackpot and Gull cases
	// above Endeleg.
	lead, style, onStart := "", voice.Style{Color: look.Star, Size: 40, Down: -60, Comma: true}, func() {}
	switch {
	case record == "Ny rekord!":
		// in Jackpot's mood: every colour, and the picture jumps
		lead, style.Size, style.Down, style.Level = record, 56, 0, 4
		onStart = func() {
			g.juice.joltAt = look.Seconds()
			recordStart()
		}
	case g.struggledWith(shape):
		// right at last on one usually got wrong (counted before
		// this answer, which record() adds after)
		lead, style.Color, style.Size, style.Down = "Endeleg!",
			look.Right, 54, 0
		onStart = func() {
			c := g.juice.flashC
			cs := []rl.Color{look.Right, look.Shade(look.Right, 1.35),
				look.Star}
			g.burst(c.X, c.Y, 28, cs, look.Seconds())
			buzz(hapticHeavy)
		}
	case g.gradeUp(shape) >= 2:
		// this answer lifts the shape's grade
		lead = fmt.Sprintf("No fekk du ein %d-ar!", g.gradeUp(shape))
		style.Color, style.Size, style.Down = look.Right, 48, 0
		onStart = func() {
			c := g.juice.flashC
			cs := []rl.Color{look.Right, look.Shade(look.Right, 1.35)}
			g.burst(c.X, c.Y, 20, cs, look.Seconds())
			buzz(hapticHeavy)
		}
	case luck == "Jackpot!":
		// ×10: the biggest, in every colour, and the picture jumps
		lead, style.Size, style.Down, style.Level = luck, 66, 0, 4
		onStart = func() {
			g.juice.joltAt = look.Seconds()
			c, at := g.juice.flashC, look.Seconds()
			all := []rl.Color{look.Star, look.Shade(look.Star, 1.3),
				look.Right, look.Blue, look.Wrong}
			gold := []rl.Color{look.Star,
				look.Shade(look.Star, 0.8)}
			g.burstWith(c.X, c.Y, 60, all, at, g.Twinkle)
			g.burst(c.X, c.Y, 40, gold, at+0.25)
			buzz(hapticHeavy)
		}
	case g.combo() == 4 && comboOf(g.streak-1) < 4:
		// the combo has just reached gold: the box turns to gold now
		lead, onStart = "Gull!", func() {
			gold := []rl.Color{look.Star,
				look.Shade(look.Star, 1.3),
				look.Shade(look.Star, 0.8)}
			g.burst(x, y, 24, gold, look.Seconds())
			buzz(hapticHeavy)
		}
	case electric(g.streak, thinking) && !j.electric:
		// rare: a long run, answered in a flash; once a run
		j.electric = true
		lead, style.Color, style.Size, style.Down = "Du er elektrisk!", look.Blue, 52, 0
		onStart = func() {
			c := g.juice.flashC
			g.burst(c.X, c.Y, 36, []rl.Color{look.Blue, look.Shade(look.Blue, 1.4), look.Star}, look.Seconds())
			buzz(hapticHeavy)
		}
	case luck == "Rått!":
		// ×5: blue and gold, a big cloud of sparks, the letters dance
		lead, style.Color, style.Size, style.Down = luck, look.Blue, 60, 0
		style.Level = 3
		onStart = func() {
			c := g.juice.flashC
			cs := []rl.Color{look.Blue, look.Shade(look.Blue, 1.4), look.Star,
				look.Shade(look.Star, 1.3)}
			g.burst(c.X, c.Y, 44, cs, look.Seconds())
			buzz(hapticHeavy)
		}
	case luck == "Knallbra!":
		// ×3: gold that beats once, sparks
		lead, style.Size, style.Down, style.Level = luck, 54, 0, 2
		onStart = func() {
			c := g.juice.flashC
			cs := []rl.Color{look.Star, look.Shade(look.Star, 1.3), look.Right}
			g.burst(c.X, c.Y, 28, cs, look.Seconds())
			buzz(hapticHeavy)
		}
	case luck == "Flott!":
		// ×2: a bigger gold word, a few sparks
		lead, style.Size, style.Down, style.Level = luck, 48, 0, 1
		onStart = func() {
			c := g.juice.flashC
			cs := []rl.Color{look.Star, look.Shade(look.Star, 1.3)}
			g.burst(c.X, c.Y, 10, cs, look.Seconds())
		}
	case rhyme != "" && (shape == drill.R5 || j.known[shape] < 2):
		// ×1: a word rhyming with the name, when the name is said:
		// «Fint, rein kvint.» always, the others while still new
		lead = rhyme
		style.Color, style.Size = look.Right, 40
		if g.streak >= 2 && praise(g.streak) != "" {
			// a milestone of the run keeps its sparks
			style.Size, style.Down = 52, 0
			green := []rl.Color{look.Right, look.Shade(look.Right, 1.35)}
			onStart = func() {
				c := g.juice.flashC
				g.burst(c.X, c.Y, 16, green, look.Seconds())
				buzz(hapticHeavy)
			}
		}
	case record == "Rekordjakt":
		lead = record
	case g.streak >= 2 && praise(g.streak) != "":
		lead, style.Color, style.Size, style.Down = praise(g.streak), look.Right, 52, 0
		onStart = func() {
			c := g.juice.flashC
			g.burst(c.X, c.Y, 16, []rl.Color{look.Right, look.Shade(look.Right, 1.35)}, look.Seconds())
			buzz(hapticHeavy)
		}
	}
	// a shape is named the first two times it is got right in a row; from
	// the third on, not, which saves time once it is known. Named again
	// after a miss, and whenever praise leads in, whose comma waits for the
	// name ("Fint, rein kvint." so always)
	j.known[shape]++
	named := lead != "" || j.known[shape] <= 2
	switch {
	case lead != "" && lead == rhyme:
		// «Ny pers, stor ters.»: said as one sentence with the name
		g.speak("rim "+g.shapeOf(g.q.choice).Name, style, onStart)
	case lead != "":
		g.speak("komma "+lead, style, onStart) // «Bra, rein kvint.»
	}
	buzz(hapticTick)
	// the praise came at once (above); then the name of what you heard,
	// and with the name the interval's two tones sound together
	if g.circle() {
		// the key named as its tonic chord sounds
		g.nameCircle(max(now+g.voice.Ahead(), now+0.15), look.Right)
		named = false
	} else if g.kind == drill.KindDegree {
		// no name said whole: the tone goes home to the tonic, each step
		// named as it sounds
		g.resolveDegree(g.q.tones[1], max(now+g.voice.Ahead(), now+0.15), look.Right)
		named = false
	}
	if g.kind == drill.KindInterval {
		at := max(now+g.voice.Ahead(), now+0.15)
		for _, t := range g.q.tones {
			g.Player.Load(t.midi)
			g.schedule = append(g.schedule, event{at: at, midi: t.midi})
		}
	}
	if named {
		g.speak(g.shapeOf(g.q.choice).Name, voice.Style{Color: look.Right, Size: 40, Down: 60})
	}
	if g.mode == modeBlitz {
		g.blitzRight(now)
	}
	if g.kind != drill.KindInterval {
		j.advanceAt = now + advanceRight*g.pace()
	}
}

// lastLife reports whether a wrong answer now ends the game: the run has
// one life left, about to be lost.
func (g *Game) lastLife() bool { return g.mode == modeBlitz && g.blitz.lives <= 1 }

// onWrong breaks the combo with a shake; word is what he says at once.
func (g *Game) onWrong(lost int, now float64, word string) {
	j := &g.juice
	if j.known != nil && g.q.choice >= 0 && g.q.choice < len(g.lesson.Choices) {
		j.known[g.lesson.Choices[g.q.choice]] = 0 // missed: named again until it is known again
	}
	j.shakeAt = now
	j.advanceAt = 0
	// a dry knock at once, and he says it with it, short and hard, as the
	// word flashes: whatever he was saying is cut off for it
	g.voice.Hush()
	g.Click.Play()
	g.speak(word, voice.Style{Color: look.Wrong, Size: 56, Down: -50})
	// the last life's wrong answer is taught like any other: the end
	// board waits for Neste (blitzNext)
	if lost >= 2 && !g.lastLife() {
		// he says so, and the words come as he does; not as the run
		// ends, when the combo goes with it
		g.speak("Kombo broten", voice.Style{Color: look.Muted, Size: 34})
	}
	if g.chosen >= 0 && g.lesson.Written() {
		// nothing to hear: he names what it was, as the staff shows it
		g.speak(g.shapeOf(g.q.choice).Name, voice.Style{Color: look.Right, Size: 40, Down: 60})
	} else if g.chosen >= 0 && !g.progress.CompareOff {
		g.speak("Høyr skilnaden", voice.Style{Color: look.Ink, Size: 32, Down: 60}) // and then the difference is played
	}
	buzz(hapticWrong)
}

// sayToneName is whether he says the hidden tone's name when the bonus
// round ends. Off since 2026-12-07: said as the next question comes, the
// name seemed to belong to that one. Kept for later.
const sayToneName = false

// onBonus scores the hidden tone's name and goes on after a moment.
func (g *Game) onBonus(state int, now float64) {
	j := &g.juice
	x, y := g.starCentre()
	// the name of the hidden tone flashes and is said: green when you had it,
	// red when you did not
	nameColor := look.Right
	if state == bonusWrong || state == bonusSkipped {
		nameColor = look.Wrong
	}
	// its name is written on its key, not on the staff, as he says it; or
	// at once, while he does not say it
	if sayToneName {
		g.speak(g.bonus.names[0], voice.Style{Color: nameColor, Size: 44, OnKey: true}, func() { g.bonus.namedAt = look.Seconds() })
	} else {
		g.bonus.namedAt = now
	}
	switch state {
	case bonusWon:
		g.gain(starPoints*g.combo(), x, y+40, now)
		// the star flies from the note up to the stars, the bank
		from := rl.NewVector2(g.bandCanvas.X+g.bandCanvas.Width/2, g.bandCanvas.Y+30)
		j.fliers = append(j.fliers, flier{from: from, to: rl.NewVector2(x, y), at: now})
		j.starLandAt = now + flightTime
		// at once, on the key: the glass rings and the star takes off; it
		// lands in the bank with a spray of its own, quietly
		g.burstWith(from.X, from.Y, 14, []rl.Color{look.Star, look.Shade(look.Star, 1.3)}, now, g.Twinkle)
		g.burstWith(x, y, 10, []rl.Color{look.Star, look.Shade(look.Star, 1.3)}, now+flightTime, nil)
		buzz(hapticHeavy)
		// he says so only when he has nothing else to say: after praise it
		// would come long after the star
		if !g.voice.Busy(now) {
			g.speak("Stjerne!", voice.Style{Color: look.Star, Size: 36, Down: -60})
		}
	case bonusSlow:
		g.gain(slowPoints*g.combo(), x, y+40, now)
	}
	j.advanceAt = now + advanceRight*g.pace()
	if state == bonusWrong {
		j.advanceAt = now + advanceTone*g.pace()
	}
}
