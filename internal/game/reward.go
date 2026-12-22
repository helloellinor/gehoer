package game

import (
	"fmt"
	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/praise"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// What a right answer, a wrong one and the hidden tone bring: points,
// words, sparks and a buzz. What a right answer is worth, and which word
// leads its praise, is decided in internal/praise; here it is shown.

// onRight scores a right answer given with the button of the given choice.
func (g *Game) onRight(choice int, now float64) {
	j := &g.juice
	x, y := g.buttonCentre(choice)
	top := y
	if choice >= 0 && choice < len(g.buttons) {
		top = g.buttons[choice].Rect.Y
	}
	thinking := max(0, now-g.unlockAt)
	points, luck := praise.ScoreRight(praise.Answer{
		Thinking: thinking,
		Lesson:   g.mode == modeLesson,
		Streak:   g.streak,
		Right:    g.right,
	}, luckDraw)
	j.gainLevel = int(luck) // the points rise in its mood
	record, recordStart := g.gainQuiet(points, x, top-8, now)
	j.gainLevel = 0 // other points (a bonus, a star) are plain
	j.rightAt = now
	g.burst(x, y, 12, []rl.Color{look.Right, look.Shade(look.Right, 1.35)},
		now)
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
	// one thing said before the name, with a comma (praise.LeadOrder)
	m := g.rightMoment(shape, thinking, luck, record, rhyme)
	lead := praise.PickLead(m)
	text, style, onStart := g.leadEffect(lead, m, rhyme, x, y, recordStart)
	// a shape is named the first two times it is got right in a row; from
	// the third on, not, which saves time once it is known. Named again
	// after a miss, and whenever praise leads in, whose comma waits for the
	// name ("Fint, rein kvint." so always)
	j.known[shape]++
	named := lead != praise.LeadNone || j.known[shape] <= 2
	switch {
	case lead == praise.LeadRhyme:
		// «Ny pers, stor ters.»: said as one sentence with the name
		g.speak("rim "+g.shapeOf(g.q.choice).Name, style, onStart)
	case lead != praise.LeadNone:
		g.speak("komma "+text, style, onStart) // «Bra, rein kvint.»
	}
	buzz(hapticTick)
	// the praise came at once (above); then the name of what you heard,
	// and with the name the interval's two tones sound together
	at := max(now+g.Voice.Ahead(), now+0.15)
	if g.circle() {
		// the key named as its tonic chord sounds
		g.nameCircle(at, look.Right)
		named = false
	} else if g.kind == drill.KindDegree {
		// no name said whole: the tone goes home to the tonic, each
		// step named as it sounds
		g.resolveDegree(g.q.tones[1], at, look.Right)
		named = false
	}
	if g.kind == drill.KindInterval {
		for _, t := range g.q.tones {
			g.Player.Load(t.midi)
			g.schedule = append(g.schedule,
				event{at: at, midi: t.midi})
		}
	}
	if named {
		g.speak(g.shapeOf(g.q.choice).Name,
			voice.Style{Color: look.Right, Size: 40, Down: 60})
	}
	if g.mode == modeBlitz {
		g.blitzRight(now)
	}
	if g.kind != drill.KindInterval {
		j.advanceAt = now + advanceRight*g.pace()
	}
}

// rightMoment is what the game knows of a right answer when its lead is
// picked: record is what gainQuiet had to say of its points, rhyme the
// word rhyming with the shape's name, or "".
func (g *Game) rightMoment(shape int, thinking float64, luck praise.Luck,
	record, rhyme string) praise.Moment {
	return praise.Moment{
		Record: record == "Ny rekord!",
		Chase:  record == "Rekordjakt",
		// counted before this answer, which record() adds after
		Struggled:    g.struggledWith(shape),
		GradeUp:      g.gradeUp(shape),
		Luck:         luck,
		Streak:       g.streak,
		Thinking:     thinking,
		ElectricSaid: g.juice.electric,
		// «Fint, rein kvint.» always, the others while still new
		Rhyme: rhyme != "" &&
			(shape == drill.Perf5 || g.juice.known[shape] < 2),
	}
}

// leadEffect is how a lead is shown as it is said: its text, the style
// it flashes in, and the sparks and buzz that come with it. (x, y) is
// the middle of the button answered; recordStart, the sparks of a new
// record (gainQuiet).
func (g *Game) leadEffect(lead praise.Lead, m praise.Moment, rhyme string,
	x, y float32, recordStart func()) (text string, style voice.Style,
	onStart func()) {
	style = voice.Style{Color: look.Star, Size: 40, Down: -60,
		Comma: true}
	onStart = func() {}
	// sparks from the flash, then a heavy buzz
	sparks := func(n int, cs ...rl.Color) func() {
		return func() {
			c := g.juice.flashCentre
			g.burst(c.X, c.Y, n, cs, look.Seconds())
			buzz(hapticHeavy)
		}
	}
	green := []rl.Color{look.Right, look.Shade(look.Right, 1.35)}
	switch lead {
	case praise.LeadRecord:
		// in Jackpot's mood: every colour, and the picture jumps
		text = "Ny rekord!"
		style.Size, style.Down, style.Level = 56, 0, 4
		onStart = func() {
			g.juice.joltAt = look.Seconds()
			recordStart()
		}
	case praise.LeadAtLast:
		// right at last on one usually got wrong
		text = "Endeleg!"
		style.Color, style.Size, style.Down = look.Right, 54, 0
		onStart = sparks(28, look.Right, look.Shade(look.Right, 1.35),
			look.Star)
	case praise.LeadGradeUp:
		// this answer lifts the shape's grade
		text = fmt.Sprintf("No fekk du ein %d-ar!", m.GradeUp)
		style.Color, style.Size, style.Down = look.Right, 48, 0
		onStart = sparks(20, green...)
	case praise.LeadJackpot:
		// ×10: the biggest, in every colour, and the picture jumps
		text = m.Luck.Word()
		style.Size, style.Down, style.Level = 66, 0, 4
		onStart = func() {
			g.juice.joltAt = look.Seconds()
			c, at := g.juice.flashCentre, look.Seconds()
			all := []rl.Color{look.Star, look.Shade(look.Star, 1.3),
				look.Right, look.Blue, look.Wrong}
			gold := []rl.Color{look.Star,
				look.Shade(look.Star, 0.8)}
			g.burstWith(c.X, c.Y, 60, all, at, g.Twinkle)
			g.burst(c.X, c.Y, 40, gold, at+0.25)
			buzz(hapticHeavy)
		}
	case praise.LeadGold:
		// the combo has just reached gold: the box turns to gold now
		text = "Gull!"
		onStart = func() {
			gold := []rl.Color{look.Star,
				look.Shade(look.Star, 1.3),
				look.Shade(look.Star, 0.8)}
			g.burst(x, y, 24, gold, look.Seconds())
			buzz(hapticHeavy)
		}
	case praise.LeadElectric:
		// rare: a long run, answered in a flash; once a run
		g.juice.electric = true
		text = "Du er elektrisk!"
		style.Color, style.Size, style.Down = look.Blue, 52, 0
		onStart = sparks(36, look.Blue, look.Shade(look.Blue, 1.4),
			look.Star)
	case praise.LeadFive:
		// ×5: blue and gold, a big cloud of sparks, the letters dance
		text = m.Luck.Word()
		style.Color, style.Size, style.Down = look.Blue, 60, 0
		style.Level = 3
		onStart = sparks(44, look.Blue, look.Shade(look.Blue, 1.4),
			look.Star, look.Shade(look.Star, 1.3))
	case praise.LeadTriple:
		// ×3: gold that beats once, sparks
		text = m.Luck.Word()
		style.Size, style.Down, style.Level = 54, 0, 2
		onStart = sparks(28, look.Star, look.Shade(look.Star, 1.3),
			look.Right)
	case praise.LeadDouble:
		// ×2: a bigger gold word, a few sparks, no buzz
		text = m.Luck.Word()
		style.Size, style.Down, style.Level = 48, 0, 1
		onStart = func() {
			c := g.juice.flashCentre
			cs := []rl.Color{look.Star, look.Shade(look.Star, 1.3)}
			g.burst(c.X, c.Y, 10, cs, look.Seconds())
		}
	case praise.LeadRhyme:
		// ×1: a word rhyming with the name, when the name is said
		text = rhyme
		style.Color, style.Size = look.Right, 40
		if praise.Cheer(m.Streak) != "" {
			// a milestone of the run keeps its sparks
			style.Size, style.Down = 52, 0
			onStart = sparks(16, green...)
		}
	case praise.LeadChase:
		text = "Rekordjakt"
	case praise.LeadMilestone:
		text = praise.Cheer(m.Streak)
		style.Color, style.Size, style.Down = look.Right, 52, 0
		onStart = sparks(16, green...)
	}
	return text, style, onStart
}

// lastLife reports whether a wrong answer now ends the game: the run has
// one life left, about to be lost.
func (g *Game) lastLife() bool {
	return g.mode == modeBlitz && g.blitz.lives <= 1
}

// onWrong breaks the combo with a shake; word is what he says at once.
func (g *Game) onWrong(lost int, now float64, word string) {
	j := &g.juice
	if j.known != nil && g.q.choice >= 0 &&
		g.q.choice < len(g.lesson.Choices) {
		// missed: named again until it is known again
		j.known[g.lesson.Choices[g.q.choice]] = 0
	}
	j.shakeAt = now
	j.advanceAt = 0
	// a dry knock at once, and he says it with it, short and hard, as the
	// word flashes: whatever he was saying is cut off for it
	g.Voice.Hush()
	g.Click.Play()
	g.speak(word, voice.Style{Color: look.Wrong, Size: 56, Down: -50})
	// the last life's wrong answer is taught like any other: the end
	// board waits for Neste (blitzNext)
	if praise.Combo(lost) > 1 && !g.lastLife() {
		// he says so, and the words come as he does; not as the run
		// ends, when the combo goes with it
		g.speak("Kombo broten",
			voice.Style{Color: look.Muted, Size: 34})
	}
	if g.chosen >= 0 && g.lesson.Written() {
		// nothing to hear: he names what it was, as the staff shows it
		g.speak(g.shapeOf(g.q.choice).Name,
			voice.Style{Color: look.Right, Size: 40, Down: 60})
	} else if g.chosen >= 0 && !g.Progress.CompareOff {
		// and then the difference is played
		g.speak("Høyr skilnaden",
			voice.Style{Color: look.Ink, Size: 32, Down: 60})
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
	// the name of the hidden tone flashes and is said: green when you had
	// it, red when you did not
	nameColor := look.Right
	if state == bonusWrong || state == bonusSkipped {
		nameColor = look.Wrong
	}
	// its name is written on its key, not on the staff, as he says it; or
	// at once, while he does not say it
	if sayToneName {
		g.speak(g.bonus.names[0],
			voice.Style{Color: nameColor, Size: 44, OnKey: true},
			func() { g.bonus.namedAt = look.Seconds() })
	} else {
		g.bonus.namedAt = now
	}
	switch state {
	case bonusWon:
		x, y := g.starCentre()
		g.gain(praise.StarPoints*g.combo(), x, y+40, now)
		// the star flies from the note up to the stars, the bank
		from := rl.NewVector2(g.bandCanvas.X+g.bandCanvas.Width/2,
			g.bandCanvas.Y+30)
		j.fliers = append(j.fliers,
			flier{from: from, to: rl.NewVector2(x, y), at: now})
		j.starLandAt = now + flightTime
		// at once, on the key: the glass rings and the star takes
		// off; it lands in the bank with a spray of its own, quietly
		gold := []rl.Color{look.Star, look.Shade(look.Star, 1.3)}
		g.burstWith(from.X, from.Y, 14, gold, now, g.Twinkle)
		g.burstWith(x, y, 10, gold, now+flightTime, nil)
		buzz(hapticHeavy)
		// he says so only when he has nothing else to say: after
		// praise it would come long after the star
		if !g.Voice.Busy(now) {
			g.speak("Stjerne!", voice.Style{Color: look.Star,
				Size: 36, Down: -60})
		}
	case bonusSlow:
		x, y := g.starCentre()
		g.gain(praise.SlowPoints*g.combo(), x, y+40, now)
	}
	j.advanceAt = now + advanceRight*g.pace()
	if state == bonusWrong {
		j.advanceAt = now + advanceTone*g.pace()
	}
}
