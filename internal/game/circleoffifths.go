package game

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Kvintsirkel: the neighbour keys on the circle of fifths, heard. A
// cadence sets the home key, then a cadence in a neighbour key sounds;
// the answer is that key. The neighbours of C are the keys of its own
// degrees: F and G one step round the circle, a (the parallel minor)
// beside C, d and e beside F and G. So the shapes are the degrees
// (scaledegrees.go): the new key's tonic is the degree's tone, major on
// 1, 4 and 5, minor on 2, 3 and 6.

// circleGap is the breath between the two cadences.
const circleGap = 0.6

// circle reports whether the lesson running asks neighbour keys.
func (g *Game) circle() bool {
	if g.kind != kindDegree {
		return false
	}
	if g.mode == modeReview {
		return g.reviewCircle // the card asked
	}
	if g.program < 0 {
		// free practice on the circle's own page
		return g.mode == modeFree && g.groups[g.group].Circle
	}
	return g.programs[g.program].Circle
}

// circleMinor reports whether degree d is a minor key: 2, 3 and 6.
func circleMinor(d int) bool { return d == 1 || d == 2 || d == 5 }

// circleKey is the question's new key: its tonic and whether minor.
func (g *Game) circleKey(choice int) (tonic int, minor bool) {
	t := g.degreeTones(choice, g.q.root)[1]
	return t.midi, circleMinor(g.lesson.Choices[choice])
}

// queueCircle schedules the home cadence and then the new key's.
func (g *Game) queueCircle(at float64) {
	if g.signs() && !g.answered {
		return // read, not heard: silent till it is answered
	}
	g.queueCadence(g.q.tones[0].midi, false, at)
	t, minor := g.circleKey(g.q.choice)
	first := len(g.schedule)
	g.queueCadence(t, minor, at+cadenceLen+circleGap)
	if g.answered {
		return
	}
	// the new key's chords are not lit on the keys before the
	// answer: there the eye could read what the ear is asked
	for i := first; i < len(g.schedule); i++ {
		g.schedule[i].show = false
	}
}

// circleLen is the time from the first chord to the last of the two
// cadences.
const circleLen = cadenceLen + circleGap + 3*chordGap

// nameCircle names the key once it is got right: its name said and
// shown, as its tonic chord sounds, from at.
func (g *Game) nameCircle(at float64, color rl.Color) {
	t, minor := g.circleKey(g.q.choice)
	g.queueChord(t, minor, at)
	g.speak(g.choiceLabel(g.q.choice),
		sayStyle{color: color, size: 40, down: 60, at: at})
}

// queueChord schedules the tonic chord of a key on tonic t, at.
func (g *Game) queueChord(t int, minor bool, at float64) {
	third := 4
	if minor {
		third = 3
	}
	_, hi := g.pianoRange()
	for _, m := range []int{t - 12, t, t + third, t + 7} {
		for m > hi {
			m -= 12
		}
		g.player.Load(m)
		g.schedule = append(g.schedule,
			event{at: at, midi: m, show: true, low: m < t})
	}
}

// The circle itself is the answer board: twelve places round, a
// fifth up for each step with the clock, C at the top. The major
// keys stand in the outer ring, each one's parallel minor inside it.

// circleNames are the keys round the circle from C: major, minor.
func (l *language) circleNames() (major, minor [12]string) {
	if l == english {
		return [12]string{"C", "G", "D", "A", "E", "B", "F#", "Db",
				"Ab", "Eb", "Bb", "F"},
			[12]string{"a", "e", "b", "f#", "c#", "g#", "eb", "bb",
				"f", "c", "g", "d"}
	}
	return [12]string{"C", "G", "D", "A", "E", "H", "Fiss", "Dess",
			"Ass", "Ess", "B", "F"},
		[12]string{"a", "e", "h", "fiss", "ciss", "giss", "ess", "b",
			"f", "c", "g", "d"}
}

// circleHome is the home key's place on the circle: 0 is C.
func (g *Game) circleHome() int {
	// from the root, as the buttons' names are (choiceLabel): the
	// buttons are laid out before the question's tones are set
	root := g.q.root
	if len(g.q.tones) == 0 {
		root = 28 - g.shift()
	}
	t, _ := tonesOf(g.shapeOf(0), root)
	// seven half steps are one fifth: one place round
	return t[0].midi % 12 * 7 % 12
}

// circlePlace is where degree d's key lies: its place round, and
// whether in the inner ring. IV and ii lie one place back from home,
// V and iii one place on, vi inside home itself.
func (g *Game) circlePlace(d int) (place int, minor bool) {
	step := 0
	switch d {
	case 3, 1:
		step = -1
	case 4, 2:
		step = 1
	}
	return (g.circleHome() + step + 12) % 12, circleMinor(d)
}

// circleRect is the room the circle has: the answers' panel on a
// phone; on the Mac the right half over the piano (mac.go, macBlock).
func (g *Game) circleRect() rl.Rectangle {
	if g.screen == screenKeySig {
		return g.keySigLayout().circle // keysignatures.go
	}
	if touch && portrait() {
		return g.phone().answers
	}
	if touch {
		// lying down height is scarce: all of the panel but a rim
		p := g.phone().panel
		const rim = pad / 2
		return rl.NewRectangle(p.X+rim, p.Y+rim,
			p.Width-2*rim, p.Height-2*rim)
	}
	// the right half; the staff has the left (Sak 226)
	st := g.macStaff()
	half := float32(ScreenWidth) / 2
	return rl.NewRectangle(half, st.Y, half-margin, st.Height)
}

// The circle's discs, of its width: the inner a tritone under the
// outer, the interval that halves the octave the circle goes round.
const (
	outerSpot = 0.17
	innerSpot = outerSpot / tritone // 0.1202
)

// circleSpot is the round button of a place on the circle.
func (g *Game) circleSpot(place int, minor bool) rl.Rectangle {
	a := g.circleRect()
	d := min(a.Width, a.Height)
	// the outer buttons a sixth of the circle wide, the inner ones
	// smaller, as their ring is shorter
	size, r := outerSpot*d, d/2-outerSpot*d/2
	if minor {
		r -= (outerSpot*d+innerSpot*d)/2 + 0.012*d
		size = innerSpot * d
	}
	v := float64(place)/12*2*math.Pi - math.Pi/2 // 0 at the top
	cx := a.X + a.Width/2 + r*float32(math.Cos(v))
	cy := a.Y + a.Height/2 + r*float32(math.Sin(v))
	return rl.NewRectangle(cx-size/2, cy-size/2, size, size)
}

// placeCircle moves the answers to their places on the circle and
// makes them round.
func (g *Game) placeCircle(out []button) {
	for i := range out {
		r := g.circleSpot(g.circlePlace(g.lesson.Choices[i]))
		out[i].rect = r
		out[i].corners = roundCorners(r, 1)
		out[i].key = "" // no room for the key's number on a disc
	}
}

// drawCircleBoard draws the places that are not answers: flat and
// faint, so the whole circle is seen. The home key is gold, as
// the way home is on the keys (Sak 152): there the sound began. When
// home is an answer too, it has a ring of gold.
func (g *Game) drawCircleBoard() {
	// the answers on their places as the screen is now: when they
	// were laid out, its measures were not yet final
	g.placeCircle(g.buttons)
	g.drawCircleGlow()
	major, minor := g.tongue.circleNames()
	taken := map[[2]int]bool{}
	for _, d := range g.lesson.Choices {
		p, m := g.circlePlace(d)
		k := [2]int{p, 0}
		if m {
			k[1] = 1
		}
		taken[k] = true
	}
	home := g.circleHome()
	for i := 0; i < 24; i++ {
		p, ring := i%12, i/12
		r := g.circleSpot(p, ring == 1)
		round := roundCorners(r, 1)
		isHome := p == home && ring == 0
		if taken[[2]int{p, ring}] {
			if isHome {
				rim := grow(r, 1.12)
				drawShape(rim, roundCorners(rim, 1), colStar)
			}
			continue
		}
		name, fill, ink := major[p], colOff, colFaint
		if ring == 1 {
			name = minor[p]
		}
		if isHome {
			fill, ink = colStar, colOnStar
		}
		drawShape(r, round, fill)
		// the name never taller than fits its disc
		f, size := g.buttonFont, min(24, 0.4*r.Height)
		for size > 12 && g.widthIn(f, name, size) > r.Width-16 {
			size--
		}
		y := r.Y + (r.Height-size*textScale())/2
		g.centredIn(f, name, r.X+r.Width/2, y, size, ink)
	}
}

// drawCircleGlow lights the key that sounds while the difference is
// played: a glow round its disc in the disc's own colour, red for
// the key you named and green for the right one (Sak 162).
func (g *Game) drawCircleGlow() {
	now := rl.GetTime()
	if len(g.compare) < 2 || now >= g.compareEnd || g.chosen < 0 {
		return
	}
	// the two parts: the key you named, then the right one
	who := [2]int{g.chosen, g.q.choice}
	ink := [2]rl.Color{colWrong, colRight}
	ends := [2]float64{g.compare[1].at, g.compareEnd}
	beginFans()
	defer endFans()
	for k, seg := range g.compare[:2] {
		if now < seg.at || now >= ends[k] || who[k] >= len(g.buttons) {
			continue
		}
		// it comes up quickly and dies away before the next
		up := min(1, (now-seg.at)/0.15)
		down := min(1, (ends[k]-now)/0.4)
		strength := float32(0.9 * up * down)
		r := g.buttons[who[k]].rect
		const layers, spread = 14, float32(34)
		for i := range layers {
			s := spread * (1 - float32(i)/layers)
			c := ink[k]
			c.A = uint8(255 * strength * 1.6 / layers *
				float32(i+1) / layers)
			out := rl.NewRectangle(r.X-s/2, r.Y-s/2, r.Width+s,
				r.Height+s)
			drawShape(out, roundCorners(out, 1), c)
		}
	}
}

// openGroup opens home group p: its own home, with a card for each
// program and one for free practice, the same on every page.
func (g *Game) openGroup(p int) {
	g.group = p
	g.program = g.groups[p].Programs[0]
	g.homeGroup = p
}

// backPressed reports whether the way back is asked: esc, the back
// button or the esc button under a title.
func (g *core) backPressed() bool {
	return escape() || clicked(backButton) || clicked(g.escButton())
}

// PreviewGroup opens the page of home group i.
func (g *Game) PreviewGroup(i int) {
	g.screen, g.homeGroup, g.atPerformance = screenHome, -1, false
	g.openGroup(i)
}

// PreviewCircle opens the last circle lesson (the key moving), asked;
// answered, a wrong answer.
func (g *Game) PreviewCircle(answered bool) {
	for p, prog := range g.programs {
		if prog.Circle {
			g.startLesson(p, len(prog.Lessons)-1)
		}
	}
	g.unlockAt = 0
	if answered {
		g.answer((g.q.choice + 1) % len(g.lesson.Choices))
	}
}

// compareCircle is the difference after a wrong answer: the key you
// named, its cadence, then the right one's, each named.
func (g *Game) compareCircle() {
	t1 := rl.GetTime() + max(0.8, g.voiceAhead()+0.2)
	yours, ym := g.circleKey(g.chosen)
	right, rm := g.circleKey(g.q.choice)
	g.queueCadence(yours, ym, t1)
	t2 := t1 + cadenceLen + ringTime
	g.queueCadence(right, rm, t2)
	g.compare = []segment{
		{t1, "du svara: " + g.choiceLabel(g.chosen)},
		{t2, "rett: " + g.choiceLabel(g.q.choice)},
	}
	g.compareEnd = t2 + cadenceLen
}
