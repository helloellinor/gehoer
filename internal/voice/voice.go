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
	"slices"
	"strings"
	"unicode/utf8"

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
	// with the voice off: when the lines tied to a moment that were
	// spoken before this one are read
	after float64
	// what flashes on the stave as it is said: the very words
	show  string
	style Style
	// a part of a longer line shown on its own: how long it stays
	hold float64
	// no line, but a stop for those after it (HoldWhile)
	busy func() bool
}

// FlashSaid flashes what is said, for as long as it takes to say. All words
// have one size, so a line there is no room for (fits tells) is shown in
// parts, each as its words are said, in place of the one before. flash
// shows the first part now, for share seconds; the rest come through
// Update.
func (v *Voice) FlashSaid(text string, st Style, now, length float64,
	fits func(string) bool, flash func(part string, share float64)) {
	parts := []string{text}
	if !st.Part {
		parts = Parts(text, fits)
	}
	read := length <= 0 && st.Wait // each part is, before the next
	weight := func(part string) float64 {
		if read {
			return readTime(part)
		}
		return float64(len([]rune(part)))
	}
	total := 0.0
	for _, p := range parts {
		total += weight(p)
	}
	if read {
		length = total
		v.read = now + length
	} else if length <= 0 && len(parts) > 1 {
		// with the voice off nothing tells how long a part is to
		// stand: as long as it takes to read
		length = total/readRate + float64(len(parts))*0.4
	}
	done := 0.0
	for i, p := range parts {
		n := weight(p)
		share := length * n / total
		at := now + length*done/total
		done += n
		if i == 0 {
			flash(p, share)
			continue
		}
		// the next part comes as its words are said
		st.Part = true
		v.later = append(v.later, line{at: at, show: p, style: st,
			hold: share})
	}
}

// readRate is how many letters a second a part is read at, silently: a
// little slower than it is written.
const readRate = 18

// readTime is how long words shown together take to read.
func readTime(text string) float64 {
	return float64(len([]rune(text)))/readRate + 0.4
}

// readTime is how long l takes to read, in the parts it is shown in.
func (v *Voice) readTime(l *line) float64 {
	parts := []string{l.show}
	if v.Fits != nil && !l.style.Part {
		parts = Parts(l.show, func(part string) bool {
			return v.Fits(l.show, part, l.style)
		})
	}
	t := 0.0
	for _, p := range parts {
		t += readTime(p)
	}
	return t
}

// waits reports whether the words of l are to be read before the next line.
func (l *line) waits() bool {
	return l.sound == nil && l.style.Wait && l.show != "" &&
		!l.style.OnTitle
}

// Parts splits a line into parts that fit: the clauses it has, and one too
// long still where its words part. A word that does not fit alone is a part
// all the same.
func Parts(text string, fits func(string) bool) []string {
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
	return evened(out, fits)
}

// shortPart is how many letters a part must have to be read before the next
// takes its place.
const shortPart = 8

// evened is parts with none so short that it only flickers past, where that
// can be helped: a short one goes with the part before it if they fit
// together, or takes words from its end, or else goes with the one after. Two
// short ones in a row go together first.
func evened(parts []string, fits func(string) bool) []string {
	out := parts[:0:0]
	for i := 0; i < len(parts); i++ {
		part := parts[i]
		if letters(part) >= shortPart {
			out = append(out, part)
			continue
		}
		both, joins := "", false // with the one after
		if i+1 < len(parts) {
			both = part + " " + parts[i+1]
			joins = fits(both)
		}
		if n := len(out); n > 0 {
			before := &out[n-1]
			if all := *before + " " + part; fits(all) {
				*before = all
				continue
			}
			if !joins || letters(parts[i+1]) >= shortPart {
				*before, part = share(*before, part, fits)
				joins = joins && part == parts[i]
			}
		}
		if joins {
			parts[i+1] = both
			continue
		}
		out = append(out, part)
	}
	return out
}

// share moves words from the end of a to the start of b, for as long as that
// makes the shorter of the two longer.
func share(a, b string, fits func(string) bool) (string, string) {
	for {
		words := localization.Words(a)
		if len(words) < 2 {
			return a, b
		}
		last := words[len(words)-1]
		less := strings.Join(words[:len(words)-1], " ")
		more := last + " " + b
		if !fits(more) || min(letters(less), letters(more)) <=
			min(letters(a), letters(b)) {
			return a, b
		}
		a, b = less, more
	}
}

// letters is how many letters and signs s has.
func letters(s string) int { return utf8.RuneCountInString(s) }

// clauses splits a line after each comma, colon and sentence's end; a word
// or two on their own («Å,») go with what follows.
func clauses(text string) []string {
	var out []string
	start := 0
	r := []rune(text)
	for i := 0; i < len(r)-1; i++ {
		if strings.ContainsRune(",.:!?", r[i]) && r[i+1] == ' ' &&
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

	// Wait keeps the next line back until this one is read, when nothing
	// is said; else the two would flash in each other's place. With the
	// voice off Speak sets it for every line.
	Wait bool

	Mute   bool // shown, not said
	NoText bool // said, not shown
	// a later part of a line being said (FlashSaid): not parted again,
	// for the time it stands is reckoned for all of it
	Part bool
	// the words flash in the header's title, not on the staff
	OnTitle bool
	// shown with the letters it has, not a sentence's capital: «d.» is
	// the key of D minor, and «D.» that of D major
	KeepCase bool
	Level    int // how strong the flash is: 0 plain, up to 4 jackpot
	// Hot words stay red-hot in the piano's wood, and are seen at a
	// glance: they say to hurry
	Hot bool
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
	// Fits reports whether part of the line text has room where it is
	// shown, for Ahead to know its parts; nil: every line has
	Fits func(text, part string, st Style) bool
	// Dice throws for the way a line is said, 0 to n-1; nil: the dice
	// all throw. A test has some of its own, so the voice does not
	// change which questions its seed gives.
	Dice func(n int) int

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
	// read is when the words now shown are read, with the voice off: no
	// others come in their place before
	read float64
	// saidTimed is the line of Timed last begun: it may still sound
	saidTimed *sound.Clip
	// said is which ways each line has been said, for pick, and last the
	// words chosen last, of any line
	said map[string][]int
	last string
	// lastPraise is the praise chosen last, before whatever name
	lastPraise string
	// what Ready has made ready: the way each line will be said next, by
	// its text, and the recordings asked for, by path
	next map[string]int
	want map[string]bool
	// coming are the lines Ready has yet to prepare
	coming *toReady
	// paths are where the recordings of the lines asked for lie (pathsOf)
	paths map[lineIn][]string
	// used are the sounds loaded, the one last asked for last
	used []string
}

// Speak queues a line, said one of its ways (pick), and the words of
// that very way flash on the stave as he says them: what is written is
// always what is said. onStart, if given, runs at the same moment. With
// the voice off, or no recording yet, the words still flash in their
// turn. l is the language shown, ranks the names of the ranks
// (SpokenOf). A line there is no way to say is silent and shows nothing,
// but onStart still runs in its turn.
func (v *Voice) Speak(l *localization.Language, off bool, ranks []string,
	text string, st Style, onStart ...func()) {
	st.Wait = st.Wait || off
	ln := line{gap: st.Gap, at: st.At, style: st}
	if ways := SpokenOf(text, ranks); len(ways) > 0 {
		v.word(&ln, l, off || st.Mute, text, ways)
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
	if ln.waits() {
		for i := range v.Timed {
			if t := &v.Timed[i]; t.waits() {
				ln.after = max(ln.after,
					t.at+v.readTime(t))
			}
		}
	}
	v.queue = append(v.queue, ln)
}

// word gives ln its words and its recording: the line text, said one of
// ways, of which there is one at least. With mute it has only the words.
func (v *Voice) word(ln *line, l *localization.Language, mute bool,
	text string, ways []string) {
	key := l.Tr(text)
	have := v.haveOf(l, key, len(ways), mute)
	i, chosen := v.next[text]
	if chosen && slices.Contains(have, i) {
		v.tell(text, ways, i, have) // it lies ready (Ready)
	} else {
		i = v.pick(text, ways, have)
	}
	delete(v.next, text)
	ln.show = shown(l, text, ways[i])
	if ln.style.NoText {
		ln.show = ""
	}
	if !mute {
		p := v.pathsOf(l, key, len(ways))[i]
		if Unready != nil && p != "" && !v.asked(text, p) {
			Unready(p)
		}
		ln.sound = v.Sound(l, key, i)
	}
	if ln.style.KeepCase {
		ln.show = sentence(key)
	}
}

// HoldWhile keeps the lines spoken after it back, when all that waits now is
// said, for as long as busy says so.
func (v *Voice) HoldWhile(busy func() bool) {
	v.queue = append(v.queue, line{busy: busy})
}

// InParts reports whether parts of a long line are still to flash.
func (v *Voice) InParts() bool {
	part := func(l line) bool { return l.style.Part }
	return slices.ContainsFunc(v.Timed, part) ||
		slices.ContainsFunc(v.later, part)
}

// CancelTimed drops the lines tied to moments not yet come: a new
// comparison sets its own. The parts of a long line being said now are
// kept (FlashSaid): its words are on their way, and «litt til?» is
// still to be shown when the next question comes.
func (v *Voice) CancelTimed() {
	var keep []line
	for _, l := range append(v.Timed, v.later...) {
		if l.style.Part {
			keep = append(keep, l)
		}
	}
	v.Timed, v.later = nil, keep
}

// Update starts the next line when the last one is done. flash shows
// the words of a line as it is said, for length seconds.
func (v *Voice) Update(now float64,
	flash func(text string, st Style, now, length float64)) {
	v.letGo()
	v.readySome()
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
	if now < l.style.From || l.busy != nil && l.busy() {
		return
	}
	if l.gap > 0 {
		// a breath first: the line waits its turn again after it
		v.queue[0].gap = 0
		v.Until = now + l.gap
		return
	}
	if l.show != "" && !l.style.OnTitle && now < max(v.read, l.after) {
		return // the words before it are not read yet
	}
	v.queue = v.queue[1:]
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
	return v.readAhead(t)
}

// readAhead is t, or longer when with the voice off it takes longer to read
// the words now shown and those that wait.
func (v *Voice) readAhead(t float64) float64 {
	now := look.Seconds()
	t = max(t, v.read-now)
	for i := range v.queue {
		if l := &v.queue[i]; l.waits() {
			t = max(t, l.after-now) + v.readTime(l)
		}
	}
	return t
}

// Unread is how long the words now shown, with the voice off, have yet to
// stand to be read.
func (v *Voice) Unread(now float64) float64 { return max(0, v.read-now) }

// Busy reports whether the voice is speaking or has more to say. Words that
// only stand to be read are not counted (Unread).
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
	v.queue, v.Timed, v.later = nil, nil, nil
	v.Until, v.read = 0, 0
}
