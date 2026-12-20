package game

import (
	"fmt"
	"math"

	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/settings"
	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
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

	// Finn feilen (StepCorrect): the bar heard, one cell of the right
	// hand's swapped (AlterBar); that cell's index, -1 for none; and
	// the cell the player tapped
	played  [2][]int
	changed int
	chosen  int

	// gjentaking: the card asked, and whether the bar was begun
	// again before it was answered (then right is only Hard)
	cardID  string
	retried bool
	// wantNext: Neste in gjentaking; Game asks the next card
	wantNext bool
	// where the tempo the player chose is kept (Progress.RhythmBpm):
	// the stage's title, or "fri"
	tempoKey string
}

// hands is how many hands the stage is played with.
func (r *rhythm) hands() int {
	if r.stage.Hands == drill.HandsOne {
		return 1
	}
	return 2
}

// rhythmBpm is the tempo r goes at, beats a minute: the one the player
// chose for its stage, or the stage's own.
func (g *core) rhythmBpm(r rhythm) float64 {
	if bpm, ok := g.Progress.RhythmBpm[r.tempoKey]; ok {
		return bpm
	}
	return r.stage.Bpm
}

// tempoScale is how many times faster than its stage's own tempo the
// bar goes: under 1 when the player has slowed it down.
func (r *rhythm) tempoScale() float64 { return 60 / r.beat / r.stage.Bpm }

// setTempo sets the tempo to bpm, within what may be chosen, and keeps
// it for the stage; the stage's own tempo is kept as no choice. A bar
// not yet answered is begun again in it at once; an answered one
// stands as it was struck, and the next bar comes in the new tempo.
func (g *rhythmPage) setTempo(bpm float64) {
	r := &g.rhythm
	bpm = min(max(bpm, settings.RhythmBpmMin), settings.RhythmBpmMax)
	if g.Progress.RhythmBpm == nil {
		g.Progress.RhythmBpm = map[string]float64{}
	}
	g.Progress.RhythmBpm[r.tempoKey] = bpm
	if bpm == r.stage.Bpm {
		delete(g.Progress.RhythmBpm, r.tempoKey)
	}
	g.Progress.Save()
	if r.state != rhythmDone && !r.replay {
		g.playRhythm()
	}
}

// takeTempo puts the click in the tempo chosen, when it has changed:
// it goes on from its next beat in it.
func (g *rhythmPage) takeTempo() {
	r := &g.rhythm
	beat := 60 / g.rhythmBpm(*r)
	if beat == r.beat {
		return
	}
	r.origin += float64(r.clicks) * r.beat
	r.clicks = 0
	r.beat = beat
}

// startRhythm begins lesson n of program p (p < 0: free practice).
func (g *Game) startRhythm(p, n int, listen bool) {
	g.Voice.Hush()
	g.Player.Stop()
	g.schedule = g.schedule[:0]
	g.program, g.lessonNo = p, n
	// free practice: every duple cell, read
	free := drill.Rstage{Bpm: 80, Cells: []int{drill.CellTa, drill.CellTaka, drill.CellTiki,
		drill.CellTaa, drill.CellTaaKa, drill.CellPause, drill.CellTieTaka}}
	r := rhythm{p: p, n: n, stage: free, step: drill.StepRead,
		listen: listen, tempoKey: "fri"}
	if p >= 0 {
		prog := g.Programs[p]
		r.stage, r.step = drill.RhythmStages[prog.Stage], n
		r.total = prog.Lessons[n].Questions
		r.tempoKey = r.stage.Title
	}
	if listen {
		r.step = drill.StepName // heard with its syllables
	}
	r.beat = 60 / g.rhythmBpm(r)
	r.origin = look.Seconds() + 0.4
	g.rhythm = r
	g.Screen = commons.ScreenRhythm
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

// setLines works out each hand's strokes and their lengths from bars,
// and in Finn feilen the bar played: the right hand's with one cell
// swapped, and the left's the same when the hands strike together.
func (r *rhythm) setLines() {
	for h := range r.bars {
		r.onsets[h] = drill.BarOnsets(r.bars[h])
		r.durs[h] = drill.BarDurs(r.bars[h])
	}
	r.played, r.changed = r.bars, -1
	if r.step != drill.StepCorrect {
		return
	}
	right, changed := drill.AlterBar(r.bars[drill.HandR], r.stage.Cells)
	r.played[drill.HandR], r.changed = right, changed
	if r.stage.Hands == drill.HandsSame {
		r.played[drill.HandL] = right
	}
}

// barsGood reports whether the new bars are worth asking: more than
// one stroke, not the bar before, with two hands that go apart two
// lines that differ, and in Finn feilen a cell that could be swapped.
func (r *rhythm) barsGood(old [2][]int) bool {
	if len(r.onsets[drill.HandR])+len(r.onsets[drill.HandL]) < 2 {
		return false
	}
	if r.step == drill.StepCorrect && r.changed < 0 {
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
// begins at the bar line. In Finn feilen the bar is heard whole, and
// then a cell may be tapped.
func (g *rhythmPage) playRhythm() {
	r := &g.rhythm
	g.takeTempo() // one chosen since the bar before
	r.state, r.replay = rhythmPlays, false
	r.taps, r.hit = [2][]float64{}, [2][]bool{}
	r.lifts = [2][]float64{}
	r.at = r.nextCleanBeat()
	r.cues = r.cues[:0]
	read := r.step == drill.StepReadNamed || r.step == drill.StepRead
	if read && !r.listen {
		r.opens = r.at - 0.4*r.beat
		return
	}
	r.cueBar()
	r.opens = r.at + (drill.RhythmBeats-0.4)*r.beat
	if r.step == drill.StepCorrect {
		r.opens = r.at + drill.RhythmBeats*r.beat
	}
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
// its own sound: in Finn feilen the bar played, not the one written.
func (r *rhythm) cueBar() {
	for h := 0; h < r.hands(); h++ {
		onsets := r.onsets[h]
		if r.step == drill.StepCorrect {
			onsets = drill.BarOnsets(r.played[h])
		}
		for _, o := range onsets {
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
	// the tempo in the middle of the foot (rhythmTempo), the two
	// buttons either side of it
	y := a.Y + a.Height - ctrl
	w := (a.Width - 2*gap - tempoWidth(ctrl, gap)) / 2
	again = control.Button{Label: "Høyr att",
		Rect: rl.NewRectangle(a.X, y, w, ctrl)}
	next = control.Button{Label: "Neste", Key: "return",
		Rect: rl.NewRectangle(a.X+a.Width-w, y, w, ctrl)}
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

// tempoWidth is how wide the tempo is in the foot: two square buttons
// and the number between them.
func tempoWidth(ctrl, gap float32) float32 { return 2*ctrl + 2*gap + 150 }

// rhythmTempo is the tempo in the middle of the foot, between Høyr att
// and Neste: slower, the number (label), faster.
func (g *rhythmPage) rhythmTempo() (slower, faster control.Button,
	label rl.Rectangle) {
	_, _, again, _ := g.rhythmParts()
	gap := float32(buttonGap)
	if look.Touch {
		gap = look.Pad
	}
	ctrl := again.Rect.Height
	x := again.Rect.X + again.Rect.Width + gap
	y := again.Rect.Y
	slower = control.Button{Label: "–",
		Rect: rl.NewRectangle(x, y, ctrl, ctrl)}
	label = rl.NewRectangle(x+ctrl, y, 2*gap+150, ctrl)
	faster = control.Button{Label: "+",
		Rect: rl.NewRectangle(label.X+label.Width, y, ctrl, ctrl)}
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

// cellButtons are Finn feilen's buttons, in the room to strike in: one
// under each cell of the right hand's bar, as wide as the cell is on
// the strip, with its number as its key.
func (g *rhythmPage) cellButtons() []control.Button {
	strip, tap, _, _ := g.rhythmParts()
	gap := float32(buttonGap)
	if look.Touch {
		gap = look.Pad
	}
	// the strip's beats, as drawRhythmStrip lays them out
	in := float32(look.Pad)
	bw := (strip.Width - 2*in) / (drill.RhythmBeats + 0.5)
	h := min(tap.Rect.Height, 160)
	var out []control.Button
	b := 0
	for i, c := range g.rhythm.bars[drill.HandR] {
		beats := drill.Cells[c].Beats
		x := strip.X + in + (float32(b)+0.25)*bw + gap/2
		n := fmt.Sprint(i + 1)
		out = append(out, control.Button{Label: n, Key: n,
			Rect: rl.NewRectangle(x, tap.Rect.Y,
				float32(beats)*bw-gap, h)})
		b += beats
	}
	return out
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
		if r.step == drill.StepCorrect {
			for i, b := range g.cellButtons() {
				key := rl.KeyOne + int32(i)
				if control.Pressed(b) || keyHit(key) {
					r.chosen = i
					g.judgeRhythm()
					break
				}
			}
			break
		}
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
	// slower or faster, in any state: a bar not yet answered begins
	// again in the new tempo (setTempo)
	slower, faster, _ := g.rhythmTempo()
	bpm := g.rhythmBpm(*r)
	if control.Pressed(slower) && bpm > settings.RhythmBpmMin {
		g.setTempo(bpm - settings.RhythmBpmStep)
		return
	}
	if control.Pressed(faster) && bpm < settings.RhythmBpmMax {
		g.setTempo(bpm + settings.RhythmBpmStep)
		return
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

// downbeatClip is the click on a bar's first beat, heavier than the
// others (internal/sound/downbeat.go)
var downbeatClip *sound.Clip

// downbeat reports whether click n, counted from the origin, is the
// first beat of a bar: the bar line, where the click is heavier.
func downbeat(n int) bool { return n%drill.RhythmBeats == 0 }

// clickRhythm hands the beat's clicks to the sound, each a little
// before its moment: one every beat, as long as the screen is open,
// the first of each bar heavier, so the bar line pulls.
func (g *rhythmPage) clickRhythm(now float64) {
	r := &g.rhythm
	for {
		at := r.origin + float64(r.clicks)*r.beat
		if now < at-sound.Ahead {
			return
		}
		clip := thwockClip
		if downbeat(r.clicks) {
			clip = downbeatClip
		}
		// a click whose moment is long gone (the app slept): left out
		if clip != nil && at > now-0.05 {
			clip.PlayIn(max(at-now, 0))
		}
		r.clicks++
	}
}

// endRhythm keeps the lesson's score and goes back to the list.
func (g *rhythmPage) endRhythm() {
	r := &g.rhythm
	if r.p >= 0 && !r.listen {
		g.Progress.Record(g.Programs[r.p].ID, r.n,
			100*r.right/r.total)
	}
	g.leaveRhythm()
}

// leaveRhythm goes back where the exercise was started: the lesson
// list, or from free practice the group's home.
func (g *rhythmPage) leaveRhythm() {
	g.Player.Stop()
	g.rhythm.cues = nil
	g.Screen = commons.ScreenProgram
	if g.rhythm.p < 0 {
		g.Screen = commons.ScreenHome
	}
}

// askRhythmCard asks a rhythm card in gjentaking as its task asks:
// heard and struck back (Høyr og slå), read and struck (Les og slå),
// or read while another is heard (Finn feilen). The click goes on
// from the card before when that was a rhythm card at the same tempo.
func (g *Game) askRhythmCard(id string, c drill.RhythmCard) {
	old := g.rhythm
	step := drill.StepRead
	switch c.Task {
	case drill.TaskEcho:
		step = drill.StepHear
	case drill.TaskCorrect:
		step = drill.StepCorrect
	}
	r := rhythm{p: -1, stage: drill.RhythmStages[c.Stage], step: step,
		cardID: id}
	r.tempoKey = r.stage.Title
	r.beat = 60 / g.rhythmBpm(r)
	r.origin, r.clicks = look.Seconds()+0.4, 0
	if g.Screen == commons.ScreenRhythm && old.beat == r.beat {
		r.origin, r.clicks = old.origin, old.clicks
	} else {
		g.Voice.Hush()
		g.Player.Stop()
		g.schedule = g.schedule[:0]
	}
	r.bars = c.Bars
	r.setLines()
	if r.step == drill.StepCorrect && r.changed < 0 {
		r.step = drill.StepRead // nothing to swap: read it
	}
	g.rhythm = r
	g.Screen = commons.ScreenRhythm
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
