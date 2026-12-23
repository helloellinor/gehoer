package piano

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A Shade tells which octave a lit key's tone was heard in. A key shows it
// in how light its gold is.
type Shade int8

const (
	Below Shade = iota - 1 // under the keys shown, or a cadence's bass
	On                     // on the keys, as it is heard
	Above                  // over the keys shown
)

// Gold is the gold of a key lit in the shade s: light above the keys, as
// high tones are, and dark below.
func (s Shade) Gold() rl.Color {
	switch s {
	case Above:
		return look.StarLight
	case Below:
		return look.StarDeep
	}
	return look.Star
}

const (
	// againGap is the time between two strokes on one key, in seconds,
	// when both tones came at once
	againGap = 0.22
	// againLift is how long the key is up between them
	againLift = 0.08
)

// Lights are the keys that go down in gold as tones sound, as if someone
// played them: which, till when, and in what shade. The zero value is a
// piano with none lit.
//
// A key is counted as in Frame, in half steps above the lowest. The time
// now is look.Seconds, handed in, so a test can choose it. Whether the
// player may see the lights yet is the game's to say (Lit).
type Lights struct {
	// until is when each key comes up again
	until [24]float64
	// at is when it was struck
	at [24]float64
	// again is when it is struck a second time while it is down: up for a
	// moment from then. 0 for not
	again [24]float64
	// shade is the shade of the last stroke, from shadeAt on; till then
	// the key keeps the shade of the stroke before
	shade, before [24]Shade
	shadeAt       [24]float64
	open          [24]bool // Stroke.Open of the last stroke
}

// A Stroke is one tone played on a key.
type Stroke struct {
	Key   int
	Shade Shade
	Until float64 // when the key is let up
	// Open is a tone that gives nothing away (a cadence's): it shows also
	// while the answer is asked
	Open bool
}

// Strike lights a key from now. A key that is down already is let up and
// struck again, a moment later when both tones came at once. An open tone
// on such a key is instead held over from the chord before, or doubled in
// this one: the key stays down and does not bounce.
func (l *Lights) Strike(s Stroke, now float64) {
	k := s.Key
	l.open[k] = s.Open
	down := now < l.until[k]
	if s.Open && down && l.again[k] == 0 {
		l.until[k] = max(l.until[k], s.Until)
		return
	}
	at := now
	l.again[k] = 0
	if down {
		at = max(now, l.at[k]+againGap)
		l.again[k] = at
	} else {
		l.at[k] = now
	}
	l.before[k], l.shade[k], l.shadeAt[k] = l.shade[k], s.Shade, at
	l.until[k] = max(s.Until, at+againLift+0.1)
}

// Clear lets all the keys up.
func (l *Lights) Clear() { l.until = [24]float64{} }

// Lit reports whether key k is held down in gold now. all is set when the
// player may see every light; else only the open ones show.
func (l *Lights) Lit(k int, all bool, now float64) bool {
	return (all || l.open[k]) && now < l.until[k]
}

// Lifted reports whether key k is up for a moment, between two strokes.
// It is asked only of a key that is lit.
func (l *Lights) Lifted(k int, now float64) bool {
	a := l.again[k]
	return a > 0 && now >= a && now < a+againLift
}

// Shade is the shade key k is lit in now.
func (l *Lights) Shade(k int, now float64) Shade {
	if now < l.shadeAt[k] {
		return l.before[k] // the stroke before, till it is struck again
	}
	return l.shade[k]
}
