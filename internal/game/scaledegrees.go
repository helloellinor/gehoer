package game

import (
	"math/rand"

	"gehoer/internal/localization"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Tonetrinn: the degrees of a key heard by their function. A cadence
// (I–IV–V–I) sets the key, then one tone sounds alone; the answer is its
// name in the key, on a button or on the piano. Then the tone goes step by
// step to the tonic, each tone named: 2, 3 and 4 down to 1, 5, 6 and 7 up
// to the 1 above. The tonic is written on the staff as the first note, the
// tone asked for is hidden till the answer, as with an interval.
//
// The shapes of kindDegree are the seven degrees of the major scale, each
// a tonic and the degree above it (steps and semitones), so tonesOf spells
// them in the key. The question's first tone is the tonic, its second the
// degree; only the second is played after the cadence.

// majorSemis are the semitones of the major scale's degrees over the
// tonic, and the tonic an octave up.
var majorSemis = [...]int{0, 2, 4, 5, 7, 9, 11, 12}

// degreeShapes are the seven degrees, named as they are in c major; in
// another key the buttons name the real notes (choiceLabel).
func degreeShapes() []shape {
	var out []shape
	for d := 0; d < 7; d++ {
		out = append(out, shape{name: localization.LetterNames[d], steps: []int{d}, semis: []int{majorSemis[d]}})
	}
	return out
}

// cadence timing: the four chords, then a breath, then the tone.
const (
	chordGap   = 0.75 // from one chord of the cadence to the next
	cadenceLen = 3*chordGap + 1.15
	resolveGap = 0.5 // between the tones of the way home to the tonic
)

// degreeTonic picks the key of a question: c, or in a lesson that moves
// the key, a white key from c to a, all major keys without double sharps
// or flats.
func (g *Game) degreeTonic() int {
	c := 28 - g.shift()
	if g.lesson.Keys {
		return c + rand.Intn(6)
	}
	return c
}

// degreeTones are the tonic and degree c of the lesson, in the key of the
// question (root): the degree an octave down when it would lie above the c
// over middle c (the top key upright; lying down the keys end at the h
// below it), so every tone asked is on the keys however the phone is held. (Not from pianoRange: the layout
// asks for these tones to measure the staff, and would ask itself.)
func (g *Game) degreeTones(c, root int) []tone {
	t, _ := tonesOf(g.shapeOf(c), root)
	if t[1].midi > naturalMidi(28-g.shift())+11 {
		t[1].midi -= 12
		t[1].diatonic -= 7
	}
	return t
}

// askDegree builds a question of degree c: its key, its tones, and the
// buttons named in that key.
func (g *Game) askDegree(c int) []tone {
	g.wayNotes = nil
	tones := g.degreeTones(c, g.degreeTonic())
	g.q.root = tones[0].diatonic
	for i := range g.buttons {
		g.buttons[i].Label = g.choiceLabel(i)
	}
	if g.circle() {
		g.placeCircle(g.buttons) // the new key's places on the circle
	}
	return tones
}

// choiceLabel is what answer button i says: the shape's name, or of a
// degree the name of its note in the question's key.
func (g *Game) choiceLabel(i int) string {
	if g.kind != kindDegree {
		return g.shapeOf(i).name
	}
	root := g.q.root
	if len(g.q.tones) == 0 {
		root = 28 - g.shift()
	}
	t, _ := tonesOf(g.shapeOf(i), root)
	if g.circle() && circleMinor(g.lesson.Choices[i]) {
		// a minor key: small, as on the circle
		return g.noteNames(t[1])[0]
	}
	return capital(g.noteNames(t[1])[0])
}

// queueQuestion schedules the question's tones from at: for a degree, the
// cadence first and then the degree alone; else the shape.
func (g *Game) queueQuestion(at float64) {
	if g.kind != kindDegree {
		g.queue(g.q.tones, at)
		return
	}
	at = max(at, look.Seconds()+0.15)
	if g.circle() {
		g.queueCircle(at)
		return
	}
	g.queueCadence(g.q.tones[0].midi, false, at)
	m := g.q.tones[1].midi
	g.player.Load(m)
	g.schedule = append(g.schedule, event{at: at + cadenceLen, midi: m})
}

// queueCadence schedules a cadence (I–IV–V–I, in minor i–iv–V–i) on
// the tonic t from at.
func (g *Game) queueCadence(t int, minor bool, at float64) {
	third, sixth := 4, 9
	if minor {
		third, sixth = 3, 8
	}
	// close chords round the tonic, the root of each an octave below, as
	// they sound: lying down the key's octave is the right one and the bass
	// lies in the left (pianoLow); upright, with one octave, the bass sounds
	// as deep as ever and is lit on the key of its name. Below the key's
	// octave a tone is lit dark; a tone off the keys above it sounds in the
	// octave on them
	_, hi := g.pianoRange()
	chords := [][]int{
		{t - 12, t, t + third, t + 7}, // I
		{t - 7, t, t + 5, t + sixth},  // IV
		{t - 5, t - 1, t + 2, t + 7},  // V, major in minor too
		{t - 12, t, t + third, t + 7}, // I
	}
	for i, ch := range chords {
		seen := map[int]bool{}
		for _, m := range ch {
			for m > hi {
				m -= 12
			}
			if seen[m] {
				continue
			}
			seen[m] = true
			g.player.Load(m)
			// the ghost plays the cadence on the keys; the tone asked stays hidden
			g.schedule = append(g.schedule, event{at: at + float64(i)*chordGap, midi: m, show: true, low: m < t})
		}
	}
}

// letterKeys are the keys of the note letters c, d, e, f, g, a, h.
var letterKeys = []int32{rl.KeyC, rl.KeyD, rl.KeyE, rl.KeyF, rl.KeyG, rl.KeyA, rl.KeyH}

// answerLetter answers the degree whose note has letter l (0 = c ... 6 = h)
// in the question's key, if the lesson has it.
func (g *Game) answerLetter(l int) {
	for i := range g.lesson.Choices {
		if g.degreeTones(i, g.q.root)[1].diatonic%7 == l {
			g.answer(i)
			return
		}
	}
}

// heldOver is how long a key of the cadence stays down: past the next
// chord when that one has a tone on the same key, so the ghost holds it
// over (light ties it) and it does not come up for a moment between.
func (g *Game) heldOver(ev event, down float64) float64 {
	lo, _ := g.pianoRange()
	key := func(m int) int { return ((m-lo)%12 + 12) % 12 }
	for _, e := range g.schedule {
		if e.show && e.at > ev.at+0.01 && e.at < ev.at+chordGap+0.05 && key(e.midi) == key(ev.midi) {
			return max(down, e.at+0.1)
		}
	}
	return down
}

// wayHome is the way from a degree tone to the tonic, the tone itself
// first: 2, 3 and 4 step down to 1, 5, 6 and 7 step up to the 1 above.
func (g *Game) wayHome(d tone) []tone {
	tonic := g.q.tones[0]
	k := ((d.diatonic-tonic.diatonic)%7 + 7) % 7 // the degree, 0 for the tonic
	base := d.midi - majorSemis[k]               // the tonic in the tone's octave
	step := -1
	if k >= 4 {
		step = 1
	}
	var out []tone
	for j := k; ; j += step {
		dia := d.diatonic - k + j
		m := base + majorSemis[j]
		out = append(out, tone{diatonic: dia, midi: m, accidental: accidentalNames[m-naturalMidi(dia)]})
		if j == 0 || j == 7 {
			break
		}
	}
	// as it sounds: a tone off the keys (the 1 above, lying down) is lit
	// on its key below, in the lighter gold of a tone above (light)
	return out
}

// wayNote is a tone of the way home as the staff flashes it: from at, till
// the next one comes.
type wayNote struct {
	t  tone
	at float64
}

// keyGold is the gold a key is lit in for a tone: as light (light): plain
// on the keys, lighter for a tone above them, darker for one below. The
// way home on the staff takes it, as the key that plays it.
func (g *Game) keyGold(midi int) rl.Color {
	lo, hi := g.pianoRange()
	switch {
	case midi > hi:
		return look.StarLight
	case midi < lo:
		return look.StarDeep
	}
	return look.Star
}

// resolveDegree plays the way home from tone d, from at, each tone named
// as it sounds and written on the staff, in colour; it gives when the last
// has sounded.
func (g *Game) resolveDegree(d tone, at float64, color rl.Color) float64 {
	at = max(at, look.Seconds()+0.15)
	for i, t := range g.wayHome(d) {
		when := at + float64(i)*resolveGap
		g.player.Load(t.midi)
		g.schedule = append(g.schedule, event{at: when, midi: t.midi})
		g.speak(g.noteNames(t)[0], sayStyle{color: color, size: 40, down: 60, at: when})
		g.wayNotes = append(g.wayNotes, wayNote{t: t, at: when})
	}
	return at + float64(len(g.wayHome(d))-1)*resolveGap
}

// wayShown is a tone of the way home on the staff now, and how much of it
// shows, 0 to 1, and how bright its glow is.
type wayShown struct {
	t     tone
	alpha float32
	glow  float32
}

// wayNow are the tones of the way home showing now on the staff: each
// fades in as it sounds and out as the next fades in, the last a moment
// later, so the note steps softly up or down to the tonic; each glows as
// it is struck and the glow dies away.
func (g *Game) wayNow(now float64) []wayShown {
	const in, out, overlap = 0.08, 0.25, 0.12
	var shown []wayShown
	for i, w := range g.wayNotes {
		end := w.at + resolveGap + 0.6
		if i+1 < len(g.wayNotes) && g.wayNotes[i+1].at > w.at {
			end = g.wayNotes[i+1].at + overlap
		}
		since := now - w.at
		if since < 0 || now > end {
			continue
		}
		a := min(since/in, 1) * min((end-now)/out, 1)
		glow := min(since/0.06, 1) * max(0, 1-since/(resolveGap*1.6))
		shown = append(shown, wayShown{t: w.t, alpha: float32(a), glow: float32(glow)})
	}
	return shown
}

// compareDegree is the difference after a wrong answer: the tone you named
// going home in red, then the right one in green.
func (g *Game) compareDegree() {
	g.wayNotes = nil
	g.player.Stop()
	g.schedule = g.schedule[:0]
	g.cancelTimed()
	g.piano.litUntil = [24]float64{}
	if g.circle() {
		g.compareCircle()
		return
	}
	t1 := look.Seconds() + max(0.8, g.voiceAhead()+0.2)
	yours := g.degreeTones(g.chosen, g.q.root)[1]
	t2 := g.resolveDegree(yours, t1, look.Wrong) + ringTime
	end := g.resolveDegree(g.q.tones[1], t2, look.Right) + ringTime
	name := func(t tone) string { return capital(g.noteNames(t)[0]) }
	g.compare = []segment{{t1, "du svara: " + name(yours)}, {t2, "rett: " + name(g.q.tones[1])}}
	g.compareEnd = end
}

// degreeKey is the answer a piano key gives: the choice whose note has the
// key's name, or -1.
func (g *Game) degreeKey(p int) int {
	pc := (g.pianoLow() + p) % 12
	for i := range g.lesson.Choices {
		if t := g.degreeTones(i, g.q.root)[1]; t.midi%12 == pc {
			return i
		}
	}
	return -1
}

// PreviewDegree opens the last degree lesson (the key moving), asked and
// not yet answered; answered, a wrong answer.
func (g *Game) PreviewDegree(answered bool) {
	for p, prog := range g.programs {
		if prog.Kind == kindDegree {
			g.startLesson(p, len(prog.Lessons)-1)
		}
	}
	g.unlockAt = 0
	if answered {
		g.answer((g.q.choice + 1) % len(g.lesson.Choices))
	}
}

// PreviewDegreeWay answers the degree lesson right and shows the way home
// at its second tone.
func (g *Game) PreviewDegreeWay() {
	g.PreviewDegree(false)
	g.askOn(3, -1) // the 4: a way of four steps down
	g.unlockAt = 0
	g.answer(g.q.choice)
	if len(g.wayNotes) > 1 {
		d := look.Seconds() - g.wayNotes[1].at - 0.05
		for i := range g.wayNotes {
			g.wayNotes[i].at += d
		}
	}
}
