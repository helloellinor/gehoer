package game

import (
	"strings"
	"testing"

	"gehoer/internal/look"
)

// compareGlowMade is what TestMain found wrong.
var compareGlowMade []string

// makeCompareGlow runs the check in one window.
func makeCompareGlow() []string {
	tr, done, fault := openTracer()
	defer done()
	if fault != "" {
		return []string{fault}
	}
	c := &checker{tr: tr, g: tr.g}
	c.compareGlow()
	return c.found
}

// In the comparison the note glows that is heard: yours while your answer
// sounds, and the right one while that does.
func TestCompareGlow(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the checks need a window: " + windowSkip)
	}
	for _, w := range compareGlowMade {
		t.Error(w)
	}
}

// compareGlow answers wrong in each kind, and reads which note glows
// brightest as each part of the comparison begins, and when a second tone
// would have come.
func (c *checker) compareGlow() {
	for _, l := range []struct {
		name, program string
		lesson        int
		want          string
	}{
		// the right one, yours, the right one again
		{"glow, intervals", "intervall", 12,
			"root right, root yours, root right"},
		// yours, then the right one: the tone itself, alone
		{"glow, degrees", "tonetrinn", 6,
			"yours yours, right right"},
		{"glow, the circle", "kvintsirkel", 8,
			"yours yours, right right"},
	} {
		c.begin(l.name, l.program, l.lesson)
		g := c.g
		g.ask(3)
		g.unlockAt = 0
		g.answer(1)
		if g.compare == nil {
			c.wrongf("no comparison")
			continue
		}
		var parts []string
		for _, p := range g.compare {
			second := p.At + g.traits.ToneGap
			parts = append(parts, c.glowing(p.At+0.06)+" "+
				c.glowing(second+0.06))
		}
		if got := strings.Join(parts, ", "); got != l.want {
			c.wrongf("%s glow, want %s", got, l.want)
		}
	}
}

// glowing is the note that glows brightest in the comparison at a time:
// the root, the right one or yours.
func (c *checker) glowing(now float64) string {
	notes, _, _ := c.g.notesFrom(0)
	for i := range notes {
		notes[i].Glow.Size = 0 // the way home has a glow of its own
	}
	c.g.lightCompared(notes, now)
	brightest, who := uint8(0), "none"
	for _, n := range notes {
		if n.Glow.Size == 0 || n.Glow.Color.A <= brightest {
			continue
		}
		brightest = n.Glow.Color.A
		switch {
		case n.Given:
			who = "root"
		case n.Color == look.NoteRight:
			who = "right"
		case n.Color == look.NoteWrong:
			who = "yours"
		default:
			who = "another"
		}
	}
	return who
}
