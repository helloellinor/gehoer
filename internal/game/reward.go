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

// onRight is all that a right answer sets off, given with the button of
// the given choice: the points rise and the button sparks at once, he
// praises it, and the tones sound with the name of what was heard.
func (g *Game) onRight(choice int, now float64) {
	j := &g.juice
	x, y := g.buttonCentre(choice)
	m := g.scoreRight(choice, now)
	j.rightAt = now
	g.burst(x, y, 12, []rl.Color{look.Right, look.Shade(look.Right, 1.35)},
		now)
	// one thing said before the name, with a comma (praise.LeadOrder)
	lead := praise.PickLead(m)
	if lead == praise.LeadElectric {
		j.electric = true // once a run
	}
	named := g.sayRight(lead, m, rl.NewVector2(x, y))
	buzz(hapticTick)
	g.soundRight(named, now)
	if g.mode == modeBlitz {
		g.blitzRight(now)
	}
	if g.kind != drill.KindInterval {
		j.advanceAt = now + advanceRight*g.pace()
	}
}

// scoreRight gives the points, which rise from the button of the choice,
// and tells what is known of the answer, to praise it by.
func (g *Game) scoreRight(choice int, now float64) praise.Moment {
	x, top := g.buttonCentre(choice)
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
	g.juice.gainLevel = int(luck) // the points rise in its mood
	news := g.gainQuiet(points, x, top-8, now)
	g.juice.gainLevel = 0 // other points (a bonus, a star) are plain
	return g.rightMoment(thinking, luck, news)
}

// sayRight says the lead, which flashes with its sparks (leadLooks).
// button is the middle of the button answered. It reports whether the
// name of what was heard is to be said after it.
func (g *Game) sayRight(lead praise.Lead, m praise.Moment,
	button rl.Vector2) (named bool) {
	shown := leadLooks[lead]
	if lead == praise.LeadRhyme && praise.Cheer(m.Streak) != "" {
		// a milestone of the run keeps its look and its sparks
		shown = leadLooks[praise.LeadMilestone]
	}
	onStart := func() {
		if shown.sparks != nil {
			shown.sparks(g, button)
		}
	}
	switch lead {
	case praise.LeadNone:
	case praise.LeadRhyme:
		// «Ny pers, stor ters.»: said as one sentence with the name
		g.speak("rim "+g.shapeOf(g.q.choice).Name, shown.style, onStart)
	default: // «Bra, rein kvint.»
		g.speak("komma "+shown.text(m), shown.style, onStart)
	}
	// a shape is named the first two times it is got right in a row; from
	// the third on, not, which saves time once it is known. Named again
	// after a miss, and whenever praise leads in, whose comma waits for the
	// name ("Fint, rein kvint." so always)
	j, shape := &g.juice, g.lesson.Choices[g.q.choice]
	if j.known == nil {
		j.known = map[int]int{}
	}
	j.known[shape]++
	return lead != praise.LeadNone || j.known[shape] <= 2
}

// soundRight sounds what was heard once more when the praise is said, and
// says its name with it, if it is to be named.
func (g *Game) soundRight(named bool, now float64) {
	// the praise came at once (sayRight); then the name of what you heard,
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
			g.Player.Load(t.Midi)
			g.schedule = append(g.schedule,
				event{at: at, midi: t.Midi})
		}
	}
	if named {
		g.speak(g.shapeOf(g.q.choice).Name,
			voice.Style{Color: look.Right, Size: 40, Down: 60})
	}
}

// rightMoment is what the game knows of a right answer when its lead is
// picked: news is what its points had to tell of the record.
func (g *Game) rightMoment(thinking float64, luck praise.Luck,
	news praise.News) praise.Moment {
	shape := g.lesson.Choices[g.q.choice]
	// the rhyme of the interval heard, said before its name (nynorsk and
	// bokmål only: in English it does not rhyme)
	rhyme := ""
	if g.kind == drill.KindInterval && g.Tongue != localization.English {
		rhyme = voice.Rhymes[g.shapeOf(g.q.choice).Name]
	}
	return praise.Moment{
		Record: news == praise.NewRecord,
		Chase:  news == praise.RecordNear,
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

// leadLook is how a lead is shown as it is said.
type leadLook struct {
	// text is what is said. The rhyme has none: it is said as one with
	// the name (sayRight)
	text  func(m praise.Moment) string
	style voice.Style // how it flashes
	// sparks are thrown as it flashes, with the buzz that goes with
	// them; nil for none. button is the middle of the button answered
	sparks func(g *Game, button rl.Vector2)
}

// The sparks' colours. A spark's is drawn by its place in the list, so
// the order is a part of the golden trace.
var (
	starLight = look.Shade(look.Star, 1.3)
	starDark  = look.Shade(look.Star, 0.8)
	blueLight = look.Shade(look.Blue, 1.4)
	greens    = []rl.Color{look.Right, look.Shade(look.Right, 1.35)}
)

// gradeWords name the grade the shape was lifted to.
func gradeWords(m praise.Moment) string {
	return fmt.Sprintf("No fekk du ein %d-ar!", m.GradeUp)
}

// leadLooks is the look of each lead.All but the rhyme, «Gull!» and
// «Rekordjakt» stand in the middle of the flash spot; the larger the
// rarer.
var leadLooks = [...]leadLook{
	praise.LeadNone: {},
	// in Jackpot's mood: every colour, and the picture jumps
	praise.LeadRecord: {words("Ny rekord!"),
		leadStyle(look.Star, 56, 4),
		func(g *Game, _ rl.Vector2) {
			g.juice.joltAt = look.Seconds()
			g.recordSparks()
		}},
	// right at last on one usually got wrong
	praise.LeadAtLast: {words("Endeleg!"),
		leadStyle(look.Right, 54, 0),
		flashSparks(28, append(greens[:2:2], look.Star)...)},
	// this answer lifts the shape's grade
	praise.LeadGradeUp: {gradeWords,
		leadStyle(look.Right, 48, 0), flashSparks(20, greens...)},
	// ×10: the biggest, in every colour, and the picture jumps
	praise.LeadJackpot: {luckWord,
		leadStyle(look.Star, 66, 4), jackpotSparks},
	// the combo has just reached gold: the box turns to gold now
	praise.LeadGold: {words("Gull!"),
		plainStyle(look.Star), goldSparks},
	// rare: a long run, answered in a flash; once a run
	praise.LeadElectric: {words("Du er elektrisk!"),
		leadStyle(look.Blue, 52, 0),
		flashSparks(36, look.Blue, blueLight, look.Star)},
	// ×5: blue and gold, a big cloud of sparks, the letters dance
	praise.LeadFive: {luckWord,
		leadStyle(look.Blue, 60, 3),
		flashSparks(44, look.Blue, blueLight, look.Star, starLight)},
	// ×3: gold that beats once, sparks
	praise.LeadTriple: {luckWord,
		leadStyle(look.Star, 54, 2),
		flashSparks(28, look.Star, starLight, look.Right)},
	// ×2: a bigger gold word, a few sparks, no buzz
	praise.LeadDouble: {luckWord,
		leadStyle(look.Star, 48, 1), doubleSparks},
	// ×1: a word rhyming with the name, when the name is said
	praise.LeadRhyme: {style: plainStyle(look.Right)},
	praise.LeadChase: {text: words("Rekordjakt"),
		style: plainStyle(look.Star)},
	praise.LeadMilestone: {cheerWord,
		leadStyle(look.Right, 52, 0), flashSparks(16, greens...)},
}

// plainStyle is a lead's own size, over the middle of the flash spot.
func plainStyle(colour rl.Color) voice.Style {
	return voice.Style{Color: colour, Size: 40, Down: -60, Comma: true}
}

// leadStyle is a larger one, in the middle; level is its mood, from 0,
// still, to 4, in every colour (popup.level).
func leadStyle(colour rl.Color, size float32, level int) voice.Style {
	return voice.Style{Color: colour, Size: size, Level: level,
		Comma: true}
}

// words is a text that is always the same.
func words(text string) func(praise.Moment) string {
	return func(praise.Moment) string { return text }
}

func luckWord(m praise.Moment) string  { return m.Luck.Word() }
func cheerWord(m praise.Moment) string { return praise.Cheer(m.Streak) }

// flashSparks are n sparks from the flash, then a heavy buzz.
func flashSparks(n int, colours ...rl.Color) func(*Game, rl.Vector2) {
	return func(g *Game, _ rl.Vector2) {
		c := g.juice.flashCentre
		g.burst(c.X, c.Y, n, colours, look.Seconds())
		buzz(hapticHeavy)
	}
}

// doubleSparks are so few that they do not buzz.
func doubleSparks(g *Game, _ rl.Vector2) {
	c := g.juice.flashCentre
	g.burst(c.X, c.Y, 10, []rl.Color{look.Star, starLight}, look.Seconds())
}

// goldSparks fly from the button answered.
func goldSparks(g *Game, button rl.Vector2) {
	g.burst(button.X, button.Y, 24,
		[]rl.Color{look.Star, starLight, starDark}, look.Seconds())
	buzz(hapticHeavy)
}

// jackpotSparks are in every colour, and a moment later in gold.
func jackpotSparks(g *Game, _ rl.Vector2) {
	c, at := g.juice.flashCentre, look.Seconds()
	g.juice.joltAt = at
	g.burstWith(c.X, c.Y, 60, []rl.Color{look.Star, starLight,
		look.Right, look.Blue, look.Wrong}, at, g.Twinkle)
	g.burst(c.X, c.Y, 40, []rl.Color{look.Star, starDark}, at+0.25)
	buzz(hapticHeavy)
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
