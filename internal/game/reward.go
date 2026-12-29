package game

import (
	"fmt"
	"gehoer/internal/drill"
	"gehoer/internal/effects"

	"gehoer/internal/look"
	"gehoer/internal/praise"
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
// praises it, and the tones sound with the name of what was heard. It
// reports whether he had words of praise for it.
func (g *Game) onRight(choice int, now float64) (worded bool) {
	j := &g.juice
	x, y := g.buttonCentre(choice)
	m := g.scoreRight(choice, now)
	button := rl.NewVector2(x, y)
	green := []rl.Color{look.Right, look.Shade(look.Right, 1.35)}
	g.stage.Burst(button, 12, green, now, g.Pop)
	// one thing said before the name, with a comma (praise.LeadOrder)
	lead := praise.PickLead(m)
	switch lead {
	case praise.LeadElectric:
		j.electric = true // once a run
	case praise.LeadTriple:
		g.tripled++ // the other word next time
	case praise.LeadEarned:
		j.bigAt = g.right
	case praise.LeadMilestone:
		j.warmed = true
		if m.Streak == 3 || m.Streak == 5 || m.Streak == 7 {
			g.praisedRuns++
		}
	}
	j.lastLead = lead
	named := g.sayRight(lead, m, button)
	buzz(hapticTick)
	g.soundRight(named, now)
	if !g.q.traits.TonesFirst {
		j.advanceAt = now + advanceRight*g.q.pace()
	}
	return lead != praise.LeadNone
}

// scoreRight gives the points, which rise from the button of the choice,
// and tells what is known of the answer, to praise it by.
func (g *Game) scoreRight(choice int, now float64) praise.Moment {
	x, top := g.buttonCentre(choice)
	if choice >= 0 && choice < len(g.buttons) {
		top = g.buttons[choice].Rect.Y
	}
	thinking := max(0, now-g.q.unlockAt)
	points, luck := praise.ScoreRight(praise.Answer{
		Thinking: thinking,
		Lesson:   g.q.mode == modeLesson,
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
	if lead == praise.LeadRhyme && m.Streak > 1 &&
		praise.Cheer(m.Streak) != "" {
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
		g.speak("rim "+g.q.shapeOf(g.q.Choice).Name, st, onStart)
	default: // «Bra, rein kvint.»
		g.speak("komma "+leadWords[lead](m), st, onStart)
	}
	// a shape is named the first two times it is got right in a row; from
	// the third on, not, which saves time once it is known. Named again
	// after a miss, and whenever praise leads in, whose comma waits for the
	// name ("Fint, rein kvint." so always)
	j, shape := &g.juice, g.q.shape()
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
	// and with the name the interval's two tones sound together; in
	// Spel with no name they sound at once
	at := now + 0.15
	if named || g.q.mode != modeBlitz {
		at = max(at, now+g.Voice.Ahead())
	}
	g.q.soundRight(g.host(), named, at)
}

// rightMoment is what the game knows of a right answer when its lead is
// picked: news is what its points had to tell of the record.
func (g *Game) rightMoment(thinking float64, luck praise.Luck,
	news praise.News) praise.Moment {
	shape := g.q.shape()
	// the rhyme of the interval heard, said before its name (nynorsk and
	// bokmål only: in no other language does it rhyme)
	rhymes := g.Tongue.Norwegian() &&
		voice.Rhymes[g.q.shapeOf(g.q.Choice).Name] != nil
	// counted before this answer, which record() adds after
	known := g.masteryOf(g.q.kind, shape, g.q.bass())
	big := g.juice.bigAt == 0 || g.right-g.juice.bigAt >= praise.BigRest
	return praise.Moment{
		Missed: big && known.MissedLast(),
		// in a lesson an answer thought over is as good (ScoreRight)
		Fast: big && g.q.mode != modeLesson &&
			thinking < praise.FastTime,
		Last:         g.juice.lastLead,
		Warmed:       g.juice.warmed,
		Runs:         g.praisedRuns,
		Record:       news == praise.NewRecord,
		Chase:        news == praise.RecordNear,
		Struggled:    known.Struggled(),
		GradeUp:      known.GradeUp(),
		Luck:         luck,
		Streak:       g.streak,
		Thinking:     thinking,
		ElectricSaid: g.juice.electric,
		Tripled:      g.tripled,
		// «Fint, rein kvint.» always, the others while still new
		Rhyme: rhymes &&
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
	praise.LeadTriple:    praise.Moment.TripleWord,
	praise.LeadDouble:    luckWord,
	praise.LeadEarned:    praise.Moment.EarnedWord,
	praise.LeadChase:     words("Rekordjakt"),
	praise.LeadMilestone: praise.Moment.RunWord,
}

// words is a text that is always the same.
func words(text string) func(praise.Moment) string {
	return func(praise.Moment) string { return text }
}

func luckWord(m praise.Moment) string { return m.Luck.Word() }

// lastLife reports whether a wrong answer now ends the game: the run has
// one life left, about to be lost.
func (qn *question) lastLife() bool {
	return qn.mode == modeBlitz && qn.blitz.Lives <= 1
}

// onWrong breaks the combo with a shake; word is what he says at once.
func (g *Game) onWrong(lost int, now float64, word string) {
	j := &g.juice
	if s := g.q.shape(); j.known != nil && s >= 0 {
		// missed: named again until it is known again
		j.known[s] = 0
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
	if praise.Combo(lost) > 1 && !g.q.lastLife() {
		// he says so, and the words come as he does; not as the run
		// ends, when the combo goes with it
		g.speak("Kombo broten",
			voice.Style{Color: look.Muted, Size: 34})
	}
	if g.q.chosen >= 0 && g.q.lesson.Written() {
		// nothing to hear: he names what it was, as the staff shows it
		g.speak(g.q.shapeOf(g.q.Choice).Name,
			voice.Style{Color: look.Right, Size: 40, Down: 60})
	} else if g.q.chosen >= 0 && !g.Progress.CompareOff {
		// and then the difference is played
		g.speak("Høyr skilnaden",
			voice.Style{Color: look.Ink, Size: 32, Down: 60})
	}
	buzz(hapticWrong)
}

// onBonus scores the hidden tone's name and goes on after a moment. The
// name is written on its key at once (keyName). It is not said: he did so
// until 2026-12-07, and as the next question came the name seemed to
// belong to that one.
func (g *Game) onBonus(state run.BonusState, now float64) {
	j := &g.juice
	g.q.blitz.PraisedAt = 0 // the star, and what he says, show alone
	switch state {
	case run.BonusWon:
		x, y := g.starCentre()
		g.gain(praise.StarPoints*g.combo(), x, y+40, now)
		// the star flies from the note up to the stars, the bank
		band := g.band.Canvas
		from := rl.NewVector2(band.X+band.Width/2, band.Y+30)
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
	case run.BonusSlow:
		x, y := g.starCentre()
		g.gain(praise.SlowPoints*g.combo(), x, y+40, now)
	}
	j.advanceAt = now + advanceRight*g.q.pace()
	if state == run.BonusWrong {
		j.advanceAt = now + advanceTone*g.q.pace()
	}
}
