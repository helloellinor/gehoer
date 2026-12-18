package game

import (
	"math"

	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

// How a rhythm question runs and is drawn. What is taught, and what
// it rests on, is in rhythm.go.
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
	stage        drill.Rstage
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
	durs   [2][]float64 // how long each stroke lasts, in beats
	taps   [2][]float64 // when the player struck, each hand
	lifts  [2][]float64 // when each stroke was let go; -1: still down
	via    [2]bool      // the open stroke was struck with a key
	hit    [2][]bool    // which strokes came at their time
	good   bool
	downAt [2]float64 // a pad went down: it stays down a moment
	replay bool       // the answered bar is heard again

	// gjentaking: the card asked, and whether the bar was begun
	// again before it was answered (then right is only Hard)
	cardID  string
	retried bool
	// wantNext: Neste in gjentaking; Game asks the next card
	wantNext bool
}

// hands is how many hands the stage is played with.
func (r *rhythm) hands() int {
	if r.stage.Hands == drill.HandsOne {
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
	free := drill.Rstage{Bpm: 80, Cells: []int{drill.CellTa, drill.CellTaka, drill.CellTiki,
		drill.CellTaa, drill.CellTaaKa, drill.CellPause, drill.CellTieTaka}}
	r := rhythm{p: p, n: n, stage: free, step: drill.StepRead,
		listen: listen}
	if p >= 0 {
		prog := g.programs[p]
		r.stage, r.step = drill.RhythmStages[prog.Stage], n
		r.total = prog.Lessons[n].Questions
	}
	if listen {
		r.step = drill.StepName // heard with its syllables
	}
	r.beat = 60 / r.stage.Bpm
	r.origin = look.Seconds() + 0.4
	g.rhythm = r
	g.screen = screenRhythm
	g.nextRhythm()
}

// nextRhythm makes a new bar and begins it.
func (g *rhythmPage) nextRhythm() {
	r := &g.rhythm
	old := r.bars
	for try := 0; try < 20; try++ {
		r.bars = drill.MakeBars(r.stage)
		r.setLines()
		if r.barsGood(old) {
			break
		}
	}
	g.playRhythm()
}

// setLines works out each hand's strokes and their lengths from bars.
func (r *rhythm) setLines() {
	for h := range r.bars {
		r.onsets[h] = drill.BarOnsets(r.bars[h])
		r.durs[h] = drill.BarDurs(r.bars[h])
	}
}

// barsGood reports whether the new bars are worth asking: more than
// one stroke, not the bar before, and with two hands that go apart,
// two lines that differ.
func (r *rhythm) barsGood(old [2][]int) bool {
	if len(r.onsets[drill.HandR])+len(r.onsets[drill.HandL]) < 2 {
		return false
	}
	if drill.SameBar(r.bars[drill.HandR], old[drill.HandR]) &&
		drill.SameBar(r.bars[drill.HandL], old[drill.HandL]) {
		return false
	}
	apart := r.stage.Hands > drill.HandsSame
	return !apart || !drill.SameBar(r.bars[drill.HandR], r.bars[drill.HandL])
}

// nextBarLine is the first bar line at least lead beats from now.
func (r *rhythm) nextBarLine(lead float64) float64 {
	bar := drill.RhythmBeats * r.beat
	n := math.Ceil((look.Seconds() + lead*r.beat - r.origin) / bar)
	return r.origin + max(n, 0)*bar
}

// nextCleanBeat is the first beat of the running click that is still
// clean to begin on (its sound not yet handed over), made a bar line:
// the beats are counted from it from now on, so no count-in waits for
// the old bar to end (Sak 173).
func (r *rhythm) nextCleanBeat() float64 {
	n := math.Ceil((look.Seconds() + sound.Ahead + 0.05 - r.origin) /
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
	r.lifts = [2][]float64{}
	r.at = r.nextCleanBeat()
	r.cues = r.cues[:0]
	if r.step >= drill.StepReadNamed && !r.listen {
		r.opens = r.at - 0.4*r.beat
		return
	}
	r.cueBar()
	r.opens = r.at + (drill.RhythmBeats-0.4)*r.beat
}

// replayRhythm sounds the answered bar again from the next bar line,
// and leaves the answer standing.
func (g *rhythmPage) replayRhythm() {
	r := &g.rhythm
	r.state, r.replay = rhythmPlays, true
	r.at = r.nextBarLine(1)
	r.cues = r.cues[:0]
	r.cueBar()
	r.opens = r.at + drill.RhythmBeats*r.beat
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
	if h == drill.HandL {
		return sound.Clave()
	}
	return sound.Clap()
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

// downbeat is when the player's bar begins on the click: the bar line
// whose first note lies nearest the first stroke. Strokes are drawn
// and judged from it, as the cursor goes (Sak 231).
func (r *rhythm) downbeat() float64 {
	t0, _ := r.firstTap()
	o0, _ := r.span()
	bar := drill.RhythmBeats * r.beat
	return r.at + math.Round((t0-r.at-o0*r.beat)/bar)*bar
}

// span is where the bar's strokes begin and end, in beats, over both
// hands.
func (r *rhythm) span() (first, last float64) {
	first = drill.RhythmBeats
	for h := 0; h < r.hands(); h++ {
		if on := r.onsets[h]; len(on) > 0 {
			first = min(first, on[0])
			last = max(last, on[len(on)-1])
		}
	}
	return first, last
}

// letGo notes the moment hand h's open stroke is let go: the key
// comes up, or the mouse button or finger does.
func (r *rhythm) letGo(h int, key int32, now float64) {
	n := len(r.lifts[h])
	if n == 0 || r.lifts[h][n-1] >= 0 {
		return
	}
	down := rl.IsMouseButtonDown(rl.MouseButtonLeft)
	if r.via[h] {
		down = rl.IsKeyDown(key)
	}
	if !down {
		r.lifts[h][n-1] = now
	}
}

// held reports whether hand h's last stroke is still down.
func (r *rhythm) held(h int) bool {
	n := len(r.lifts[h])
	return n > 0 && r.lifts[h][n-1] < 0
}

// wait is how many beats after the first stroke the bar is judged:
// 0.9 after the last stroke, and 0.4 after the end of a last note
// that is longer than a beat, or still held: so a last note held too
// long is seen to be, and is wrong (Sak 228).
func (r *rhythm) wait() float64 {
	first, last := r.span()
	w := last - first + 0.9
	for h := 0; h < r.hands(); h++ {
		on, d := r.onsets[h], r.durs[h]
		n := len(on)
		if n == 0 || len(d) != n {
			continue
		}
		down := len(r.taps[h]) == n && r.held(h)
		if d[n-1] > 1 || down {
			w = max(w, on[n-1]+d[n-1]+0.4-first)
		}
	}
	return w
}

// holdTolerance is how far from its end a stroke may be let go, in
// beats.
const holdTolerance = 0.25

// heldRight reports whether stroke i of hand h was held its length:
// not let go after its end, and not before it: every note value has
// its least hold, its length less holdTolerance (an eighth 0.25 of
// a beat, a quarter 0.75). A stroke with no known release is not judged.
func (r *rhythm) heldRight(h, i int) bool {
	if i >= len(r.durs[h]) || i >= len(r.lifts[h]) || r.lifts[h][i] < 0 {
		return true
	}
	held := (r.lifts[h][i] - r.taps[h][i]) / r.beat
	d := r.durs[h][i]
	return held <= d+holdTolerance && held >= d-holdTolerance
}

// rhythmTolerance is how far from its time a stroke may come, in
// beats: 0.12 of a beat (90 ms at 80 a minute), and never more than
// 0.4 of the shortest way between two strokes of the hand: 0.3 left
// sixteenths 68 ms, too strict (Sak 227). A fifth of a beat was too
// forgiving (Sak 173).
func rhythmTolerance(onsets []float64) float64 {
	tol := 0.12
	for i := 1; i < len(onsets); i++ {
		tol = math.Min(tol, 0.4*(onsets[i]-onsets[i-1]))
	}
	return tol
}

// judgeRhythm compares the strokes with the bar, both on the click.
func (g *rhythmPage) judgeRhythm() {
	r := &g.rhythm
	r.state = rhythmDone
	// a stroke still held is let go now
	for h := range r.lifts {
		for i, l := range r.lifts[h] {
			if l < 0 {
				r.lifts[h][i] = look.Seconds()
			}
		}
	}
	r.good = g.rhythmRight()
	g.cardRhythm()
	r.asked++
	if r.good {
		r.right++
		g.pop.Play()
	} else {
		g.click.Play()
	}
}

// cardRhythm keeps the bar as a card: in a lesson it is met, in
// gjentaking it is graded. Free practice and listening keep none.
func (g *rhythmPage) cardRhythm() {
	r := &g.rhythm
	switch {
	case r.cardID != "":
		rating := fsrs.Good
		if !r.good {
			rating = fsrs.Again
		} else if r.retried {
			rating = fsrs.Hard
		}
		g.cards.Review(r.cardID, rating)
	case r.p >= 0 && !r.listen:
		st := g.programs[r.p].Stage
		g.cards.IntroduceID(drill.RhythmCardID(st, r.bars))
	}
}

// rhythmRight marks which strokes came at their time (hit) and
// reports whether the whole bar was right: each hand as many strokes
// as its line has, each in time.
func (g *rhythmPage) rhythmRight() bool {
	r := &g.rhythm
	d := r.downbeat() // on the click: late is late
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
			got := (t - d) / r.beat
			r.hit[h][i] = math.Abs(got-on[i]) <= tol &&
				r.heldRight(h, i)
			good = good && r.hit[h][i]
		}
	}
	return good
}

// rhythmArea is the room under the title: the strip, the pads and
// the two buttons along the foot.
func (g *rhythmPage) rhythmArea() rl.Rectangle {
	if look.Touch {
		return menuArea()
	}
	return rl.NewRectangle(look.Margin, macRowTop, look.ScreenWidth-2*look.Margin,
		look.ScreenHeight-macRowTop-look.Margin)
}

// rhythmParts lays the screen out: the strip where the bar is shown,
// the room to strike in, and under it listening again and going on.
// Two lines of notes need a taller strip than one.
func (g *rhythmPage) rhythmParts() (strip rl.Rectangle,
	tap, again, next control.Button) {
	a := g.rhythmArea()
	gap, ctrl := float32(buttonGap), float32(buttonH)
	if look.Touch {
		gap, ctrl = look.Pad, 100
	}
	rest := a.Height - ctrl - 2*gap
	stripH := min(rest*0.5, 340)
	if g.rhythm.hands() == 2 {
		stripH = min(rest*0.68, 480)
	}
	strip = rl.NewRectangle(a.X, a.Y, a.Width, stripH)
	tap = control.Button{Label: "Slå", Key: "mellomrom",
		Rect: rl.NewRectangle(a.X, a.Y+stripH+gap, a.Width,
			rest-stripH)}
	y, w := a.Y+a.Height-ctrl, (a.Width-gap)/2
	again = control.Button{Label: "Høyr att",
		Rect: rl.NewRectangle(a.X, y, w, ctrl)}
	next = control.Button{Label: "Neste", Key: "return",
		Rect: rl.NewRectangle(a.X+w+gap, y, w, ctrl)}
	if look.Touch {
		// along the foot of the screen: their outer corners run
		// with the screen's, as the exercise's buttons do
		c := look.ScreenCorners(next.Rect)
		next.Corners = c
		// the left one is its mirror, so the two are alike
		again.Corners = look.Corners{c[1], c[0], c[3], c[2]}
	}
	return
}

// rhythmPads are the pads to strike, one a hand, in the room tap:
// the whole of it for one hand; for two, the left hand's half to the
// left and the right hand's to the right.
func (g *rhythmPage) rhythmPads(tap control.Button) (pads [2]control.Button, keys [2]int32) {
	if g.rhythm.hands() == 1 {
		return [2]control.Button{tap}, [2]int32{rl.KeySpace}
	}
	gap := float32(buttonGap)
	if look.Touch {
		gap = look.Pad
	}
	w := (tap.Rect.Width - gap) / 2
	half := tap.Rect
	half.Width = w
	pads[drill.HandL] = control.Button{Label: "Venstre", Key: "F", Rect: half}
	half.X += w + gap
	pads[drill.HandR] = control.Button{Label: "Høgre", Key: "J", Rect: half}
	return pads, [2]int32{drill.HandR: rl.KeyJ, drill.HandL: rl.KeyF}
}

// updateRhythm runs the rhythm screen for a frame.
func (g *rhythmPage) updateRhythm() {
	r := &g.rhythm
	now := look.Seconds()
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
			if control.PressedAt(pads[h]) || keyHit(keys[h]) {
				r.taps[h] = append(r.taps[h], now)
				r.lifts[h] = append(r.lifts[h], -1)
				r.via[h] = keyHit(keys[h])
				r.downAt[h] = now
				handClap(h).Play()
			}
			r.letGo(h, keys[h], now)
			many = many || len(r.taps[h]) > len(r.onsets[h])
		}
		t0, any := r.firstTap()
		if !any {
			break
		}
		// over when the bar's length has gone since the first stroke
		// (a long last note is held to its end), or with a stroke
		// too many; the click goes on
		if many || now-t0 > r.wait()*r.beat {
			g.judgeRhythm()
		}
	}
	if r.state != rhythmPlays && control.Pressed(again) {
		if r.state == rhythmDone {
			g.replayRhythm()
		} else {
			r.retried = true
			g.playRhythm()
		}
		return
	}
	enter := keyHit(rl.KeyEnter) ||
		keyHit(rl.KeyKpEnter)
	if r.state == rhythmDone && (control.Pressed(next) || enter) {
		if r.cardID != "" {
			r.wantNext = true // Game asks the next card
			return
		}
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
		g.progress.Record(g.programs[r.p].ID, r.n,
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
	now := look.Seconds()
	title := "Fri øving"
	if r.cardID != "" {
		title = "Gjentaking"
	} else if r.p >= 0 {
		title = g.programs[r.p].Lessons[r.n].Title
	}
	if look.Touch {
		g.drawMenuHeader(title, "", true)
	} else {
		ty := macTitleY(g.titleFont, macMenuTitle)
		g.title(title, look.Margin, ty, macMenuTitle, look.Ink)
		g.drawEscUnder(look.Margin, macMenuEscY(g.titleFont))
	}
	strip, tap, again, next := g.rhythmParts()
	g.drawRhythmStrip(strip, now)

	// the pads: down a moment with each stroke; off while it sounds
	live := r.state == rhythmWaits
	fill, ink := look.ButtonFill, look.Ink
	if !live {
		fill, ink = look.OffFill, look.Faint
	}
	pads, _ := g.rhythmPads(tap)
	for h := 0; h < r.hands(); h++ {
		p := pads[h]
		p.Corners = material.RoundCorners(p.Rect, 0.25)
		if live && (now-r.downAt[h] < 0.08 || r.held(h)) {
			material.DrawPuffy(p.Rect, p.Corners, look.HoverFill, true)
			p.Rect.Y += material.Sink
			g.drawRhythmLabel(p, ink)
		} else {
			control.Draw(g, p, fill, ink, false)
		}
	}
	if r.state == rhythmPlays {
		control.Draw(g, again, look.OffFill, look.Faint, false)
	} else {
		control.Draw(g, again, look.ButtonFill, look.Ink, true)
	}
	if r.state == rhythmDone {
		if r.total > 0 && r.asked >= r.total {
			next.Label = "Ferdig"
		}
		control.Draw(g, next, look.InkFill, look.OnInk, true)
	} else {
		control.Draw(g, next, look.OffFill, look.Faint, false)
	}
}

// drawRhythmLabel writes a button's label on its middle.
func (g *rhythmPage) drawRhythmLabel(b control.Button, ink rl.Color) {
	const size = 24
	y := b.Rect.Y + (b.Rect.Height-size*look.TextScale())/2
	g.centredIn(g.buttonFont, g.tr(b.Label), b.Rect.X+b.Rect.Width/2,
		y, size, ink)
}

// named reports whether the syllables are shown over the notes now:
// in the two steps with syllables always, in the reading step when
// the bar is answered.
func (r *rhythm) named() bool {
	switch r.step {
	case drill.StepName, drill.StepReadNamed:
		return true
	case drill.StepRead:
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
		line[drill.HandR] = s.Y + s.Height*0.5
		taps[drill.HandR] = s.Y + s.Height*0.8
		return
	}
	// small enough that the lower stems clear the upper strokes
	sp = min(s.Height*0.047, bw*0.14)
	line[drill.HandR] = s.Y + s.Height*0.36
	line[drill.HandL] = s.Y + s.Height*0.72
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
	c := material.RoundCorners(s, 0.25)
	if look.Touch {
		c = look.Corners{control.PanelRound, control.PanelRound, control.PanelRound, control.PanelRound}
	}
	look.DrawShape(s, c, look.ButtonFill)
	if r.total > 0 {
		// how far the lesson has come, as the panel's bottom edge
		look.DrawBand(s, c, 10, 1, look.Shade(look.ButtonFill, 0.9))
		look.DrawBand(s, c, 10, float32(r.asked)/float32(r.total),
			look.Right)
	}
	in := float32(look.Pad)
	bw := (s.Width - 2*in) / (drill.RhythmBeats + 0.5)
	x := func(beat float64) float32 {
		return s.X + in + (float32(beat)+0.75)*bw
	}
	line, taps, sp := r.rhythmRows(s, bw)
	dot := 0.8 * sp
	hands := r.hands()

	// the beat sounding now, and the cursor over the bar's notes
	sounding := -1
	if now >= r.origin {
		sounding = int((now-r.origin)/r.beat) % drill.RhythmBeats
	}
	if r.state != rhythmDone && now >= r.at {
		at := math.Mod((now-r.at)/r.beat, drill.RhythmBeats)
		top := line[drill.HandR] - 4*sp
		cursor := rl.NewRectangle(x(at)-sp, top, 2*sp,
			taps[hands-1]+1.6*dot-top)
		look.DrawShape(cursor, material.RoundCorners(cursor, 1),
			look.Shade(look.ButtonFill, 0.9))
	}
	// tall marks before the bar begins
	markH := 1.2 * sp
	if r.state == rhythmPlays && !r.replay && now < r.at {
		markH = 2.4 * sp
	}
	for h := 0; h < hands; h++ {
		for b := 0; b < drill.RhythmBeats; b++ {
			ink := look.Faint
			if sounding == b {
				ink = look.Ink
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
		g.drawRhythmTaps(h, x, taps[h], dot, s.X+s.Width, done)
	}
}

// drawRhythmNames writes what is said at height y, each piece over
// the middle of its own note: one hand's syllables, or for two hands
// who strikes (weave).
func (g *rhythmPage) drawRhythmNames(x func(float64) float32, y float32) {
	r := &g.rhythm
	if r.hands() == 2 {
		for _, st := range drill.Weave(r.onsets) {
			g.textCentered(st.Who, x(st.At), y, 20, look.Muted)
		}
		return
	}
	b := 0.0
	for _, c := range r.bars[drill.HandR] {
		for i, say := range drill.Cells[c].Syllables() {
			at := x(b + drill.Cells[c].Notes[i].At)
			g.textCentered(say, at, y, 20, look.Muted)
		}
		b += float64(drill.Cells[c].Beats)
	}
}

// drawRhythmTaps draws hand h's strokes at y, where they fell on the
// click; judged, green in time and red out.
// A held stroke's bar is cut off at edge, the panel's right side
// (Sak 229).
func (g *rhythmPage) drawRhythmTaps(h int, x func(float64) float32,
	y, dot, edge float32, judged bool) {
	r := &g.rhythm
	if _, any := r.firstTap(); !any {
		return
	}
	d := r.downbeat() // the cursor's clock
	for i, t := range r.taps[h] {
		beat := (t - d) / r.beat
		ink := look.Star // yellow while you strike (Sak 174)
		if judged {
			ink = look.Wrong
			if i < len(r.hit[h]) && r.hit[h][i] {
				ink = look.Right
			}
		}
		if beat < drill.RhythmBeats+0.25 {
			// the time it was held: a bar that grows while down
			end := look.Seconds()
			if i < len(r.lifts[h]) && r.lifts[h][i] >= 0 {
				end = r.lifts[h][i]
			}
			if w := x((end-d)/r.beat) - x(beat); w > dot {
				bar := rl.NewRectangle(x(beat), y-dot*0.6, w,
					dot*1.2)
				faint := rl.Fade(ink, 0.55)
				if cut := edge - bar.X; w > cut {
					// past the panel: cut straight there
					bar.Width = cut
					rl.DrawRectangleRec(bar, faint)
				} else {
					rl.DrawRectangleRounded(bar, 1, 8,
						faint)
				}
			}
			g.rhythmBall(x(beat), y, dot, ink)
		}
	}
}

// rhythmBall is a stroke's mark: a sugar ball in its colour (Sak 170).
func (g *rhythmPage) rhythmBall(cx, cy, radius float32, ink rl.Color) {
	material.DrawSugarBall(cx, cy, radius, ink, true)
}

// askRhythmCard asks a rhythm card in gjentaking: its bar, read and
// struck (Les og slå). The click goes on from the card before when
// that was a rhythm card at the same tempo.
func (g *Game) askRhythmCard(id string, st int, bars [2][]int) {
	old := g.rhythm
	r := rhythm{p: -1, stage: drill.RhythmStages[st], step: drill.StepRead,
		cardID: id}
	r.beat = 60 / r.stage.Bpm
	r.origin, r.clicks = look.Seconds()+0.4, 0
	if g.screen == screenRhythm && old.beat == r.beat {
		r.origin, r.clicks = old.origin, old.clicks
	} else {
		g.hush()
		g.player.Stop()
		g.schedule = g.schedule[:0]
	}
	r.bars = bars
	r.setLines()
	g.rhythm = r
	g.screen = screenRhythm
	g.playRhythm()
}

// updateRhythm runs the rhythm screen, and in gjentaking goes on to
// the next card when Neste is pressed.
func (g *Game) updateRhythm() {
	g.rhythmPage.updateRhythm()
	if r := &g.rhythm; r.wantNext {
		r.wantNext = false
		g.results = append(g.results, r.good)
		g.asked++
		if r.good {
			g.right++
		}
		g.nextReview()
	}
}

// previewBars is a bar of each stage for PreviewRhythm.
var previewBars = [][2][]int{
	{{drill.CellTa, drill.CellTaka, drill.CellTaka, drill.CellTa}},
	{{drill.CellTri, drill.CellTakada, drill.CellTaDa, drill.CellTri}},
	{{drill.CellTiki, drill.CellTaTiki, drill.CellTikiTa, drill.CellTa}},
	{{drill.CellTaaKa, drill.CellTaa}},
	{{drill.CellTa, drill.CellPause, drill.CellTaka, drill.CellPause}},
	{{drill.CellTieTaka, drill.CellTieTaa}},
	{{drill.CellTa, drill.CellTaka, drill.CellTaka, drill.CellTa},
		{drill.CellTa, drill.CellTaka, drill.CellTaka, drill.CellTa}},
	{{drill.CellTa, drill.CellKa, drill.CellTa, drill.CellTa},
		{drill.CellKa, drill.CellTa, drill.CellTa, drill.CellKa}},
	{{drill.CellTaka, drill.CellTa, drill.CellTaka, drill.CellTaka},
		{drill.CellTa, drill.CellTa, drill.CellTa, drill.CellTa}},
	{{drill.CellTaka, drill.CellTa, drill.CellTaa},
		{drill.CellTa, drill.CellTaka, drill.CellTa, drill.CellTaka}},
	{{drill.CellHemi, drill.CellTri, drill.CellTri}, {drill.CellTri, drill.CellTri, drill.CellHemi}},
}

// PreviewRhythm opens a rhythm lesson of stage st at its step: asked,
// or answered with one stroke out of time. The click stands still.
func (g *Game) PreviewRhythm(st, step int, answered bool) {
	for p, prog := range g.programs {
		if prog.Kind == drill.KindRhythm && prog.Stage == st {
			g.startRhythm(p, step, false)
		}
	}
	r := &g.rhythm
	r.bars = previewBars[st]
	r.setLines()
	r.cues = nil
	r.origin = look.Seconds() + 1e6
	r.at = r.origin
	r.state = rhythmWaits
	if answered {
		t := look.Seconds()
		for h := 0; h < r.hands(); h++ {
			for i, o := range r.onsets[h] {
				if h == drill.HandR && i == 2 {
					o += 0.3 // one stroke late
				}
				r.taps[h] = append(r.taps[h], t+o*r.beat)
				// each held its length, the late one too short
				d := r.durs[h][i]
				if h == drill.HandR && i == 2 {
					d = 0.2
				}
				r.lifts[h] = append(r.lifts[h],
					t+(o+d)*r.beat)
			}
		}
		g.judgeRhythm()
	}
}
