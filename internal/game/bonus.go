package game

import (
	"unicode"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/look"
	"gehoer/internal/run"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// bonus is the extra round after a right answer to an interval, unless its
// notes were shown from the start (shown), or to an inverted chord: one
// tone stays hidden (hiddenTone) until it is named, in the language shown,
// by typing its name or by playing its key. The rule is run.Bonus; a
// letter that begins no note's name is not taken. Neste, or Return, skips
// the round.
type bonus struct {
	run.Bonus
	key int // the piano key played for it, pitch+1; 0 for none
}

const bonusSeconds = 4.0 // when it is out, the round ends by itself

// play answers with piano key p, whose tone has this name.
func (b *bonus) play(p int, name string) { b.key, b.Typed = p+1, name }

// input is how the round was answered, as the log calls it, and the tone
// played for it on a piano whose lowest is lo; 0 when it was typed.
func (b *bonus) input(lo int) (how string, played int) {
	if b.key > 0 {
		return "piano", lo + b.key - 1
	}
	return "tastatur", 0
}

// noteNames gives the names of tone t in the language shown
// (localization.NoteNames).
func (k *core) noteNames(t gamut.Tone) []string {
	return k.Tongue.NoteNames(t.Diatonic, t.Accidental)
}

// hiddenTone is the tone the bonus round asks for.
func (g *Game) hiddenTone() gamut.Tone {
	t, _ := g.asks.Hidden(g.round(), &g.q)
	return t
}

// revealed reports whether all the tones may be written on the staff.
func (g *Game) revealed() bool { return g.answered && !g.bonus.Open() }

// updateBonus reads the letters typed for the name of the hidden tone, and
// ends the round as soon as they settle it. Letters that cannot lead to
// any note name are not taken.
func (g *Game) updateBonus(now float64) {
	b := &g.bonus
	var typed []rune
	for c := rl.GetCharPressed(); c != 0; c = rl.GetCharPressed() {
		typed = append(typed, rune(c))
	}
	for _, c := range typed {
		r := unicode.ToLower(c)
		if g.Tongue.IsNamePrefix(b.Typed + string(r)) {
			b.Type(r, now)
			keyTaken() // a letter of a note name
		}
	}
	if keyHit(rl.KeyBackspace) {
		b.Rub(now)
	}
	if at, decided := b.Decided(); decided {
		g.sendBonus(at)
	}
}

// sendBonus ends the round with what has been typed at the given time,
// and writes it to the log.
func (g *Game) sendBonus(now float64) {
	b := &g.bonus
	hidden := g.hiddenTone()
	input, played := b.input(g.pianoRange().Lo)
	b.End(now)
	if b.State == run.BonusWon {
		g.juice.starWon = true
		g.Progress.AddStar()
	}
	g.onBonus(b.State, look.Seconds())
	g.Cards.LogBonus(drill.BonusRecord{
		Time:   drill.Now(),
		Shape:  g.lesson.Choices[g.q.Choice],
		Style:  int(g.style),
		Root:   g.q.Root,
		Tone:   b.Names[0],
		Typed:  b.Typed,
		Result: b.State.String(),
		Millis: int((now - b.Started) * 1000),
		Device: device(),
		Input:  input,
		Midi:   hidden.Midi,
		Played: played,
	})
}
