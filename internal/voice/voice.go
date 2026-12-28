// Package voice is the spoken voice: a deep man's voice reads out the big
// moments of the game. The lines are made beforehand (packaging/stemme.py)
// as one mp3 per line in assets/stemme, named after the text; a line with
// no file is left unsaid. The game waits for the voice before it plays the
// next question, so the ear is free when the tones come.
//
// The package never sees the game: the language, the setting and the
// game's own words come in as plain values, and what flashes on the
// screen goes out through the functions it is given.
package voice

import (
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"math/rand"
	"strings"
	"unicode"

	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const voiceDir = "assets/stemme/"

// line is one thing to say, and what happens on the screen and in the hand
// the moment it is said, so word, sparks and buzz come together.
type line struct {
	// nil: nothing to hear (no recording, or the voice is off)
	sound   *sound.Clip
	onStart func()
	gap     float64 // a breath of silence before it
	at      float64 // the moment it is tied to; 0 in the queue
	// what flashes on the stave as it is said: the very words
	show  string
	style Style
	// a part of a longer line shown on its own: how long it stays
	hold float64
	part bool // a later part of a line being said (FlashSaid)
	// silent: the language has no recordings (Language.Spoken), so the
	// words must be read, not heard (readSilently)
	silent bool
}

// FlashSaid flashes what is said, for as long as it takes to say. All words
// have one size, so a line there is no room for (fits tells) is shown in
// parts, each as its words are said, in place of the one before. flash
// shows the first part now, for share seconds; the rest come through
// Update.
func (v *Voice) FlashSaid(text string, st Style, now, length float64,
	fits func(string) bool, flash func(part string, share float64)) {
	parts := inParts(text, fits)
	total := 0
	for _, p := range parts {
		total += len([]rune(p))
	}
	if length <= 0 && len(parts) > 1 {
		// with the voice off nothing tells how long a part is to
		// stand: as long as it takes to read
		length = float64(total)/readRate + float64(len(parts))*0.4
	}
	done := 0
	for i, p := range parts {
		n := len([]rune(p))
		share := length * float64(n) / float64(total)
		at := now + length*float64(done)/float64(total)
		done += n
		if i == 0 {
			flash(p, share)
			continue
		}
		// the next part comes as its words are said
		v.later = append(v.later, line{at: at, show: p, style: st,
			hold: share, part: true})
	}
}

// readRate is how many letters a second a part is read at, silently: a
// little slower than it is written.
const readRate = 18

// inParts splits a line into parts that fit: the clauses it has, and one
// too long still where its words part. A word that does not fit alone is a
// part all the same.
func inParts(text string, fits func(string) bool) []string {
	if fits(text) {
		return []string{text}
	}
	var out []string
	for _, clause := range clauses(text) {
		part := ""
		for _, word := range localization.Words(clause) {
			longer := word
			if part != "" {
				longer = part + " " + word
			}
			if part != "" && !fits(longer) {
				out = append(out, part)
				longer = word
			}
			part = longer
		}
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

// clauses splits a line after each comma and each sentence's end; a word
// or two on their own («Å,») go with what follows.
func clauses(text string) []string {
	var out []string
	start := 0
	r := []rune(text)
	for i := 0; i < len(r)-1; i++ {
		if strings.ContainsRune(",.!?", r[i]) && r[i+1] == ' ' &&
			i+1-start >= 8 {
			out = append(out, string(r[start:i+1]))
			start = i + 2
		}
	}
	return append(out, string(r[start:]))
}

// Style is how a line is shown and said: how its words look and where they
// stand, when it comes, and whether it is seen, heard or both.
type Style struct {
	Color rl.Color
	Size  float32
	Down  float32 // how far below the staff's middle (negative: above)

	// Gap is a breath of silence before the line, in seconds. A line with
	// At has none.
	Gap float64
	// At ties the line to a moment (look.Seconds): said exactly then,
	// whatever else is being said. 0: in its turn, after the lines before.
	At float64
	// From keeps the line back until then, in its turn (look.Seconds)
	From float64
	// ends on a comma: what comes next starts in its pause
	Comma bool

	Mute   bool // shown, not said
	NoText bool // said, not shown
	// the words flash in the header's title, not on the staff
	OnTitle bool
	// shown with the letters it has, not a sentence's capital: «d.» is
	// the key of D minor, and «D.» that of D major
	KeepCase bool
	Level    int // how strong the flash is: 0 plain, up to 4 jackpot
}

// The pauses between two lines, in seconds.
const (
	// restAfter is the pause after a line, before the next begins.
	restAfter = 0.08
	// commaOverlap is how much sooner the next line begins after one that
	// ends on a comma: its own breath before its first word falls into the
	// comma's pause, so the two are one sentence, not two.
	commaOverlap = 0.3
)

// Voice is what the voice has to say, and what it is saying.
//
// Its clock is look.Seconds. Update and Busy are handed the time, so that a
// frame has one; Ahead and Hush, which are called from anywhere, ask for it
// themselves.
type Voice struct {
	sounds map[string]*sound.Clip // by path, once loaded
	queue  []line
	// lines tied to a moment (the names during a comparison): not queued
	// behind the others
	Timed []line
	// parts of a long line still to flash (FlashSaid), joined to Timed
	// next frame
	later   []line
	playing *sound.Clip
	// Until is when the next line in turn may begin: when the one playing
	// has ended, with the pause after it, or a breath is over. The endless
	// game sets it too, to hold the voice till its tones are done.
	Until float64
	// saidTimed is the line of Timed last begun: it may still sound
	saidTimed *sound.Clip
}

// Speak queues a line, said one of its ways at random, and the words of
// that very way flash on the stave as he says them: what is written is
// always what is said. onStart, if given, runs at the same moment. With
// the voice off, or no recording yet, the words still flash in their
// turn. l is the language shown, ranks the names of the ranks
// (SpokenOf).
func (v *Voice) Speak(l *localization.Language, off bool, ranks []string,
	text string, st Style, onStart ...func()) {
	key := l.Tr(text)
	ways := SpokenOf(text, ranks)
	i := rand.Intn(len(ways))
	ln := line{gap: st.Gap, at: st.At, style: st,
		show: shown(l, text, ways[i]), silent: !l.Spoken()}
	if st.NoText {
		ln.show = ""
	}
	if !off && !st.Mute {
		// the way chosen, if it is recorded; else another that is
		if voicePath(l, key, i) == "" {
			var have []int
			for j := range ways {
				if voicePath(l, key, j) != "" {
					have = append(have, j)
				}
			}
			if len(have) > 0 {
				i = have[rand.Intn(len(have))]
				ln.show = shown(l, text, ways[i])
			}
		}
		ln.sound = v.Sound(l, key, i)
	}
	if st.KeepCase {
		ln.show = sentence(key)
	}
	if len(onStart) > 0 {
		ln.onStart = onStart[0]
	}
	if st.At > 0 {
		// tied to a moment: said exactly then, whatever else is being
		// said
		v.Timed = append(v.Timed, ln)
		return
	}
	v.queue = append(v.queue, ln)
}

// Then does f in its turn, when all that waits now is said.
func (v *Voice) Then(f func()) {
	v.queue = append(v.queue, line{onStart: f})
}

// CancelTimed drops the lines tied to moments not yet come: a new
// comparison sets its own. The parts of a long line being said now are
// kept (FlashSaid): its words are on their way, and «litt til?» is
// still to be shown when the next question comes.
func (v *Voice) CancelTimed() {
	var keep []line
	for _, l := range append(v.Timed, v.later...) {
		if l.part {
			keep = append(keep, l)
		}
	}
	v.Timed, v.later = nil, keep
}

// Update starts the next line when the last one is done. flash shows
// the words of a line as it is said, for length seconds.
func (v *Voice) Update(now float64,
	flash func(text string, st Style, now, length float64)) {
	v.Timed, v.later = append(v.Timed, v.later...), nil
	// the lines tied to a moment, each at its moment
	keep := v.Timed[:0]
	for _, l := range v.Timed {
		if l.at > now {
			keep = append(keep, l)
			continue
		}
		if l.sound != nil {
			l.sound.Play()
			v.saidTimed = l.sound
		}
		if l.show != "" && !l.style.OnTitle {
			flash(l.show, l.style, now, voiceLength(l.sound)+l.hold)
		}
		if l.onStart != nil {
			l.onStart()
		}
	}
	v.Timed = keep
	if now < v.Until || len(v.queue) == 0 {
		return
	}
	l := v.queue[0]
	if now < l.style.From {
		return
	}
	if l.gap > 0 {
		// a breath first: the line waits its turn again after it
		v.queue[0].gap = 0
		v.Until = now + l.gap
		return
	}
	v.queue = v.queue[1:]
	if l.silent && len(v.queue) > 0 {
		l = v.readSilently(l, now)
	}
	if l.show != "" && !l.style.OnTitle {
		flash(l.show, l.style, now, voiceLength(l.sound))
	}
	if l.onStart != nil {
		l.onStart()
	}
	if l.sound == nil {
		return
	}
	v.playing = l.sound
	v.playing.Play()
	v.Until = now + voiceLength(l.sound) + restAfter
	if l.style.Comma {
		v.Until -= commaOverlap
	}
}

// readSilently makes the line l, which nobody says, readable though others
// wait behind it: the next would else take its place on the staff at once.
// One that ends on a comma takes the next with it, «Bien, quinte juste.»;
// any other stands for as long as it takes to read.
func (v *Voice) readSilently(l line, now float64) line {
	next := v.queue[0]
	if l.style.Comma && next.silent && next.gap == 0 &&
		!l.style.OnTitle && l.show != "" && next.show != "" {
		after := next.show
		if !next.style.KeepCase {
			r := []rune(after)
			r[0] = unicode.ToLower(r[0])
			after = string(r)
		}
		l.show += " " + after
		first, second := l.onStart, next.onStart
		l.onStart = func() {
			if first != nil {
				first()
			}
			if second != nil {
				second()
			}
		}
		v.queue = v.queue[1:]
	}
	if len(v.queue) > 0 && l.show != "" {
		v.Until = now + float64(len([]rune(l.show)))/readRate
	}
	return l
}

// Ahead is how long the voice has yet to speak: what is left of the line
// playing, and the lines waiting in turn. Lines tied to a moment (Style.At)
// are not counted. When the last line waiting ends on a comma, the answer is
// commaOverlap too long.
func (v *Voice) Ahead() float64 {
	now := look.Seconds()
	t := max(0, v.Until-now)
	for i, l := range v.queue {
		t = max(t, l.style.From-now) + l.gap // the breath before it
		if l.sound != nil {
			t += voiceLength(l.sound) + restAfter
			if l.style.Comma && i < len(v.queue)-1 {
				t -= commaOverlap
			}
		}
	}
	return t
}

// Busy reports whether the voice is speaking or has more to say.
func (v *Voice) Busy(now float64) bool {
	return now < v.Until || len(v.queue) > 0
}

// Waiting is how many lines wait for their turn, said or only shown.
func (v *Voice) Waiting() int { return len(v.queue) }

// Hush stops the voice at once, in the middle of a word, and forgets
// what was waiting: when the player leaves, and when a wrong answer cuts
// him off.
func (v *Voice) Hush() {
	if v.Until > look.Seconds() && v.playing != nil {
		v.playing.Stop()
	}
	if v.saidTimed != nil {
		v.saidTimed.Stop() // no harm if it is done already
	}
	v.saidTimed = nil
	v.queue, v.Timed, v.later, v.Until = nil, nil, nil, 0
}
