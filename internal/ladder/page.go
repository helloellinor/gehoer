// Package ladder is Tonestige, the tone ladder: the half step against the
// whole step, before the staff.
//
// First the app plays two neighbouring tones and asks: halvt steg eller
// heilt steg? You answer by ear. Then the ladder is shown with the two
// rungs at their true pitch distance, so the reveal shows the gap you
// just judged: tight for a half step, air for a whole one.
//
// It rests on Kodály's tone ladder and on sound-before-symbol (the
// pedagogy note, docs/opptaksprove-nmh.md). The app takes every teacher
// role: it plays, it asks, it judges, it shows.
//
// It builds on internal/commons, the state every screen shares, and
// imports nothing of package game. What it needs of the game round it
// comes in through Frame. The questions and answers are in this file,
// the drawing in draw.go.
package ladder

import (
	"math/rand"

	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/gamut"
	"gehoer/internal/layout"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Page is the tone ladder's screen: the state every screen shares, the
// frame the game draws round it, and the question that stands on it.
//
// The game keeps one Page and fills in State and Frame once, before the
// first frame.
type Page struct {
	// State is what every screen shares. It is embedded, so p.Player
	// and p.Timeline reach it directly.
	*commons.State

	// Frame is what the game around the page provides.
	Frame Frame

	// Question is the question on the screen.
	Question Question

	lesson int // the lesson open, counted from 0
	places layout.Kept[layout.Canvas, layout.Ladder]
}

// Frame is what the page needs from the game around it. An interface
// keeps the dependency one way: game knows ladder, ladder knows only
// this.
type Frame interface {
	// BackPressed reports whether the way back is asked: esc, or the
	// back button.
	BackPressed() bool
	// KeyHit reports whether key k went down this frame, and notes
	// that a screen took it.
	KeyHit(k int32) bool
	// Counted makes an answer count towards the day, as every answer in
	// the app does.
	Counted(right bool)
	// StaffRoom is the room a staff stands in: area on a phone, and on
	// the Mac the staff's own room, the same on every screen.
	StaffRoom(area rl.Rectangle) rl.Rectangle
}

// Question is a pair of neighbours to be judged, and how the lesson has
// gone so far.
type Question struct {
	Low      int  // the lower tone, in letters as gamut counts them
	Bass     bool // written in the F clef
	Down     bool // the pair sounds high, then low
	Shown    bool // answered: the ladder is revealed
	SaidHalf bool // the answer given
	Asked    int  // questions answered
	Right    int  // answered right
}

// IsHalf reports whether the pair is a half step.
func (q *Question) IsHalf() bool { return gamut.HalfAbove(q.Low) }

// pair is the two tones in the order they sound, in letters.
func (q *Question) pair() [2]int {
	if q.Down {
		return [2]int{q.Low + 1, q.Low}
	}
	return [2]int{q.Low, q.Low + 1}
}

// pos is a tone's place on the staff, in the question's own clef. What
// was played before on another screen, and in which clef, is nothing to
// this page.
func (q *Question) pos(letter int) int {
	if q.Bass {
		letter += gamut.BassShift
	}
	return gamut.StaffPos(letter)
}

// Start opens the page and asks the first question of lesson n: 0 is in
// the G clef, 1 in the F clef, 2 in either, drawn anew each time.
func (p *Page) Start(n int) {
	p.lesson, p.Question = n, Question{}
	p.Screen = commons.ScreenStep
	p.Ask()
}

// Ask picks a neighbouring pair and plays it, nothing shown yet.
// The pair lies anywhere on the staff and two ledger lines past it:
// in the G clef A3..C6, in the F clef C2..E4. It goes up or down.
// Half and whole steps come equally often: the kind is drawn first,
// then a pair of that kind (E–F and B–C are the half steps).
func (p *Page) Ask() {
	q := &p.Question
	q.Bass = p.lesson == 1 || p.lesson == 2 && rand.Intn(2) == 0
	lo, hi := 26, 42 // A3..C6
	if q.Bass {
		lo, hi = 14, 30 // C2..E4
	}
	half := rand.Intn(2) == 0
	var pairs []int
	for d := lo; d < hi; d++ {
		if gamut.HalfAbove(d) == half {
			pairs = append(pairs, d)
		}
	}
	q.Low = pairs[rand.Intn(len(pairs))]
	q.Down = rand.Intn(2) == 0
	q.Shown = false
	p.Play()
}

// Play sounds the two tones in order, half a second apart.
func (p *Page) Play() {
	p.StopTones()
	for i, d := range p.Question.pair() {
		p.PlayLater(gamut.NaturalMidi(d), 0.15+float64(i)*0.5)
	}
}

// Resume plays the pair again when the player has been away and its tones
// were left out, if the question still stands: it is asked with them.
func (p *Page) Resume() {
	if !p.Question.Shown {
		p.Play()
	}
}

// Answer judges the answer and reveals the ladder. A question is answered
// once: what comes after is not heard.
func (p *Page) Answer(half bool) {
	q := &p.Question
	if q.Shown {
		return
	}
	q.Shown, q.SaidHalf = true, half
	q.Asked++
	right := half == q.IsHalf()
	if right {
		q.Right++
	}
	p.Frame.Counted(right)
	p.Play() // hear it again as the ladder shows the truth
}

// Mood is how the button of an answer (half or whole) looks once the
// ladder is revealed: right for the true one, wrong for a wrong choice,
// else neutral.
func (p *Page) Mood(half bool) control.Mood {
	switch {
	case half == p.Question.IsHalf():
		return control.Right
	case half == p.Question.SaidHalf:
		return control.Wrong
	}
	return control.Neutral
}

// Layout is where the parts of the page stand now. It is lent: look, and
// change nothing in it.
func (p *Page) Layout() *layout.Ladder {
	if look.Touch {
		return p.places.From(p.Canvas(), layout.LayLadderPhone)
	}
	return p.places.From(p.Canvas(), layout.LayLadderMac)
}

// Update takes a tap or a key: back, an answer, replay, or the next.
func (p *Page) Update() {
	p.PumpLater()
	if p.Frame.BackPressed() {
		p.StopTones()
		p.Screen = commons.ScreenProgram
		return
	}
	l := p.Layout()
	// each button's key, as its label shows it (LayLadderMac)
	if p.Frame.KeyHit(rl.KeySpace) || control.Pressed(l.Replay) {
		p.Play()
	}
	if !p.Question.Shown {
		if p.Frame.KeyHit(rl.KeyOne) || control.Pressed(l.Half) {
			p.Answer(true)
		} else if p.Frame.KeyHit(rl.KeyTwo) ||
			control.Pressed(l.Whole) {
			p.Answer(false)
		}
		return
	}
	if p.Frame.KeyHit(rl.KeyEnter) || p.Frame.KeyHit(rl.KeyKpEnter) ||
		control.Pressed(l.Next) {
		p.Ask()
	}
}
