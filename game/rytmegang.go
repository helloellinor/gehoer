package game

import (
	"math"

	"gehoer/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// How a rhythm question runs and is drawn. What is taught, and what
// it rests on, is in rytme.go.
//
// The click goes from the screen is opened till it is left (Sak 142).
// Everything else falls on its bar lines: the bar is heard from a bar
// line, played in from one, and the next begins on one.

// The states of a rhythm question.
const (
	rhythmPlays = iota // the bar is coming, or sounding
	rhythmWaits        // the player strikes it in
	rhythmDone         // judged: the bar and the strokes are shown
)

// cue is a stroke of the bar to sound, in one hand's sound.
type cue struct {
	at   float64
	hand int
	sent bool
}

// rhythm is the rhythm exercise as it runs.
type rhythm struct {
	p, n         int // program and lesson; p < 0: free practice
	stage        rstage
	step         int
	beat         float64 // seconds a beat lasts
	total        int     // questions; 0: endless
	asked, right int
	listen       bool // only heard and shown, nothing asked

	origin float64 // the first click: the beats are counted from it
	clicks int     // clicks handed to the sound so far

	bars   [2][]int     // each hand's cells of the bar asked
	onsets [2][]float64 // its strokes, in beats from the bar's start
	state  int
	at     float64 // the bar line the bar sounds, or is read, from
	opens  float64 // when the player's strokes begin to count
	cues   []cue
	taps   [2][]float64 // when the player struck, each hand
	hit    [2][]bool    // which strokes came at their time
	good   bool
	downAt [2]float64 // a pad went down: it stays down a moment
	replay bool       // the answered bar is heard again
}

// hands is how many hands the stage is played with.
func (r *rhythm) hands() int {
	if r.stage.hands == handsOne {
		return 1
	}
	return 2
}

// startRhythm begins lesson n of program p (p < 0: free practice).
func (g *Game) startRhythm(p, n int, listen bool) {
	g.hush()
	g.player.Stop()
	g.schedule = g.schedule[:0]
	g.program, g.lessonNo = p, n
	// free practice: every duple cell, read
	free := rstage{bpm: 80, cells: []int{cellTa, cellTaka, cellTiki,
		cellTaa, cellTaaKa, cellPause, cellTieTaka}}
	r := rhythm{p: p, n: n, stage: free, step: stepRead,
		listen: listen}
	if p >= 0 {
		prog := g.programs[p]
		r.stage, r.step = rhythmStages[prog.Stage], n
		r.total = prog.Lessons[n].Questions
	}
	if listen {
		r.step = stepName // heard with its syllables
	}
	r.beat = 60 / r.stage.bpm
	r.origin = rl.GetTime() + 0.4
	g.rhythm = r
	g.screen = screenRhythm
	g.nextRhythm()
}

// nextRhythm makes a new bar and begins it.
func (g *rhythmPage) nextRhythm() {
	r := &g.rhythm
	old := r.bars
	for try := 0; try < 20; try++ {
		r.bars = makeBars(r.stage)
		r.onsets = [2][]float64{barOnsets(r.bars[handR]),
			barOnsets(r.bars[handL])}
		if r.barsGood(old) {
			break
		}
	}
	g.playRhythm()
}

// barsGood reports whether the new bars are worth asking: more than
// one stroke, not the bar before, and with two hands that go apart,
// two lines that differ.
func (r *rhythm) barsGood(old [2][]int) bool {
	if len(r.onsets[handR])+len(r.onsets[handL]) < 2 {
		return false
	}
	if sameBar(r.bars[handR], old[handR]) &&
		sameBar(r.bars[handL], old[handL]) {
		return false
	}
	apart := r.stage.hands > handsSame
	return !apart || !sameBar(r.bars[handR], r.bars[handL])
}

// nextBarLine is the first bar line at least lead beats from now.
func (r *rhythm) nextBarLine(lead float64) float64 {
	bar := rhythmBeats * r.beat
	n := math.Ceil((rl.GetTime() + lead*r.beat - r.origin) / bar)
	return r.origin + max(n, 0)*bar
}

// nextCleanBeat is the first beat of the running click that is still
// clean to begin on (its sound not yet handed over), made a bar line:
// the beats are counted from it from now on, so no count-in waits for
// the old bar to end (Sak 173).
func (r *rhythm) nextCleanBeat() float64 {
	n := math.Ceil((rl.GetTime() + sound.Ahead + 0.05 - r.origin) /
		r.beat)
	n = max(n, 0)
	r.origin += n * r.beat
	r.clicks -= int(n) // the same clicks, counted from the new origin
	return r.origin
}

// playRhythm begins the question on the next clean beat: the bar is
// heard over four beats and played in over the four after, as an
// echo in tempo. The reading steps have no bar to hear: the player
// begins at the bar line.
func (g *rhythmPage) playRhythm() {
	r := &g.rhythm
	r.state, r.replay = rhythmPlays, false
	r.taps, r.hit = [2][]float64{}, [2][]bool{}
	r.at = r.nextCleanBeat()
	r.cues = r.cues[:0]
	if r.step >= stepReadNamed && !r.listen {
		r.opens = r.at - 0.4*r.beat
		return
	}
	r.cueBar()
	r.opens = r.at + (rhythmBeats-0.4)*r.beat
}

// replayRhythm sounds the answered bar again from the next bar line,
// and leaves the answer standing.
func (g *rhythmPage) replayRhythm() {
	r := &g.rhythm
	r.state, r.replay = rhythmPlays, true
	r.at = r.nextBarLine(1)
	r.cues = r.cues[:0]
	r.cueBar()
	r.opens = r.at + rhythmBeats*r.beat
}

// cueBar sets the bar's strokes to sound from r.at, each hand's in
// its own sound.
func (r *rhythm) cueBar() {
	for h := 0; h < r.hands(); h++ {
		for _, o := range r.onsets[h] {
			at := r.at + o*r.beat
			r.cues = append(r.cues, cue{at: at, hand: h})
		}
	}
}

// handClap is a hand's sound: the clap for the right, the claves for
// the left.
func handClap(h int) *sound.Clip {
	if h == handL {
		return clave()
	}
	return clap()
}

// firstTap is when the player first struck, with either hand.
func (r *rhythm) firstTap() (at float64, any bool) {
	for h := 0; h < r.hands(); h++ {
		if len(r.taps[h]) > 0 && (!any || r.taps[h][0] < at) {
			at, any = r.taps[h][0], true
		}
	}
	return at, any
}

// span is where the bar's strokes begin and end, in beats, over both
// hands.
func (r *rhythm) span() (first, last float64) {
	first = rhythmBeats
	for h := 0; h < r.hands(); h++ {
		if on := r.onsets[h]; len(on) > 0 {
			first = min(first, on[0])
			last = max(last, on[len(on)-1])
		}
	}
	return first, last
}

// rhythmTolerance is how far from its time a stroke may come, in
// beats: 0.12 of a beat (90 ms at 80 a minute), and never more than
// 0.3 of the shortest way between two strokes of the hand. A fifth
// of a beat was too forgiving (Sak 173).
func rhythmTolerance(onsets []float64) float64 {
	tol := 0.12
	for i := 1; i < len(onsets); i++ {
		tol = math.Min(tol, 0.3*(onsets[i]-onsets[i-1]))
	}
	return tol
}

// judgeRhythm compares the strokes with the bar, both counted from
// their first.
func (g *rhythmPage) judgeRhythm() {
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
// reports whether the whole bar was right: each hand as many strokes
// as its line has, each in time.
func (g *rhythmPage) rhythmRight() bool {
	r := &g.rhythm
	t0, _ := r.firstTap()
	o0, _ := r.span()
	good := true
	for h := 0; h < r.hands(); h++ {
		on, taps := r.onsets[h], r.taps[h]
		r.hit[h] = make([]bool, len(taps))
		good = good && len(taps) == len(on)
		tol := rhythmTolerance(on)
		for i, t := range taps {
			if i >= len(on) {
				break
			}
			got := (t - t0) / r.beat
			r.hit[h][i] = math.Abs(got-(on[i]-o0)) <= tol
			good = good && r.hit[h][i]
		}
	}
	return good
}

// rhythmArea is the room under the title: the strip, the pads and
// the two buttons along the foot.
func (g *rhythmPage) rhythmArea() rl.Rectangle {
	if touch {
		return menuArea()
	}
	return rl.NewRectangle(margin, macRowTop, ScreenWidth-2*margin,
		ScreenHeight-macRowTop-margin)
}

// rhythmParts lays the screen out: the strip where the bar is shown,
// the room to strike in, and under it listening again and going on.
// Two lines of notes need a taller strip than one.
func (g *rhythmPage) rhythmParts() (strip rl.Rectangle,
	tap, again, next button) {
	a := g.rhythmArea()
	gap, ctrl := float32(buttonGap), float32(buttonH)
	if touch {
		gap, ctrl = pad, 100
	}
	rest := a.Height - ctrl - 2*gap
	stripH := min(rest*0.5, 340)
	if g.rhythm.hands() == 2 {
		stripH = min(rest*0.68, 480)
	}
	strip = rl.NewRectangle(a.X, a.Y, a.Width, stripH)
	tap = button{label: "Slå", key: "mellomrom",
		rect: rl.NewRectangle(a.X, a.Y+stripH+gap, a.Width,
			rest-stripH)}
	y, w := a.Y+a.Height-ctrl, (a.Width-gap)/2
	again = button{label: "Høyr att",
		rect: rl.NewRectangle(a.X, y, w, ctrl)}
	next = button{label: "Neste", key: "return",
		rect: rl.NewRectangle(a.X+w+gap, y, w, ctrl)}
	if touch {
		// along the foot of the screen: their outer corners run
		// with the screen's, as the exercise's buttons do
		c := screenCorners(next.rect)
		next.corners = c
		// the left one is its mirror, so the two are alike
		again.corners = corners{c[1], c[0], c[3], c[2]}
	}
	return
}

// rhythmPads are the pads to strike, one a hand, in the room tap:
// the whole of it for one hand; for two, the left hand's half to the
// left and the right hand's to the right.
func (g *rhythmPage) rhythmPads(tap button) (pads [2]button, keys [2]int32) {
	if g.rhythm.hands() == 1 {
		return [2]button{tap}, [2]int32{rl.KeySpace}
	}
	gap := float32(buttonGap)
	if touch {
		gap = pad
	}
	w := (tap.rect.Width - gap) / 2
	half := tap.rect
	half.Width = w
	pads[handL] = button{label: "Venstre", key: "F", rect: half}
	half.X += w + gap
	pads[handR] = button{label: "Høgre", key: "J", rect: half}
	return pads, [2]int32{handR: rl.KeyJ, handL: rl.KeyF}
}

// updateRhythm runs the rhythm screen for a frame.
func (g *rhythmPage) updateRhythm() {
	r := &g.rhythm
	now := rl.GetTime()
	if g.backPressed() {
		g.leaveRhythm()
		return
	}
	g.clickRhythm(now)
	// each stroke handed over a little before its moment (sound.Ahead)
	for i := range r.cues {
		c := &r.cues[i]
		if c.sent || now < c.at-sound.Ahead {
			continue
		}
		c.sent = true
		handClap(c.hand).PlayIn(max(c.at-now, 0))
	}
	_, tap, again, next := g.rhythmParts()
	pads, keys := g.rhythmPads(tap)
	switch r.state {
	case rhythmPlays:
		if now < r.opens {
			break
		}
		r.state = rhythmWaits
		if r.listen || r.replay {
			r.state = rhythmDone // heard: nothing is asked
		}
	case rhythmWaits:
		many := false
		for h := 0; h < r.hands(); h++ {
			if pressedAt(pads[h]) || rl.IsKeyPressed(keys[h]) {
				r.taps[h] = append(r.taps[h], now)
				r.downAt[h] = now
				handClap(h).Play()
			}
			many = many || len(r.taps[h]) > len(r.onsets[h])
		}
		t0, any := r.firstTap()
		if !any {
			break
		}
		// over when the bar's length has gone since the first stroke,
		// or with a stroke too many; the click goes on
		first, last := r.span()
		if many || now-t0 > (last-first+0.9)*r.beat {
			g.judgeRhythm()
		}
	}
	if r.state != rhythmPlays && pressed(again) {
		if r.state == rhythmDone {
			g.replayRhythm()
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
		g.nextRhythm()
	}
}

// clickRhythm hands the beat's clicks to the sound, each a little
// before its moment: one every beat, as long as the screen is open.
func (g *rhythmPage) clickRhythm(now float64) {
	r := &g.rhythm
	for {
		at := r.origin + float64(r.clicks)*r.beat
		if now < at-sound.Ahead {
			return
		}
		// a click whose moment is long gone (the app slept): left out
		if thwockClip != nil && at > now-0.05 {
			thwockClip.PlayIn(max(at-now, 0))
		}
		r.clicks++
	}
}

// endRhythm keeps the lesson's score and goes back to the list.
func (g *rhythmPage) endRhythm() {
	r := &g.rhythm
	if r.p >= 0 && !r.listen {
		g.progress.record(g.programs[r.p].ID, r.n,
			100*r.right/r.total)
	}
	g.leaveRhythm()
}

// leaveRhythm goes back where the exercise was started: the lesson
// list, or from free practice the group's home.
func (g *rhythmPage) leaveRhythm() {
	g.player.Stop()
	g.rhythm.cues = nil
	g.screen = screenProgram
	if g.rhythm.p < 0 {
		g.screen = screenHome
	}
}

// drawRhythm draws the rhythm screen.
func (g *rhythmPage) drawRhythm() {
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

	// the pads: down a moment with each stroke; off while it sounds
	live := r.state == rhythmWaits
	fill, ink := colButton, colInk
	if !live {
		fill, ink = colOff, colFaint
	}
	pads, _ := g.rhythmPads(tap)
	for h := 0; h < r.hands(); h++ {
		p := pads[h]
		p.corners = roundCorners(p.rect, 0.25)
		if live && now-r.downAt[h] < 0.08 {
			drawPuffy(p.rect, p.corners, colHover, true)
			p.rect.Y += sink
			g.drawRhythmLabel(p, ink)
		} else {
			g.drawButton(p, fill, ink, false)
		}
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
func (g *rhythmPage) drawRhythmLabel(b button, ink rl.Color) {
	const size = 24
	y := b.rect.Y + (b.rect.Height-size*textScale())/2
	g.centredIn(g.buttonFont, tr(b.label), b.rect.X+b.rect.Width/2,
		y, size, ink)
}

// named reports whether the syllables are shown over the notes now:
// in the two steps with syllables always, in the reading step when
// the bar is answered.
func (r *rhythm) named() bool {
	switch r.step {
	case stepName, stepReadNamed:
		return true
	case stepRead:
		return r.state == rhythmDone || r.replay
	}
	return false
}

// rhythmRows is where the strip's rows lie: each hand's line of notes
// and, under it, the row of the player's strokes; and a staff space.
func (r *rhythm) rhythmRows(s rl.Rectangle, bw float32) (line,
	taps [2]float32, sp float32) {
	if r.hands() == 1 {
		sp = min(s.Height*0.075, bw*0.14)
		line[handR] = s.Y + s.Height*0.5
		taps[handR] = s.Y + s.Height*0.8
		return
	}
	// small enough that the lower stems clear the upper strokes
	sp = min(s.Height*0.047, bw*0.14)
	line[handR] = s.Y + s.Height*0.36
	line[handL] = s.Y + s.Height*0.72
	for h := range line {
		taps[h] = line[h] + 2.6*sp
	}
	return
}

// drawRhythmStrip draws the bar on a panel: each hand's notes on its
// line; the cursor, where in the bar the click is; a mark for each
// beat, lit as it sounds; the syllables when they are shown (named);
// and under each line the player's strokes, green where in time.
func (g *rhythmPage) drawRhythmStrip(s rl.Rectangle, now float64) {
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
	bw := (s.Width - 2*in) / (rhythmBeats + 0.5)
	x := func(beat float64) float32 {
		return s.X + in + (float32(beat)+0.75)*bw
	}
	line, taps, sp := r.rhythmRows(s, bw)
	dot := 0.8 * sp
	hands := r.hands()

	// the beat sounding now, and the cursor over the bar's notes
	sounding := -1
	if now >= r.origin {
		sounding = int((now-r.origin)/r.beat) % rhythmBeats
	}
	if r.state != rhythmDone && now >= r.at {
		at := math.Mod((now-r.at)/r.beat, rhythmBeats)
		top := line[handR] - 4*sp
		cursor := rl.NewRectangle(x(at)-sp, top, 2*sp,
			taps[hands-1]+1.6*dot-top)
		drawShape(cursor, roundCorners(cursor, 1),
			shade(colButton, 0.9))
	}
	// tall marks before the bar begins
	markH := 1.2 * sp
	if r.state == rhythmPlays && !r.replay && now < r.at {
		markH = 2.4 * sp
	}
	for h := 0; h < hands; h++ {
		for b := 0; b < rhythmBeats; b++ {
			ink := colFaint
			if sounding == b {
				ink = colInk
			}
			mark := rl.NewRectangle(x(float64(b))-1.5,
				taps[h]-markH/2, 3, markH)
			rl.DrawRectangleRec(mark, ink)
		}
		g.drawRhythmNotes(s, r.bars[h], x, line[h], sp)
	}
	if r.named() {
		g.drawRhythmNames(x, s.Y+in/2)
	}
	done := r.state == rhythmDone || r.replay
	for h := 0; h < hands; h++ {
		g.drawRhythmTaps(h, x, taps[h], dot, done)
	}
}

// drawRhythmNames writes what is said at height y, each piece over
// the middle of its own note: one hand's syllables, or for two hands
// who strikes (weave).
func (g *rhythmPage) drawRhythmNames(x func(float64) float32, y float32) {
	r := &g.rhythm
	if r.hands() == 2 {
		for _, st := range weave(r.onsets) {
			g.textCentered(st.who, x(st.at), y, 20, colMuted)
		}
		return
	}
	b := 0.0
	for _, c := range r.bars[handR] {
		for i, say := range cells[c].syllables() {
			at := x(b + cells[c].notes[i].at)
			g.textCentered(say, at, y, 20, colMuted)
		}
		b += float64(cells[c].beats)
	}
}

// drawRhythmTaps draws hand h's strokes at y, the player's first
// stroke under the bar's first; judged, green in time and red out.
func (g *rhythmPage) drawRhythmTaps(h int, x func(float64) float32,
	y, dot float32, judged bool) {
	r := &g.rhythm
	t0, any := r.firstTap()
	if !any {
		return
	}
	o0, _ := r.span()
	for i, t := range r.taps[h] {
		beat := o0 + (t-t0)/r.beat
		ink := colStar // yellow while you strike (Sak 174)
		if judged {
			ink = colWrong
			if i < len(r.hit[h]) && r.hit[h][i] {
				ink = colRight
			}
		}
		if beat < rhythmBeats+0.25 {
			g.rhythmBall(x(beat), y, dot, ink)
		}
	}
}

// rhythmBall is a stroke's mark: a sugar ball in its colour (Sak 170).
func (g *rhythmPage) rhythmBall(cx, cy, radius float32, ink rl.Color) {
	drawSugarBall(cx, cy, radius, ink, true)
}

// previewBars is a bar of each stage for PreviewRhythm.
var previewBars = [][2][]int{
	{{cellTa, cellTaka, cellTaka, cellTa}},
	{{cellTri, cellTakada, cellTaDa, cellTri}},
	{{cellTiki, cellTaTiki, cellTikiTa, cellTa}},
	{{cellTaaKa, cellTaa}},
	{{cellTa, cellPause, cellTaka, cellPause}},
	{{cellTieTaka, cellTieTaa}},
	{{cellTa, cellTaka, cellTaka, cellTa},
		{cellTa, cellTaka, cellTaka, cellTa}},
	{{cellTa, cellKa, cellTa, cellTa},
		{cellKa, cellTa, cellTa, cellKa}},
	{{cellTaka, cellTa, cellTaka, cellTaka},
		{cellTa, cellTa, cellTa, cellTa}},
	{{cellTaka, cellTa, cellTaa},
		{cellTa, cellTaka, cellTa, cellTaka}},
	{{cellHemi, cellTri, cellTri}, {cellTri, cellTri, cellHemi}},
}

// PreviewRhythm opens a rhythm lesson of stage st at its step: asked,
// or answered with one stroke out of time. The click stands still.
func (g *Game) PreviewRhythm(st, step int, answered bool) {
	for p, prog := range g.programs {
		if prog.Kind == kindRhythm && prog.Stage == st {
			g.startRhythm(p, step, false)
		}
	}
	r := &g.rhythm
	r.bars = previewBars[st]
	r.onsets = [2][]float64{barOnsets(r.bars[handR]),
		barOnsets(r.bars[handL])}
	r.cues = nil
	r.origin = rl.GetTime() + 1e6
	r.at = r.origin
	r.state = rhythmWaits
	if answered {
		t := rl.GetTime()
		for h := 0; h < r.hands(); h++ {
			for i, o := range r.onsets[h] {
				if h == handR && i == 2 {
					o += 0.3 // one stroke late
				}
				r.taps[h] = append(r.taps[h], t+o*r.beat)
			}
		}
		g.judgeRhythm()
	}
}
