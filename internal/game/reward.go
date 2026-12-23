package game

import (
	"fmt"
	"gehoer/internal/drill"
	"gehoer/internal/effects"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/praise"
	"gehoer/internal/quiz"
	"gehoer/internal/run"
	"gehoer/internal/voice"
	"math/rand"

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
	button := rl.NewVector2(x, y)
	green := []rl.Color{look.Right, look.Shade(look.Right, 1.35)}
	g.stage.Burst(button, 12, green, now, g.Pop)
	// one thing said before the name, with a comma (praise.LeadOrder)
	lead := praise.PickLead(m)
	if lead == praise.LeadElectric {
		j.electric = true // once a run
	}
	named := g.sayRight(lead, m, button)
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

// luckDraw draws the r of praise.ScoreRight's luck for a right answer;
// a test puts a draw of its own in.
var luckDraw = rand.Float64

// sayRight says the lead, which flashes with its sparks (effects.LeadLooks).
// button is the middle of the button answered. It reports whether the
// name of what was heard is to be said after it.
func (g *Game) sayRight(lead praise.Lead, m praise.Moment,
	button rl.Vector2) (named bool) {
	shown := effects.LeadLooks[lead]
	if lead == praise.LeadRhyme && praise.Cheer(m.Streak) != "" {
		// a milestone of the run keeps its look and its sparks
		shown = effects.LeadLooks[praise.LeadMilestone]
	}
	st := voice.Style{Color: shown.Colour, Size: shown.Size,
		Down: shown.Down, Level: shown.Level, Comma: true}
	onStart := func() { g.cheer(shown, button) }
	switch lead {
	case praise.LeadNone:
	case praise.LeadRhyme:
		// «Ny pers, stor ters.»: said as one sentence with the name
		g.speak("rim "+g.shapeOf(g.q.Choice).Name, st, onStart)
	default: // «Bra, rein kvint.»
		g.speak("komma "+leadWords[lead](m), st, onStart)
	}
	// a shape is named the first two times it is got right in a row; from
	// the third on, not, which saves time once it is known. Named again
	// after a miss, and whenever praise leads in, whose comma waits for the
	// name ("Fint, rein kvint." so always)
	j, shape := &g.juice, g.lesson.Choices[g.q.Choice]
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
	} else if g.traits.WayHome {
		// no name said whole: the tone goes home to the tonic, each
		// step named as it sounds
		quiz.WayHome(g.host(), &g.q, g.q.Tones[1], at, true)
		named = false
	}
	if g.kind == drill.KindInterval {
		for _, t := range g.q.Tones {
			g.Player.Load(t.Midi)
			g.Timeline.Add(run.Event{At: at, Midi: t.Midi})
		}
	}
	if named {
		g.speak(g.shapeOf(g.q.Choice).Name,
			voice.Style{Color: look.Right, Size: 40, Down: 60})
	}
}

// rightMoment is what the game knows of a right answer when its lead is
// picked: news is what its points had to tell of the record.
func (g *Game) rightMoment(thinking float64, luck praise.Luck,
	news praise.News) praise.Moment {
	shape := g.lesson.Choices[g.q.Choice]
	// the rhyme of the interval heard, said before its name (nynorsk and
	// bokmål only: in English it does not rhyme)
	rhyme := ""
	if g.kind == drill.KindInterval && g.Tongue != localization.English {
		rhyme = voice.Rhymes[g.shapeOf(g.q.Choice).Name]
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

// gradeWords name the grade the shape was lifted to.
func gradeWords(m praise.Moment) string {
	return fmt.Sprintf("No fekk du ein %d-ar!", m.GradeUp)
}

// leadWords are what is said of each lead; how each looks is
// effects.LeadLooks. The rhyme has none: it is said as one with the name
// (sayRight).
var leadWords = [...]func(praise.Moment) string{
	praise.LeadRecord:    words("Ny rekord!"),
	praise.LeadAtLast:    words("Endeleg!"),
	praise.LeadGradeUp:   gradeWords,
	praise.LeadJackpot:   luckWord,
	praise.LeadGold:      words("Gull!"),
	praise.LeadElectric:  words("Du er elektrisk!"),
	praise.LeadFive:      luckWord,
	praise.LeadTriple:    luckWord,
	praise.LeadDouble:    luckWord,
	praise.LeadChase:     words("Rekordjakt"),
	praise.LeadMilestone: cheerWord,
}

// words is a text that is always the same.
func words(text string) func(praise.Moment) string {
	return func(praise.Moment) string { return text }
}

func luckWord(m praise.Moment) string  { return m.Luck.Word() }
func cheerWord(m praise.Moment) string { return praise.Cheer(m.Streak) }

// lastLife reports whether a wrong answer now ends the game: the run has
// one life left, about to be lost.
func (g *Game) lastLife() bool {
	return g.mode == modeBlitz && g.blitz.Lives <= 1
}

// onWrong breaks the combo with a shake; word is what he says at once.
func (g *Game) onWrong(lost int, now float64, word string) {
	j := &g.juice
	if j.known != nil && g.q.Choice >= 0 &&
		g.q.Choice < len(g.lesson.Choices) {
		// missed: named again until it is known again
		j.known[g.lesson.Choices[g.q.Choice]] = 0
	}
	g.stage.ShakeAt = now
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
		g.speak(g.shapeOf(g.q.Choice).Name,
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
		bank := rl.NewVector2(x, y)
		j.starLandAt = g.stage.Fly(from, bank, now)
		// at once, on the key: the glass rings and the star takes
		// off; it lands in the bank with a spray of its own, quietly
		gold := []rl.Color{look.Star, look.Shade(look.Star, 1.3)}
		g.stage.Burst(from, 14, gold, now, g.Twinkle)
		g.stage.Burst(bank, 10, gold, j.starLandAt, nil)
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
