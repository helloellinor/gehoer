package game

import (
	"math/rand"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/look"
)

// seconds between tones played one after the other, per kind
var toneGap = [...]float64{0.55, 0.36, 0.3, 0.55}

// number of different natural roots a question may start on (from middle C), per kind
var rootSpan = [...]int{7, 6, 5, 1}

// bass reports whether the exercise is written in the bass clef.
func (g *Game) bass() bool {
	// the ladder first: it has no mode of its own, so g.mode is still
	// that of whatever was played before it
	if g.Screen == commons.ScreenStep {
		return g.step.bass // the ladder's lesson or draw
	}
	if g.mode == modeReview {
		return g.reviewBass // the clef of the card asked
	}
	if g.mode == modeBlitz {
		return g.blitz.bass // drawn for each question
	}
	return g.program >= 0 && g.Programs[g.program].Bass
}

// shift is how far the tones are moved down for the clef in use.
func (g *Game) shift() int {
	if g.bass() {
		return gamut.BassShift
	}
	return 0
}

// pos is a tone's place on the staff in the clef in use.
func (g *Game) pos(diatonic int) int {
	return gamut.StaffPos(diatonic + g.shift())
}

type question struct {
	choice int // position in lesson.Choices
	// lowest first, ascending: the root first unless inverted
	tones []gamut.Tone
	root  int // the root's diatonic step
	// a chord's inversion: how many of its lowest tones went up an octave
	inversion int
}

func (g *Game) shapeOf(choice int) drill.Shape {
	return drill.Shapes[g.kind][g.lesson.Choices[choice]]
}

// newQuestion picks a random enabled choice and a random natural root.
func (g *Game) newQuestion() {
	if g.mode == modeBlitz {
		g.style = blitzStyle(g.blitz.level, g.asked)
		g.blitz.bass = blitzBass(g.blitz.level)
	}
	on := 0
	for _, e := range g.enabled {
		if e {
			on++
		}
	}
	var pool []int
	for i, e := range g.enabled {
		// with enough choices, do not ask the same thing twice in a row
		if e && (on < 4 || g.asked == 0 || i != g.q.choice) {
			pool = append(pool, i)
		}
	}
	if g.mode == modeBlitz {
		// a random root from the first question on, as everywhere else. C
		// is only for the example of a new interval (blitz.go, «Nytt: …»),
		// never for the questions: that was what was meant, and C all
		// through the ladder made the root C nearly every time (Sak 30,
		// 2026-12-10)
		g.askOn(g.pickWeighted(pool), -1)
		return
	}
	g.ask(pool[rand.Intn(len(pool))])
}

// shapeTones are the tones of the lesson's choice c on this question's root
// and in its inversion: what the answer given would have sounded like.
func (g *Game) shapeTones(c int) []gamut.Tone {
	if g.kind == drill.KindDegree {
		return g.degreeTones(c, g.q.root)
	}
	// BROKEN 4: in the F clef a falling one keeps its low tone
	if g.style == drill.StyleDown && !g.bass() &&
		g.q.inversion == 0 && len(g.q.tones) > 0 {
		// falling: from the same first tone, the top (Sak 178)
		return gamut.FromTop(g.shapeOf(c), g.q.tones[len(g.q.tones)-1])
	}
	t, _ := gamut.Spell(g.shapeOf(c), g.q.root)
	if g.q.inversion > 0 {
		t = gamut.Invert(t, g.q.inversion)
		// on the same octave as the question's own
		if d := g.q.tones[0].Midi - t[0].Midi; d >= 12 || d <= -12 {
			for i := range t {
				t[i].Midi += d / 12 * 12
				t[i].Diatonic += d / 12 * 7
			}
		}
	}
	return t
}

// ask builds and plays a question for the given choice on a random natural root.
func (g *Game) ask(choice int) {
	g.askOn(choice, -1)
}

// askOn does the same on a given root (diatonic step); -1 picks one at random.
func (g *Game) askOn(choice, root int) {
	sh := g.shapeOf(choice)
	inverted := g.kind == drill.KindChord && g.lesson.Inverted
	// first, second (or with a seventh third) inversion, never root position
	inversion := func(tones []gamut.Tone) int {
		return 1 + rand.Intn(2) // BROKEN 1: no third inversion
	}
	var tones, played []gamut.Tone
	inv := 0
	if g.kind == drill.KindDegree {
		tones = g.askDegree(choice)
		played = tones
	} else if root >= 0 {
		tones, _ = gamut.Spell(sh, root)
		played = tones
		if inverted {
			inv = inversion(tones)
			played = gamut.Invert(tones, inv)
		}
	} else {
		// Try roots until the spelling needs no double accidentals. Upright
		// on the phone the roots are the white keys of the shown octave.
		// A tone that falls off the keys is fine: its key is lit lighter
		// above and darker below (piano3d.go), and the answer does not ask
		// for the octave. Holding every shape on the keys made the root C
		// for every wide interval upright (Sak 30, 2026-12-10).
		first, span := gamut.MiddleC-g.shift(), rootSpan[g.kind]
		if look.Touch && look.Portrait() {
			lo := g.pianoRange().Lo
			first, span = (lo/12-1)*7, 7 // the white keys of the shown octave
		}
		if g.mode == modeBlitz && g.blitz.level >= blitzWideFrom {
			// the game: the whole staff, and two ledger lines
			// under and over it (Sak 176)
			first, span = blitzRoots(sh, g.shift())
		}
		for try := 0; try < 80 && tones == nil; try++ {
			t, simple := gamut.Spell(sh, first+rand.Intn(span))
			// BROKEN 2: a chord may have double flats
			if !simple && g.kind != drill.KindChord {
				continue
			}
			tones, played = t, t
			if inverted {
				inv = inversion(t)
				played = gamut.Invert(t, inv)
			}
		}
		if tones == nil { // no simple spelling at all: the first root
			tones, _ = gamut.Spell(sh, first)
			played = tones
		}
	}

	g.q = question{choice: choice, tones: played, root: tones[0].Diatonic,
		inversion: inv}
	g.answered = false
	g.minorPending = false
	g.asked++
	g.replays = 0
	g.bonus = bonus{}
	g.juice.advanceAt = 0
	// names still to come from the last comparison belong to it
	g.Voice.CancelTimed()
	g.blitz.timedOut = false
	// the tones never sound under the voice: what he has yet to say (the
	// new level and its words) is said first, then a breath, then the tones
	g.askedAt = look.Seconds()
	if ahead := g.Voice.Ahead(); ahead > 0 {
		g.askedAt += ahead + 0.3
	}
	// kept, not worked out once answered: duration is then the length of
	// the fasit, also for a question that was read in silence
	g.heardAt = g.askedAt + g.duration(tones)
	g.unlockAt = g.heardAt + answerPause
	g.Player.Stop()
	g.schedule = g.schedule[:0]
	g.compare = nil
	if g.silent() {
		// nothing sounds: the notes are read, answered at once, and
		// the shape plays only as the fasit, once answered
		g.heardAt, g.unlockAt = g.askedAt, g.askedAt
	} else {
		g.queueQuestion(g.askedAt)
		g.heardBySchedule()
	}
}

// heardBySchedule sets when the question is heard, and when it may be
// answered, by the tones as they are queued. They start a little after
// askedAt (queue's lead), so askedAt and the duration alone come too
// early. With nothing queued, a question that is read, the times stay.
func (g *Game) heardBySchedule() {
	if n := len(g.schedule); n > 0 {
		g.heardAt = g.schedule[n-1].at
		g.unlockAt = g.heardAt + answerPause
	}
}

// inOrder returns tones in the order they are played and written.
func (g *Game) inOrder(tones []gamut.Tone) []gamut.Tone {
	// BROKEN 3: a scale goes up when it is to go down
	if g.style != drill.StyleDown || g.kind == drill.KindScale {
		return tones
	}
	n := len(tones)
	out := make([]gamut.Tone, n)
	for i, t := range tones {
		out[n-1-i] = t
	}
	return out
}

func (g *Game) order() []gamut.Tone { return g.inOrder(g.q.tones) }
