package game

import (
	"strings"

	"gehoer/internal/drill"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// segment is one part of the comparison played after a wrong answer.
type segment struct {
	at   float64
	text string
}

const (
	answerPause = 0.1 // seconds after the last tone before an answer is accepted
	ringTime    = 1.0 // seconds a shape is left to ring before the next one
)

type event struct {
	at   float64
	midi int
	sent bool // handed to the sound already, to start at its moment
	show bool // the ghost plays it on the keys also before the answer: it gives nothing away (a cadence)
	low  bool // of a cadence, below the key's own octave: lit dark
}

// duration is the time from the first to the last tone of a shape.
func (g *Game) duration(tones []tone) float64 {
	if g.signs() && !g.answered {
		return 0 // read: nothing sounds before the answer
	}
	if g.circle() {
		return circleLen // two cadences
	}
	if g.kind == drill.KindDegree {
		return cadenceLen // the cadence, then the tone
	}
	if g.style == drill.StyleTogether {
		return 0
	}
	return float64(len(tones)-1) * toneGap[g.kind]
}

// queue schedules the tones of a shape to start at the given time.
func (g *Game) queue(tones []tone, at float64) {
	// ready every tone first, and count the time from when they are ready
	for _, t := range tones {
		g.player.Load(t.midi)
	}
	// a short lead, so the first tone is not cut while the sound
	// stream wakes up
	at = max(at, look.Seconds()+0.15)
	for i, t := range g.inOrder(tones) {
		when := at
		if g.style != drill.StyleTogether {
			when += float64(i) * toneGap[g.kind]
		}
		g.schedule = append(g.schedule, event{at: when, midi: t.midi})
	}
}

func (g *Game) play() {
	g.player.Stop()
	g.schedule = g.schedule[:0]
	g.compare = nil
	g.queueQuestion(look.Seconds())
}

// startCompare plays the right shape, then the one that was answered, then
// the right one again, all on the same root, so the difference can be heard.
func (g *Game) startCompare() {
	if g.kind == drill.KindDegree {
		g.compareDegree()
		return
	}
	right := g.q.tones
	wrong := g.shapeTones(g.chosen)
	rightName, wrongName := g.shapeOf(g.q.choice).Name, g.shapeOf(g.chosen).Name

	g.player.Stop()
	g.schedule = g.schedule[:0]
	g.cancelTimed()                  // the names of an earlier comparison would come out of step
	g.piano.litUntil = [24]float64{} // no gold left from an earlier one
	// the difference begins once he has said «Høyr skilnaden» (queued just before)
	t1 := look.Seconds() + max(0.8, g.voiceAhead()+0.2)
	// each shape is given its time to ring, and its name its time to be
	// said: a chord's or a scale's name, said whole as it starts, is longer
	// than the chord, and the next must not come over it
	span := func(tones []tone, name string) float64 {
		return max(g.duration(tones)+ringTime, g.sayLength(name)+0.4)
	}
	t2 := t1 + span(right, rightName)
	t3 := t2 + span(wrong, wrongName)
	g.queue(right, t1)
	g.queue(wrong, t2)
	g.queue(right, t3)
	g.compare = []segment{{t1, "rett: " + rightName}, {t2, "du svara: " + wrongName}, {t3, "rett: " + rightName}}
	g.compareEnd = t3 + span(right, rightName)
	// each name flashes on the stave as it is played: the right one green, yours red
	g.nameAsPlayed(rightName, right, t1, look.Right, false)
	g.nameAsPlayed(wrongName, wrong, t2, look.Wrong, false)
	// and the right one again, named again, falling at the end, as one says
	// what is so
	g.nameAsPlayed(rightName, right, t3, look.Right, true)
	// and when it has rung out, as long as between the shapes: you heard
	// it, didn't you
	g.speak("Ikkje sant?", sayStyle{color: look.Ink, size: 36, down: 60, at: g.compareEnd})
}

// sayLength is how long the voice takes to say a shape's name whole, as
// nameAsPlayed says a chord's or a scale's; 0 for a name said a word to a
// tone with its tones, or not recorded.
func (g *Game) sayLength(name string) float64 {
	if g.kind == drill.KindInterval && g.style != drill.StyleTogether {
		return 0
	}
	if g.progress.VoiceOff {
		return 0
	}
	if c := g.voiceSound(g.tr(name), 0); c != nil {
		return c.Length
	}
	return 0
}

// nameAsPlayed flashes a shape's name as it starts at the given time, and
// says it. An interval played one tone after the other is said a word to a
// tone, each word as its tone sounds: «store» on the first, «tærs» on the
// second, the beat of each word on the strike of its key. Else the name is
// said whole as it starts.
//
// falling says it as a statement: the last word falling, recorded so
// (fallWord).
func (g *Game) nameAsPlayed(name string, tones []tone, at float64, color rl.Color, falling bool) {
	words := strings.Fields(g.tr(name))
	if g.kind != drill.KindInterval || g.style == drill.StyleTogether || len(words) > len(tones) {
		g.speak(name, sayStyle{color: color, size: 40, down: 60, at: at})
		return
	}
	g.speak(name, sayStyle{color: color, size: 40, down: 60, at: at, mute: true})
	// each word starts so its stressed vowel falls on the strike of its key:
	// a word whose vowel comes late starts before its tone
	played := g.inOrder(tones)
	now := look.Seconds()
	for j, w := range words {
		if falling {
			// recorded so: the last word falling (fallWord)
			w = fallWord(w, j, len(words))
		}
		t := at + float64(j)*toneGap[g.kind]
		if s := g.voiceSound(g.tr(w), 0); s != nil {
			t += g.player.Onset(played[j].midi) - s.Onset
		}
		g.speak(w, sayStyle{at: max(t, now), noText: true})
	}
}

// segmentEnd is when the part of the comparison sounding at t ends: where
// the next begins, or the comparison's end.
func (g *Game) segmentEnd(t float64) float64 {
	for _, s := range g.compare {
		if s.at > t+0.01 {
			return s.at
		}
	}
	return g.compareEnd
}

// toneDown is how long the ghost player holds a tone struck at at: its
// shape ends at the comparison's next shape, at the next in «Lytt», or a
// little after the last tone; a tone with another after it in the shape
// comes up as that one is struck (a scale, a broken chord), tones struck
// together are held together till the shape ends.
func (g *Game) toneDown(at, last float64) float64 {
	var shapeEnd float64
	switch {
	case g.compare != nil:
		shapeEnd = g.segmentEnd(at)
	case g.mode == modeListen:
		shapeEnd = g.listenAt
	default:
		shapeEnd = last + ghostHold
	}
	down := shapeEnd - 0.15
	for _, t := range g.nextAt {
		if t > at+0.01 && t < shapeEnd && t-0.04 < down {
			down = t - 0.04
		}
	}
	return down
}

// ghostHold is how long the last tone of a shape is held down, out of the
// comparison and «Lytt».
const ghostHold = 0.8

// fallWord is the key of word j of n as said in a statement: the words as
// ever, the last one falling, settled, «rein oktàv!» («fall2 oktav»), in a
// recording of its own at his usual pitch.
func fallWord(w string, j, n int) string {
	if j == n-1 {
		return "fall2 " + w
	}
	return w
}
