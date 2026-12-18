package game

import (
	"gehoer/internal/look"
	"math/rand"
	"strings"

	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The voice: a deep man's voice reads out the big moments of the game. The
// lines are made beforehand (packaging/stemme.py) as one mp3 per line in
// assets/stemme, named after the text; a line with no file is left unsaid.
// The game waits for the voice before it plays the next question, so the
// ear is free when the tones come.

const voiceDir = "assets/stemme/"

// line is one thing to say, and what happens on the screen and in the hand
// the moment it is said, so word, sparks and buzz come together.
type line struct {
	sound   *sound.Clip // nil: nothing to hear (no recording, or the voice is off)
	onStart func()
	gap     float64 // a breath of silence before it
	at      float64 // not before this time (0: as soon as its turn comes)
	show    string  // what flashes on the stave as it is said: the very words
	style   sayStyle
	sent    bool    // a timed line's sound handed over already (sound.Ahead)
	hold    float64 // a part of a longer line shown on its own: how long it stays
	part    bool    // a later part of a line being said (flashSaid)
}

// flashSaid flashes what is said, for as long as it takes to say. A line
// too long to stand in the flash spot at a good size is shown in parts,
// clause by clause, each as its words are said, in place of the one before:
// never one long line shrunk small.
func (g *Game) flashSaid(text string, st sayStyle, now, length float64) {
	parts := []string{text}
	if !g.flashFits(text, st.size) {
		parts = clauses(text)
	}
	total := 0
	for _, p := range parts {
		total += len([]rune(p))
	}
	done := 0
	for i, p := range parts {
		n := len([]rune(p))
		share := length * float64(n) / float64(total)
		at := now + length*float64(done)/float64(total)
		done += n
		if i == 0 {
			g.flashWords(p, st, now)
			g.holdFlash(share)
			continue
		}
		// the next part comes as its words are said
		g.voice.later = append(g.voice.later, line{at: at, show: p, style: st, hold: share, part: true})
	}
}

// clauses splits a line after each comma and each sentence's end; a word
// or two on their own («Å,») go with what follows.
func clauses(text string) []string {
	var out []string
	start := 0
	r := []rune(text)
	for i := 0; i < len(r)-1; i++ {
		if strings.ContainsRune(",.!?", r[i]) && r[i+1] == ' ' && i+1-start >= 8 {
			out = append(out, string(r[start:i+1]))
			start = i + 2
		}
	}
	return append(out, string(r[start:]))
}

// sayStyle is how a line's words flash: colour, size, and how far below
// the middle of the stave (negative: above).
type sayStyle struct {
	color      rl.Color
	size, down float32
	gap, at    float64
	onKey      bool // the words are written on a piano key, not flashed on the staff
	onTitle    bool // the words flash in the header's title, not on the staff
	mute       bool // shown, not said
	comma      bool // ends on a comma: what comes next starts in its pause
	noText     bool // said, not shown
	level      int  // how strong the flash is: 0 plain, up to 4 jackpot
}

type voice struct {
	sounds  map[string]*sound.Clip // by path, once loaded
	queue   []line
	timed   []line // lines tied to a moment (the names during a comparison): not queued behind the others
	later   []line // parts of a long line still to flash (flashSaid), joined to timed next frame
	playing *sound.Clip
	until   float64 // when the line now playing ends
}

// say queues a line, in the language shown; onStart, if given, runs the
// moment the voice begins it.
func (g *Game) say(text string, onStart ...func()) {
	g.speak(text, sayStyle{color: look.Ink, size: 36, down: 60}, onStart...)
}

// speak queues a line, said one of its ways at random, and the words of
// that very way flash on the stave as he says them: what is written is
// always what is said. onStart, if given, runs at the same moment. With
// the voice off, or no recording yet, the words still flash in their turn.
func (g *core) speak(text string, st sayStyle, onStart ...func()) {
	v := &g.voice
	key := g.Tr(text)
	ways := spokenOf(text)
	i := rand.Intn(len(ways))
	l := line{gap: st.gap, at: st.at, style: st,
		show: g.Tr(shownAs(ways[i]))}
	if st.noText {
		l.show = ""
	}
	if !g.progress.VoiceOff && !st.mute {
		// the way chosen, if it is recorded; else another that is
		if voicePath(g.Tongue, key, i) == "" {
			var have []int
			for j := range ways {
				if voicePath(g.Tongue, key, j) != "" {
					have = append(have, j)
				}
			}
			if len(have) > 0 {
				i = have[rand.Intn(len(have))]
				l.show = g.Tr(shownAs(ways[i]))
			}
		}
		l.sound = g.voiceSound(key, i)
	}
	if len(onStart) > 0 {
		l.onStart = onStart[0]
	}
	if st.at > 0 {
		// tied to a moment: said exactly then, whatever else is being said
		v.timed = append(v.timed, l)
		return
	}
	v.queue = append(v.queue, l)
}

// cancelTimed drops the lines tied to moments not yet come: a new
// comparison sets its own. The parts of a long line being said now are
// kept (flashSaid): its words are on their way, and «litt til?» is
// still to be shown when the next question comes.
func (g *core) cancelTimed() {
	var keep []line
	for _, l := range append(g.voice.timed, g.voice.later...) {
		if l.part {
			keep = append(keep, l)
			continue
		}
		if l.sent {
			l.sound.Stop() // handed over ahead: it would still sound
		}
	}
	g.voice.timed, g.voice.later = nil, keep
}

// updateVoice starts the next line when the last one is done.
func (g *Game) updateVoice(now float64) {
	v := &g.voice
	v.timed, v.later = append(v.timed, v.later...), nil
	// the lines tied to a moment, each at its moment
	keep := v.timed[:0]
	for _, l := range v.timed {
		if l.sound != nil && !l.sent && now >= l.at-sound.Ahead {
			// the word starts on the sound's clock at its moment, so it
			// falls on its tone, also handed over ahead
			l.sound.PlayIn(l.at - now)
			l.sent = true
		}
		if l.at > now {
			keep = append(keep, l)
			continue
		}
		if l.show != "" && !l.style.onKey && !l.style.onTitle {
			g.flashSaid(l.show, l.style, now, voiceLength(l.sound)+l.hold)
		}
		if l.onStart != nil {
			l.onStart()
		}
		if l.sound != nil && !l.sent {
			l.sound.Play()
		}
	}
	v.timed = keep
	if now < v.until || len(v.queue) == 0 {
		return
	}
	l := v.queue[0]
	if l.at > now {
		return // its moment has not come
	}
	if l.gap > 0 {
		// a breath first: the line waits its turn again after it
		v.queue[0].gap = 0
		v.until = now + l.gap
		return
	}
	v.queue = v.queue[1:]
	if l.show != "" && !l.style.onKey && !l.style.onTitle {
		g.flashSaid(l.show, l.style, now, voiceLength(l.sound))
	}
	if l.onStart != nil {
		l.onStart()
	}
	if l.sound == nil {
		return
	}
	v.playing = l.sound
	v.playing.Play()
	v.until = now + voiceLength(l.sound) + 0.08
	if l.style.comma {
		// the next line's own breath before its first word falls into the
		// comma's pause, so the two are one sentence, not two
		v.until -= 0.3
	}
}

// voiceAhead is how long the voice has yet to speak: what is playing and
// what is waiting.
func (g *core) voiceAhead() float64 {
	v := &g.voice
	t := max(0, v.until-look.Seconds())
	for _, l := range v.queue {
		t += l.gap // the breath before it
		if l.sound != nil {
			t += voiceLength(l.sound) + 0.08
		}
	}
	return t
}

// voiceBusy reports whether the voice is speaking or has more to say.
func (g *core) voiceBusy(now float64) bool {
	return now < g.voice.until || len(g.voice.queue) > 0
}

// hush stops the voice, when leaving the game.
func (g *core) hush() {
	if g.voice.until > look.Seconds() && g.voice.playing != nil {
		g.voice.playing.Stop()
	}
	g.voice.queue, g.voice.timed, g.voice.later, g.voice.until = nil, nil, nil, 0
}
