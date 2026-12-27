package run

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// Bonus is the round after a right answer in which one tone stays hidden
// until it is named. The right name is taken the moment it is typed, like a
// played note. A letter that leads away from it ends the round, and so does
// the clock. The star is won only by the right name in time.
//
// The zero value is no round at all.
type Bonus struct {
	State BonusState
	// Names are the spellings taken as right, the usual one first.
	Names []string
	// Typed is as much of a name as is typed.
	Typed string
	// Started is when the round began, and Until the last moment a star
	// is given.
	Started, Until float64

	last float64 // when the last letter was typed
}

// BonusState is how far a bonus round has come.
type BonusState int

// The states of a bonus round.
const (
	BonusNone    BonusState = iota // no round
	BonusOpen                      // the tone is still to be named
	BonusWon                       // right and in time: a star
	BonusSlow                      // right, but too late for a star
	BonusWrong                     // a wrong name
	BonusSkipped                   // no name
)

// bonusWords are what the log calls the ends of a round. They are in every
// player's log already, so they stay as they are.
var bonusWords = [...]string{BonusWon: "stjerne", BonusSlow: "sein",
	BonusWrong: "feil", BonusSkipped: "hoppa"}

// String is what the log calls the end of a round; "" for one not ended.
func (s BonusState) String() string { return bonusWords[s] }

// NewBonus begins a round at now that lasts seconds: names are what the
// hidden tone may be called, the usual name first.
func NewBonus(names []string, now, seconds float64) Bonus {
	return Bonus{State: BonusOpen, Names: names, Started: now,
		Until: now + seconds}
}

// Open reports whether the tone is still to be named.
func (b *Bonus) Open() bool { return b.State == BonusOpen }

// Ended reports whether there was a round, and it is over.
func (b *Bonus) Ended() bool { return b.State > BonusOpen }

// Left is the share of the time that is left at now, 1 to 0.
func (b *Bonus) Left(now float64) float32 {
	return max(0, float32((b.Until-now)/(b.Until-b.Started)))
}

// Type adds a letter at now.
func (b *Bonus) Type(letter rune, now float64) {
	b.Typed += string(letter)
	b.last = now
}

// Rub takes the last letter away at now, if there is one.
func (b *Bonus) Rub(now float64) {
	if b.Typed != "" {
		_, last := utf8.DecodeLastRuneInString(b.Typed) // «é» is two bytes
		b.Typed = b.Typed[:len(b.Typed)-last]
		b.last = now
	}
}

// Decided reports whether what is typed settles the round, and when it was
// typed: it is a whole name, or can no longer become one.
func (b *Bonus) Decided() (at float64, decided bool) {
	if b.Typed == "" {
		return 0, false
	}
	for _, n := range b.Names {
		if n != b.Typed && strings.HasPrefix(n, b.Typed) &&
			!slices.Contains(b.Names, b.Typed) {
			return 0, false // on the way
		}
	}
	return b.last, true
}

// End ends the round with what is typed by now.
func (b *Bonus) End(now float64) {
	switch {
	case b.Typed == "":
		b.State = BonusSkipped
	case !slices.Contains(b.Names, b.Typed):
		b.State = BonusWrong
	case now > b.Until:
		b.State = BonusSlow
	default:
		b.State = BonusWon
	}
}
