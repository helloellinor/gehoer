package game

import (
	"slices"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/quiz"
	"gehoer/internal/staff"
)

// The length of the Mac's staff. A long one stands in the middle of the
// window, so it keeps still only as long as it keeps its length: one that grew
// when a wrong answer came beside the right one slid to the left. A shorter
// one begins after the words (layout's words.go), and is to end in one place.
// So it is as long from the first question of a run as the longest one may
// need (the user, 2026-12-27). On a phone the staff finds its own length
// (staff.View.Width).

// staffLength is the length the Mac's staff has through a run, and how far
// apart the notes stand on it.
type staffLength struct {
	length float32
	gap    float32 // 0: as far as the kind has it (quiz.Traits.NoteGap)
}

// fit has v drawn on a staff of this length. Tones that sound together, and
// a card of gjentaking shorter than the longest, stand in its middle and not
// at its left end.
func (l staffLength) fit(v *staff.View) {
	if l.length == 0 {
		return // a phone, or beside the circle
	}
	own := v.Width()
	v.Least = l.length
	if l.gap > 0 {
		v.Traits.NoteGap = l.gap
	}
	if l.gap == 0 || v.Round.Style == drill.StyleTogether {
		v.Inset = max(0, l.length-own) / 2
	}
}

// settleStaffLength finds the length for the lesson now set. In gjentaking it
// is found once for all the cards (settleReviewStaff).
func (g *Game) settleStaffLength() {
	if look.Touch || g.q.mode == modeReview {
		return
	}
	l := &g.q.staff
	*l = staffLength{}
	if g.q.circle() {
		return // the staff stands beside the circle, always as short
	}
	tones := 0
	l.length, tones = g.longestStaff(g.q.kind, g.q.lesson.Choices,
		g.q.lesson.Inverted)
	if l.length > layout.PageStaffW {
		// the notes of the longest question fill the staff evenly
		l.gap = (l.length - layout.StaffLead) / float32(tones)
	}
}

// settleReviewStaff finds the length for a session of gjentaking, which goes
// from one kind to another: long enough for every card the player has.
func (g *Game) settleReviewStaff() {
	if look.Touch {
		return
	}
	for _, k := range []drill.Kind{drill.KindInterval, drill.KindChord,
		drill.KindScale} {
		// a clef changes no length: those of the two are taken as one
		known := g.Cards.Known(k, false, false)
		for _, s := range g.Cards.Known(k, true, false) {
			if !slices.Contains(known, s) {
				known = append(known, s)
			}
		}
		length, _ := g.longestStaff(k, known, false)
		g.q.staff.length = max(g.q.staff.length, length)
	}
}

// longestStaff is how long a staff has to be for any question of a kind with
// these answers, answered right or with any of the others; and how many
// tones the longest question has.
func (g *Game) longestStaff(kind drill.Kind, choices []int,
	inverted bool) (length float32, tones int) {
	for _, c := range choices {
		tones = max(tones, 1+len(drill.Shapes[kind][c].Steps))
	}
	length = layout.PageStaffW
	if tones <= 2 {
		return length, tones // two notes and yours have room on it
	}
	var kinds quiz.Set
	asks := kinds.For(quiz.Asked{Kind: kind})
	v := staff.View{Kit: &g.Kit, Traits: asks.Traits(),
		Round: quiz.Round{Choices: choices, Inverted: inverted}}
	for c := range choices {
		for root := gamut.MiddleC; root < gamut.MiddleC+7; root++ {
			shape := drill.Shapes[kind][choices[c]]
			t, simple := gamut.Spell(shape, root)
			if !simple {
				continue // never asked (quiz's Spell)
			}
			v.Question = quiz.Question{Choice: c, Root: root}
			turns := 1
			if inverted {
				turns = len(t)
			}
			for k := range turns {
				v.Question.Inversion = k
				v.Question.Tones = gamut.Invert(t, k)
				length = max(length, longestAnswered(v, asks))
			}
		}
	}
	return length, tones
}

// longestAnswered is how long a staff the question of v needs, whichever
// answer is given and whichever way the tones come.
func longestAnswered(v staff.View, asks quiz.Kind) float32 {
	length := v.Width()
	for _, way := range []drill.Style{drill.StyleUp, drill.StyleDown} {
		v.Round.Style = way
		for other := range v.Round.Choices {
			if other == v.Question.Choice {
				continue
			}
			v.Yours = asks.Tones(v.Round, &v.Question, other)
			length = max(length, v.Width())
		}
	}
	return length
}
