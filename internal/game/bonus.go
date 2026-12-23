package game

import (
	"strings"
	"unicode"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// bonus is the extra round after a right answer to an interval, unless its
// notes were shown from the start (shown), or to an inverted chord: one
// tone stays hidden (hiddenTone) until it is named,
// in the language shown, by typing its name or by playing its key. The
// right name is taken the moment it is typed. A letter that leads away
// from it ends the round, and so does the clock; one that begins no
// note's name is not taken. Neste, or Return, skips the round. The star
// is won only by the right name in time.
type bonus struct {
	state   int
	names   []string // accepted spellings, the usual one first
	typed   string
	started float64
	until   float64 // a star is given up to this time
	last    float64 // when the last letter was typed
	key     int     // the piano key played for it, pitch+1; 0 for none
	endedAt float64 // when the round ended
	namedAt float64 // when the hidden tone's name was said, and written on its key
}

const (
	bonusNone = iota
	bonusPending
	bonusWon     // right and in time: a star
	bonusSlow    // right, but too late for a star
	bonusWrong   // a wrong name was sent
	bonusSkipped // sent empty

	bonusSeconds = 4.0 // when it is out, the round ends by itself
)

var bonusResults = [...]string{bonusWon: "stjerne", bonusSlow: "sein", bonusWrong: "feil", bonusSkipped: "hoppa"}

// noteNames gives the names of tone t in the language shown
// (localization.NoteNames).
func (k *core) noteNames(t gamut.Tone) []string {
	return k.Tongue.NoteNames(t.Diatonic, t.Accidental)
}

// PreviewBonus opens free practice with the first question answered right, so
// the bonus question shows. For checking the layout without playing.
func (g *Game) PreviewBonus() {
	g.startLesson(-1, 0)
	g.unlockAt = 0
	g.answer(g.q.choice)
}

// PreviewWrongKey plays a wrong key in the bonus round.
func (g *Game) PreviewWrongKey() {
	g.pianoTap((g.hiddenTone().Midi+1)%12, look.Seconds())
	g.bonus.namedAt = look.Seconds() - 1 // as when he has said the name
}

// hiddenTone is the tone the bonus asks for: of an interval the one not
// written before the answer; of an inverted chord its root, which is not
// the lowest, written tone.
func (g *Game) hiddenTone() gamut.Tone {
	if g.kind == drill.KindChord {
		for _, t := range g.q.tones {
			// BROKEN 10: the lowest tone is asked for
			if t.Diatonic == g.q.tones[0].Diatonic {
				return t
			}
		}
	}
	if g.style == drill.StyleDown {
		return g.q.tones[0]
	}
	return g.q.tones[1]
}

// revealed reports whether all the tones may be written on the staff.
func (g *Game) revealed() bool {
	return g.answered && g.bonus.state != bonusPending
}

// updateBonus reads the letters typed for the name of the hidden tone, and
// ends the round as soon as they make a complete name. Letters that cannot
// lead to any note name are not taken.
func (g *Game) updateBonus(now float64) {
	b := &g.bonus
	var typed []rune
	for c := rl.GetCharPressed(); c != 0; c = rl.GetCharPressed() {
		typed = append(typed, rune(c))
	}
	for _, c := range typed {
		r := unicode.ToLower(c)
		if g.Tongue.IsNamePrefix(b.typed + string(r)) {
			b.typed += string(r)
			b.last = now
			keyHeard = true // a letter of a note name: taken
		}
	}
	if keyHit(rl.KeyBackspace) && b.typed != "" {
		b.typed = b.typed[:len(b.typed)-1]
		b.last = now
	}
	if b.typed == "" {
		return
	}
	// Like a played note: the right name counts the moment it is typed,
	// and a letter that leads away from it is wrong at once.
	onWay := false
	for _, n := range b.names {
		if n == b.typed {
			g.sendBonus(b.last)
			return
		}
		if strings.HasPrefix(n, b.typed) {
			onWay = true
		}
	}
	if !onWay {
		g.sendBonus(b.last)
	}
}

// sendBonus ends the round with what has been typed at the given time,
// and writes it to the log.
func (g *Game) sendBonus(now float64) {
	b := &g.bonus
	hidden := g.hiddenTone()
	input, played := "tastatur", 0
	if b.key > 0 {
		input, played = "piano", g.pianoRange().Lo+b.key-1
	}
	b.endedAt = look.Seconds()
	b.state = bonusWrong
	if b.typed == "" {
		b.state = bonusSkipped
	}
	for _, name := range b.names {
		if b.typed == name {
			b.state = bonusSlow
			if now <= b.until {
				b.state = bonusWon
				g.juice.starWon = true
				g.Progress.AddStar()
			}
		}
	}
	g.onBonus(b.state, look.Seconds())
	g.Cards.LogBonus(drill.BonusRecord{
		Time:   drill.Now(),
		Shape:  g.lesson.Choices[g.q.choice],
		Style:  int(g.style),
		Root:   g.q.root,
		Tone:   b.names[0],
		Typed:  b.typed,
		Result: bonusResults[b.state],
		Millis: int((now - b.started) * 1000),
		Device: device(),
		Input:  input,
		Midi:   hidden.Midi,
		Played: played,
	})
}
