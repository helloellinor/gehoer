package game

import (
	"math"
	"math/rand"

	"gehoer/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Rytme: a bar is heard, then it is played in. Four beats are counted
// in, the bar sounds over the beat, and the player strikes it back on
// the pad (the space bar on the Mac). Only the time between the
// strokes is judged, from the first one on, so a slow sound card or
// a late start costs nothing. The bar is shown once it is answered:
// ear first.

// The cells a bar is built of, each one beat long but ta-a, which is
// two. A lesson's Choices are indices into these.
const (
	cellTa    = iota // one stroke on the beat
	cellTaka         // two strokes: on the beat and half way
	cellTaa          // one stroke held for two beats
	cellPause        // a beat of silence
)

var cellNames = [...]string{"ta", "ta-ka", "ta-a", ""}

// rhythmBeats is the length of a bar; rhythmTone is what it sounds on.
const rhythmBeats, rhythmTone = 4, 67

// The states of a rhythm question.
const (
	rhythmPlays = iota // the count and the bar are sounding
	rhythmWaits        // the player strikes it in
	rhythmDone         // judged: the bar and the strokes are shown
)

// cue is a sound to come: a beat's click, or the bar's tone.
type cue struct {
	at   float64
	tone bool
	sent bool
}

// rhythm is the rhythm exercise as it runs.
type rhythm struct {
	p, n         int     // program and lesson; p < 0: free practice
	cells        []int   // what its bars are built of
	beat         float64 // seconds a beat lasts
	total        int     // questions; 0: endless
	asked, right int
	listen       bool // only heard and shown, nothing asked

	bar    []int     // the cells of the bar asked
	onsets []float64 // its strokes, in beats from its start
	state  int
	start  float64 // when the count began
	cues   []cue
	taps   []float64 // when the player struck
	hit    []bool    // which strokes came at their time
	good   bool
	downAt float64 // the pad went down: it stays down a moment
	replay bool    // the answered bar is heard again, without a count
}

// rhythmProgram is the lessons of Rytme.
func rhythmProgram() Program {
	l := func(title string, cells []int, n int) Lesson {
		return Lesson{Title: title, Choices: cells, Questions: n}
	}
	return Program{
		ID:    "rytme",
		Title: "Rytme",
		About: "Høyr ein takt og slå han inn: ta, ta-ka og ta-a.",
		Kind:  kindRhythm,
		Lessons: []Lesson{
			l("Ta og ta-ka", []int{cellTa, cellTaka}, 8),
			l("Ta-a: to slag lang", []int{cellTa, cellTaa}, 8),
			l("Ta, ta-ka og ta-a",
				[]int{cellTa, cellTaka, cellTaa}, 10),
			l("Pausen", []int{cellTa, cellTaka, cellPause}, 10),
			l("Alt saman", all(4), 12),
			l("Alt saman, raskare", all(4), 12),
		},
	}
}

// rhythmFreeAbout is what free practice of rhythm is, on its card.
const rhythmFreeAbout = "Taktar utan ende, med alt i."

// rhythmTempo is the beats a minute of lesson n: the last is faster.
func rhythmTempo(lessons, n int) float64 {
	if n == lessons-1 {
		return 100
	}
	return 80
}

// rhythmAt reports whether program p (p < 0: the open group's free
// practice) is rhythm.
func (g *Game) rhythmAt(p int) bool {
	if p < 0 {
		return g.groups[g.group].Kind == kindRhythm
	}
	return g.programs[p].Kind == kindRhythm
}

// startRhythm begins lesson n of program p (p < 0: free practice).
func (g *Game) startRhythm(p, n int, listen bool) {
	g.hush()
	g.player.Stop()
	g.schedule = g.schedule[:0]
	g.program, g.lessonNo = p, n
	r := rhythm{p: p, n: n, cells: all(4), beat: 60.0 / 80,
		listen: listen}
	if p >= 0 {
		prog := g.programs[p]
		r.cells = prog.Lessons[n].Choices
		r.total = prog.Lessons[n].Questions
		r.beat = 60 / rhythmTempo(len(prog.Lessons), n)
	}
	g.rhythm = r
	g.player.Load(rhythmTone)
	g.screen = screenRhythm
	g.nextRhythm()
}

// nextRhythm makes a new bar and plays it.
func (g *Game) nextRhythm() {
	r := &g.rhythm
	old := r.bar
	for try := 0; try < 20; try++ {
		r.bar = makeBar(r.cells)
		if len(barOnsets(r.bar)) >= 2 && !sameBar(r.bar, old) {
			break
		}
	}
	r.onsets = barOnsets(r.bar)
	g.playRhythm()
}

// makeBar fills four beats with cells picked from cells. A bar never
// begins with silence, and ta-a needs two beats of room.
func makeBar(cells []int) []int {
	var bar []int
	for b := 0; b < rhythmBeats; {
		c := cells[rand.Intn(len(cells))]
		if c == cellPause && b == 0 || c == cellTaa && b == 3 {
			c = cellTa
		}
		bar = append(bar, c)
		b += cellBeats(c)
	}
	return bar
}

// cellBeats is how many beats a cell lasts.
func cellBeats(c int) int {
	if c == cellTaa {
		return 2
	}
	return 1
}

// barOnsets are the strokes of a bar, in beats from its start.
func barOnsets(bar []int) []float64 {
	var out []float64
	b := 0.0
	for _, c := range bar {
		switch c {
		case cellTa, cellTaa:
			out = append(out, b)
		case cellTaka:
			out = append(out, b, b+0.5)
		}
		b += float64(cellBeats(c))
	}
	return out
}

func sameBar(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// playRhythm counts four beats in and plays the bar over four more.
func (g *Game) playRhythm() {
	r := &g.rhythm
	r.state, r.taps, r.hit = rhythmPlays, nil, nil
	r.start = rl.GetTime() + 0.4
	r.cues = r.cues[:0]
	for i := 0; i < 2*rhythmBeats; i++ {
		r.cues = append(r.cues, cue{at: r.start + float64(i)*r.beat})
	}
	for _, o := range r.onsets {
		at := r.barStart() + o*r.beat
		r.cues = append(r.cues, cue{at: at, tone: true})
	}
}

// barStart is when the bar begins: after the four beats counted in.
func (r *rhythm) barStart() float64 {
	return r.start + rhythmBeats*r.beat
}

// rhythmTolerance is how far from its time a stroke may come, as a
// share of a beat: a little under half of a ta-ka's half beat.
const rhythmTolerance = 0.22

// judgeRhythm compares the strokes with the bar, both counted from
// their first.
func (g *Game) judgeRhythm() {
	r := &g.rhythm
	r.state = rhythmDone
	r.good = g.rhythmRight()
	r.asked++
	if r.good {
		r.right++
		g.pop.Play()
	} else {
		g.click.Play()
	}
}

// rhythmRight marks which strokes came at their time (hit) and
// reports whether the whole bar was right: as many strokes as the
// bar has, each in time.
func (g *Game) rhythmRight() bool {
	r := &g.rhythm
	r.hit = make([]bool, len(r.taps))
	good := len(r.taps) == len(r.onsets)
	for i, t := range r.taps {
		if i >= len(r.onsets) {
			break
		}
		got := (t - r.taps[0]) / r.beat
		want := r.onsets[i] - r.onsets[0]
		r.hit[i] = math.Abs(got-want) <= rhythmTolerance
		good = good && r.hit[i]
	}
	return good
}

// rhythmArea is the room under the title: the strip, the pad and the
// two buttons along the foot.
func (g *Game) rhythmArea() rl.Rectangle {
	if touch {
		return menuArea()
	}
	return rl.NewRectangle(margin, macRowTop, ScreenWidth-2*margin,
		ScreenHeight-macRowTop-margin)
}

// rhythmParts lays the screen out: the strip where the bar is shown,
// the pad to strike, and under it listening again and going on.
func (g *Game) rhythmParts() (strip rl.Rectangle, tap, again, next button) {
	a := g.rhythmArea()
	gap, ctrl := float32(buttonGap), float32(buttonH)
	if touch {
		gap, ctrl = pad, 100
	}
	rest := a.Height - ctrl - 2*gap
	stripH := min(rest*0.45, 300)
	strip = rl.NewRectangle(a.X, a.Y, a.Width, stripH)
	tap = button{label: "Slå", key: "mellomrom",
		rect: rl.NewRectangle(a.X, a.Y+stripH+gap, a.Width,
			rest-stripH)}
	y, w := a.Y+a.Height-ctrl, (a.Width-gap)/2
	again = button{label: "Høyr att",
		rect: rl.NewRectangle(a.X, y, w, ctrl)}
	next = button{label: "Neste", key: "return",
		rect: rl.NewRectangle(a.X+w+gap, y, w, ctrl)}
	return
}

// updateRhythm runs the rhythm screen for a frame.
func (g *Game) updateRhythm() {
	r := &g.rhythm
	now := rl.GetTime()
	if g.backPressed() {
		g.leaveRhythm()
		return
	}
	// each sound handed over a little before its moment (sound.Ahead)
	for i := range r.cues {
		c := &r.cues[i]
		if c.sent || now < c.at-sound.Ahead {
			continue
		}
		c.sent = true
		if c.tone {
			g.player.PlayIn(rhythmTone, c.at-now)
		} else if thwockClip != nil {
			thwockClip.PlayIn(c.at - now)
		}
	}
	_, tap, again, next := g.rhythmParts()
	struck := pressedAt(tap) || rl.IsKeyPressed(rl.KeySpace)
	switch r.state {
	case rhythmPlays:
		if now < r.barStart()+rhythmBeats*r.beat {
			break
		}
		r.state = rhythmWaits
		if r.listen || r.replay {
			r.state = rhythmDone // heard: the bar is shown
		}
	case rhythmWaits:
		if struck {
			r.taps = append(r.taps, now)
			r.downAt = now
			g.player.Play(rhythmTone)
		}
		if len(r.taps) == 0 {
			break
		}
		// over when the bar's length has gone since the first stroke,
		// or with a stroke too many
		last := r.onsets[len(r.onsets)-1] - r.onsets[0]
		late := now-r.taps[0] > (last+0.9)*r.beat
		if late || len(r.taps) > len(r.onsets) {
			g.judgeRhythm()
		}
	}
	if pressed(again) && r.state != rhythmPlays {
		if r.state == rhythmDone {
			// heard again with the answer left standing
			taps, hit := r.taps, r.hit
			g.playRhythm()
			r.taps, r.hit, r.replay = taps, hit, true
			r.cues = r.cues[rhythmBeats:] // no count this time
			for i := range r.cues {
				r.cues[i].at -= rhythmBeats * r.beat
			}
			r.start -= rhythmBeats * r.beat
		} else {
			g.playRhythm()
		}
		return
	}
	enter := rl.IsKeyPressed(rl.KeyEnter) ||
		rl.IsKeyPressed(rl.KeyKpEnter)
	if r.state == rhythmDone && (pressed(next) || enter) {
		if r.total > 0 && r.asked >= r.total {
			g.endRhythm()
			return
		}
		r.replay = false
		g.nextRhythm()
	}
}

// endRhythm keeps the lesson's score and goes back to the list.
func (g *Game) endRhythm() {
	r := &g.rhythm
	if r.p >= 0 && !r.listen {
		g.progress.record(g.programs[r.p].ID, r.n,
			100*r.right/r.total)
	}
	g.leaveRhythm()
}

// leaveRhythm goes back where the exercise was started: the lesson
// list, or from free practice the group's home.
func (g *Game) leaveRhythm() {
	g.player.Stop()
	g.rhythm.cues = nil
	g.screen = screenProgram
	if g.rhythm.p < 0 {
		g.screen = screenHome
	}
}

// drawRhythm draws the rhythm screen.
func (g *Game) drawRhythm() {
	r := &g.rhythm
	now := rl.GetTime()
	title := "Fri øving"
	if r.p >= 0 {
		title = g.programs[r.p].Lessons[r.n].Title
	}
	if touch {
		g.drawMenuHeader(title, "", true)
	} else {
		ty := macTitleY(g.titleFont, macMenuTitle)
		g.title(title, margin, ty, macMenuTitle, colInk)
		g.drawEscUnder(margin, macMenuEscY(g.titleFont))
	}
	strip, tap, again, next := g.rhythmParts()
	g.drawRhythmStrip(strip, now)

	// the pad: down a moment with each stroke; off while the bar sounds
	live := r.state == rhythmWaits
	fill, ink := colButton, colInk
	if !live {
		fill, ink = colOff, colFaint
	}
	tap.corners = roundCorners(tap.rect, 0.25)
	if live && now-r.downAt < 0.08 {
		drawPuffy(tap.rect, tap.corners, colHover, true)
		tap.rect.Y += sink
		tap.key = "" // drawn down already: only its label is left
		g.drawRhythmLabel(tap, ink)
	} else {
		g.drawButton(tap, fill, ink, false)
	}
	if r.state == rhythmPlays {
		g.drawButton(again, colOff, colFaint, false)
	} else {
		g.drawButton(again, colButton, colInk, true)
	}
	if r.state == rhythmDone {
		if r.total > 0 && r.asked >= r.total {
			next.label = "Ferdig"
		}
		g.drawButton(next, colInkFill, colOnInk, true)
	} else {
		g.drawButton(next, colOff, colFaint, false)
	}
}

// drawRhythmLabel writes a button's label on its middle.
func (g *Game) drawRhythmLabel(b button, ink rl.Color) {
	const size = 24
	y := b.rect.Y + (b.rect.Height-size*textScale())/2
	g.centredIn(g.buttonFont, tr(b.label), b.rect.X+b.rect.Width/2,
		y, size, ink)
}

// drawRhythmStrip draws the bar's four beats on a panel: a mark for
// each beat, lit as it sounds; once answered, the bar's strokes with
// their names over the player's own, green where they came in time.
func (g *Game) drawRhythmStrip(s rl.Rectangle, now float64) {
	r := &g.rhythm
	c := roundCorners(s, 0.25)
	if touch {
		c = corners{panelRound, panelRound, panelRound, panelRound}
	}
	drawShape(s, c, colButton)
	if r.total > 0 {
		// how far the lesson has come, as the panel's bottom edge
		drawBand(s, c, 10, 1, shade(colButton, 0.9))
		drawBand(s, c, 10, float32(r.asked)/float32(r.total),
			colRight)
	}
	in := float32(pad)
	bw := (s.Width - 2*in) / rhythmBeats
	x := func(beat float64) float32 {
		return s.X + in + (float32(beat)+0.25)*bw
	}
	mid := s.Y + s.Height/2
	dot := min(bw*0.11, s.Height*0.09)

	// the beat sounding now: counted in, then through the bar
	sounding := -1
	if r.state == rhythmPlays && now >= r.start {
		sounding = int((now - r.start) / r.beat)
	}
	counting := sounding >= 0 && sounding < rhythmBeats && !r.replay
	for b := 0; b < rhythmBeats; b++ {
		ink := colFaint
		if sounding == b || sounding == b+rhythmBeats {
			ink = colInk
		}
		h := s.Height * 0.5
		if counting {
			h = s.Height * 0.2 // short marks while it counts in
		}
		line := rl.NewRectangle(x(float64(b))-1.5, mid-h/2, 3, h)
		rl.DrawRectangleRec(line, ink)
	}
	shown := r.state == rhythmDone || r.listen || r.replay
	if !shown {
		g.drawRhythmTaps(x, mid, dot, false)
		return
	}
	// the bar: a ball for each stroke, ta-a drawn out over its two
	// beats, and each cell's name under its first ball
	y := mid - 2*dot
	b := 0.0
	for _, cell := range r.bar {
		switch cell {
		case cellTa:
			g.rhythmBall(x(b), y, dot, colInk)
		case cellTaka:
			g.rhythmBall(x(b), y, dot, colInk)
			g.rhythmBall(x(b+0.5), y, dot, colInk)
		case cellTaa:
			long := rl.NewRectangle(x(b)-dot, y-dot,
				x(b+1)-x(b)+2*dot, 2*dot)
			drawShape(long, roundCorners(long, 1), colInk)
		}
		name := cellNames[cell]
		ty := s.Y + in/2
		g.text(name, x(b)-dot, ty, 20, colMuted)
		b += float64(cellBeats(cell))
	}
	g.drawRhythmTaps(x, mid+2*dot, dot, true)
}

// drawRhythmTaps draws the player's strokes at y, the first under the
// bar's first; judged, green in time and red out of it.
func (g *Game) drawRhythmTaps(x func(float64) float32, y, dot float32,
	judged bool) {
	r := &g.rhythm
	if len(r.taps) == 0 || len(r.onsets) == 0 {
		return
	}
	for i, t := range r.taps {
		beat := r.onsets[0] + (t-r.taps[0])/r.beat
		ink := colInk
		if judged {
			ink = colWrong
			if i < len(r.hit) && r.hit[i] {
				ink = colRight
			}
		}
		if beat < rhythmBeats+0.5 {
			g.rhythmBall(x(beat), y, dot, ink)
		}
	}
}

// rhythmBall is a stroke's mark: a round ball.
func (g *Game) rhythmBall(cx, cy, radius float32, ink rl.Color) {
	ball := rl.NewRectangle(cx-radius, cy-radius, 2*radius, 2*radius)
	drawShape(ball, roundCorners(ball, 1), ink)
}

// PreviewRhythm opens the first rhythm lesson: asked, or answered
// with one stroke out of time.
func (g *Game) PreviewRhythm(answered bool) {
	for p, prog := range g.programs {
		if prog.Kind == kindRhythm {
			g.startRhythm(p, 2, false)
		}
	}
	r := &g.rhythm
	r.bar = []int{cellTa, cellTaka, cellTaa}
	r.onsets = barOnsets(r.bar)
	r.cues = nil
	r.state = rhythmWaits
	if answered {
		t := rl.GetTime()
		r.taps = []float64{t, t + r.beat, t + 1.8*r.beat,
			t + 2*r.beat}
		g.judgeRhythm()
	}
}
