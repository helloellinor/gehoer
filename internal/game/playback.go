package game

import (
	"strings"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/look"
	"gehoer/internal/quiz"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// answerPause is how many seconds after the last tone an answer is
// accepted.
const answerPause = 0.1

// duration is the time from the first tone to the last of a question with
// these tones.
func (qn *question) duration(tones []gamut.Tone) float64 {
	return qn.asks.Length(qn.round(), len(tones))
}

// queueQuestion has h sound the question from at.
func (qn *question) queueQuestion(h quiz.Host, at float64) {
	qn.asks.Ask(h, qn.round(), &qn.q, at)
}

func (g *Game) play() {
	g.stopPlaying()
	g.queueQuestion(g.host(), look.Seconds())
}

// stopPlaying stops the tones, those still to come with them, and the
// difference after a wrong answer if it is being played.
func (g *Game) stopPlaying() {
	g.StopTones()
	g.compare = nil
}

// startCompare plays the right answer and the one that was given, each
// named, so the difference can be heard.
func (g *Game) startCompare() {
	g.q.Way = nil
	g.StopTones()
	// the names of an earlier comparison would come out of step
	g.Voice.CancelTimed()
	g.piano.lights.Clear() // no gold left from an earlier one
	// the difference begins once he has said «Høyr skilnaden» (queued
	// just before)
	at := look.Seconds() + max(0.8, g.Voice.Ahead()+0.2)
	g.compare, g.compareEnd = g.asks.Compare(g.host(), g.round(), &g.q,
		g.chosen, at)
}

// sayLength is how long the voice takes to say a shape's name whole, as
// nameAsPlayed says a chord's or a scale's; 0 for a name said a word to a
// tone with its tones, or not recorded.
func (g *Game) sayLength(name string) float64 {
	if g.traits.WordTone && g.style != drill.StyleTogether {
		return 0
	}
	if g.Progress.VoiceOff {
		return 0
	}
	if c := g.Voice.Sound(g.Tongue, g.Tr(name), 0); c != nil {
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
// (voice.FallWord).
func (g *Game) nameAsPlayed(name string, tones []gamut.Tone, at float64,
	color rl.Color, falling bool) {
	words := strings.Fields(g.Tr(name))
	if !g.traits.WordTone || g.style == drill.StyleTogether ||
		len(words) > len(tones) {
		g.speak(name, voice.Style{Color: color, Size: 40, Down: 60,
			At: at, KeepCase: g.traits.NoteNames})
		return
	}
	g.speak(name, voice.Style{Color: color, Size: 40, Down: 60, At: at,
		Mute: true})
	// each word starts so its stressed vowel falls on the strike of its key:
	// a word whose vowel comes late starts before its tone
	played := g.inOrder(tones)
	now := look.Seconds()
	for j, w := range words {
		if falling {
			// recorded so: the last word falling
			// (voice.FallWord)
			w = voice.FallWord(w, j, len(words))
		}
		t := at + float64(j)*g.traits.ToneGap
		if s := g.Voice.Sound(g.Tongue, g.Tr(w), 0); s != nil {
			t += g.Player.Onset(played[j].Midi) - s.Onset
		}
		g.speak(w, voice.Style{At: max(t, now), NoText: true})
	}
}

// segmentEnd is when the part of the comparison sounding at t ends: where
// the next begins, or the comparison's end.
func (g *Game) segmentEnd(t float64) float64 {
	for _, s := range g.compare {
		if s.At > t+0.01 {
			return s.At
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
