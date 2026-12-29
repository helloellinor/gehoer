package rhythm

import (
	"fmt"
	"math"

	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// How a rhythm question runs and is drawn. What is taught, and what
// it rests on, is in internal/drill (rhythm.go).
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
	at      float64
	hand    int
	sounded bool
}

// round is the rhythm exercise as it runs.
type round struct {
	p, n         int // program and lesson; p < 0: free practice
	stage        drill.RhythmStage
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
	// where the tempo the player chose is kept (Progress.RhythmBpm):
	// the stage's title, or "fri"
	tempoKey string
}

// hands is how many hands the stage is played with.
func (r *round) hands() int {
	if r.stage.Hands == drill.HandsOne {
		return 1
	}
	return 2
}

// rhythmBpm is the tempo r goes at, beats a minute: the one the player
// chose for its stage, or the stage's own.
func (p *Page) rhythmBpm(r round) float64 {
	if bpm, ok := p.Progress.RhythmBpm[r.tempoKey]; ok {
		return bpm
	}
	return r.stage.Bpm
}

// tempoScale is how many times faster than its stage's own tempo the
// bar goes: under 1 when the player has slowed it down.
func (r *round) tempoScale() float64 { return 60 / r.beat / r.stage.Bpm }

// setTempo sets the tempo to bpm, within what may be chosen, and keeps
// it for the stage; the stage's own tempo is kept as no choice. A bar
// not yet answered is begun again in it at once; an answered one
// stands as it was struck, and the next bar comes in the new tempo.
func (p *Page) setTempo(bpm float64) {
	r := &p.round
	bpm = min(max(bpm, drill.RhythmBpmMin), drill.RhythmBpmMax)
	if p.Progress.RhythmBpm == nil {
		p.Progress.RhythmBpm = map[string]float64{}
	}
	p.Progress.RhythmBpm[r.tempoKey] = bpm
	if bpm == r.stage.Bpm {
		delete(p.Progress.RhythmBpm, r.tempoKey)
	}
	p.Progress.Save()
	if r.state != rhythmDone && !r.replay {
		p.playRhythm()
	}
}

// takeTempo puts the click in the tempo chosen, when it has changed:
// it goes on from its next beat in it.
func (p *Page) takeTempo() {
	r := &p.round
	beat := 60 / p.rhythmBpm(*r)
	if beat == r.beat {
		return
	}
	r.origin += float64(r.clicks) * r.beat
	r.clicks = 0
	r.beat = beat
}

// Start begins lesson of program (program < 0: free practice), and
// opens the rhythm screen. With listen, the bars are only heard and
// shown, nothing is asked. What sounded before is hushed.
func (p *Page) Start(program, lesson int, listen bool) {
	p.Voice.Hush()
	p.Player.Stop()
	// free practice: every duple cell, read
	free := drill.RhythmStage{Bpm: 80,
		Meter: drill.Meter{Top: 4, Bottom: 4},
		Cells: []int{drill.CellTa, drill.CellTaka, drill.CellTiki,
			drill.CellTaa, drill.CellTaaKa, drill.CellPause,
			drill.CellTieTaka}}
	r := round{p: program, n: lesson, stage: free,
		step: drill.StepRead, listen: listen, tempoKey: "fri"}
	if program >= 0 {
		prog := p.Programs[program]
		r.stage, r.step = drill.RhythmStages[prog.Stage], lesson
		r.total = prog.Lessons[lesson].Questions
		r.tempoKey = r.stage.Title
	}
	if listen {
		r.step = drill.StepName // heard with its syllables
	}
	r.beat = 60 / p.rhythmBpm(r)
	r.origin = look.Seconds() + 0.4
	p.round = r
	p.Screen = commons.ScreenRhythm
	p.nextRhythm()
}

// nextRhythm makes a new bar and begins it.
func (p *Page) nextRhythm() {
	r := &p.round
	old := r.bars
	for try := 0; try < 20; try++ {
		r.bars = drill.MakeBars(r.stage)
		r.setLines()
		if r.barsGood(old) {
			break
		}
	}
	p.playRhythm()
}

// setLines works out each hand's strokes and their lengths from bars,
// and in Finn feilen the bar played: the right hand's with one cell
// swapped, and the left's the same when the hands strike together.
func (r *round) setLines() {
	for h := range r.bars {
		r.onsets[h] = drill.BarOnsets(r.bars[h])
		r.durs[h] = drill.BarDurations(r.bars[h])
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
func (r *round) barsGood(old [2][]int) bool {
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
	return !apart ||
		!drill.SameBar(r.bars[drill.HandR], r.bars[drill.HandL])
}

// nextBarLine is the first bar line at least lead beats from now.
func (r *round) nextBarLine(lead float64) float64 {
	bar := drill.RhythmBeats * r.beat
	n := math.Ceil((look.Seconds() + lead*r.beat - r.origin) / bar)
	return r.origin + max(n, 0)*bar
}

// nextCleanBeat is the first beat of the running click, at least lead
// seconds from now, that is still clean to begin on (its click not yet
// sounded), made a bar line: the beats are counted from it from now on, so
// no count-in waits for the old bar to end (Sak 173).
func (r *round) nextCleanBeat(lead float64) float64 {
	from := look.Seconds() + max(0.05, lead)
	n := math.Ceil((from - r.origin) / r.beat)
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
//
// What the game says and shows of the answer before, as that the day's
// goal is reached, is over first: the ear and the eye are the bar's.
func (p *Page) playRhythm() {
	r := &p.round
	p.takeTempo() // one chosen since the bar before
	r.state, r.replay = rhythmPlays, false
	r.taps, r.hit = [2][]float64{}, [2][]bool{}
	r.lifts = [2][]float64{}
	r.at = r.nextCleanBeat(p.Frame.Ahead())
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
func (p *Page) replayRhythm() {
	r := &p.round
	r.state, r.replay = rhythmPlays, true
	r.at = r.nextBarLine(1)
	r.cues = r.cues[:0]
	r.cueBar()
	r.opens = r.at + drill.RhythmBeats*r.beat
}

// Resume puts the screen in order when the player has been away and no
// frame has come meanwhile (package game, comeBack). The bar's strokes are
// then overdue, and would sound at once.
//
// A bar broken off is begun again, in the hearing of it or in the striking;
// it is not counted as asked for again (retried). Of an answered bar heard
// again, what is overdue is left out: Høyr att is there. The click looks
// after itself (clickRhythm).
func (p *Page) Resume() {
	r := &p.round
	if p.Screen != commons.ScreenRhythm {
		return
	}
	now, late := look.Seconds(), false
	for _, c := range r.cues {
		late = late || !c.sounded && c.at < now
	}
	_, struck := r.firstTap()
	switch {
	case r.state == rhythmPlays && late && r.replay:
		r.cues = r.cues[:0]
	case r.state == rhythmPlays && late,
		r.state == rhythmWaits && struck:
		p.playRhythm()
	}
}

// cueBar sets the bar's strokes to sound from r.at, each hand's in
// its own sound: in Finn feilen the bar played, not the one written.
func (r *round) cueBar() {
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

// rhythmParts lays the screen out: the strip where the bar is shown,
// the room to strike in, and under it listening again and going on.
// Two lines of notes need a taller strip than one.
func (p *Page) rhythmParts() (strip rl.Rectangle,
	tap, again, next control.Button) {
	a := p.PageRoom()
	gap, ctrl := float32(look.ButtonGap), float32(look.ButtonH)
	if look.Touch {
		gap, ctrl = look.Pad, 100
	}
	rest := a.Height - ctrl - 2*gap
	stripH := min(rest*0.5, 340)
	if p.round.hands() == 2 {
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

// WordsRoom is the room for words that flash: at the top of the pad to
// strike, over its name. Of two pads it is the left, and on the Mac beside
// the letter of its key: across both they lay over the other's. In Finn
// feilen it is under the buttons.
func (p *Page) WordsRoom() rl.Rectangle {
	const name = 24 // the largest a button's name is written
	_, tap, _, _ := p.rhythmParts()
	r := tap.Rect
	if p.round.step == drill.StepCorrect {
		h := cellHeight(r.Height)
		return rl.NewRectangle(r.X+look.Pad, r.Y+h,
			r.Width-2*look.Pad, r.Height-h)
	}
	if p.round.hands() == 2 && !look.Touch {
		pads, _ := p.rhythmPads(tap)
		r = pads[drill.HandL].Rect
		r.X, r.Width = r.X+look.Pad, r.Width-look.Pad
	}
	return rl.NewRectangle(r.X+look.Pad, r.Y+look.Small, r.Width-2*look.Pad,
		(r.Height-name*look.TextScale())/2-2*look.Small)
}

// FootButtons are the buttons along the foot: listening again, the tempo's
// two, and going on.
func (p *Page) FootButtons() [4]rl.Rectangle {
	_, _, again, next := p.rhythmParts()
	slower, faster, _ := p.rhythmTempo()
	return [4]rl.Rectangle{again.Rect, slower.Rect, faster.Rect, next.Rect}
}

// NotesRooms is where each hand's notes stand on the strip: from the top of
// their stems to the foot of the time signature.
func (p *Page) NotesRooms() []rl.Rectangle {
	strip, _, _, _ := p.rhythmParts()
	in := float32(look.Pad)
	bw := (strip.Width - 2*in) / (drill.RhythmBeats + 0.5)
	line, _, sp := p.round.rhythmRows(strip, bw)
	var rooms []rl.Rectangle
	for _, y := range line[:p.round.hands()] {
		rooms = append(rooms, rl.NewRectangle(strip.X+in, y-3.5*sp,
			strip.Width-2*in, 5.7*sp))
	}
	return rooms
}

// CellRooms is where Finn feilen's buttons stand; in the other steps there
// are none.
func (p *Page) CellRooms() (rooms []rl.Rectangle) {
	if p.round.step != drill.StepCorrect {
		return nil
	}
	for _, b := range p.cellButtons() {
		rooms = append(rooms, b.Rect)
	}
	return rooms
}

// tempoWidth is how wide the tempo is in the foot: two square buttons
// and the number between them.
func tempoWidth(ctrl, gap float32) float32 { return 2*ctrl + 2*gap + 150 }

// rhythmTempo is the tempo in the middle of the foot, between Høyr att
// and Neste: slower, the number (label), faster.
func (p *Page) rhythmTempo() (slower, faster control.Button,
	label rl.Rectangle) {
	_, _, again, _ := p.rhythmParts()
	gap := float32(look.ButtonGap)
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
func (p *Page) rhythmPads(tap control.Button) (pads [2]control.Button,
	keys [2]int32) {
	if p.round.hands() == 1 {
		return [2]control.Button{tap}, [2]int32{rl.KeySpace}
	}
	gap := float32(look.ButtonGap)
	if look.Touch {
		gap = look.Pad
	}
	w := (tap.Rect.Width - gap) / 2
	half := tap.Rect
	half.Width = w
	pads[drill.HandL] = control.Button{Label: "Venstre", Key: "F",
		Rect: half}
	half.X += w + gap
	pads[drill.HandR] = control.Button{Label: "Høgre", Key: "J",
		Rect: half}
	return pads, [2]int32{drill.HandR: rl.KeyJ, drill.HandL: rl.KeyF}
}

// cellHeight is how high Finn feilen's buttons are in a room this high: so
// that the words that flash have room under them.
func cellHeight(room float32) float32 {
	const words = 44
	return min(room-words*look.TextScale(), 160)
}

// cellButtons are Finn feilen's buttons, in the room to strike in: one
// under each cell of the right hand's bar, as wide as the cell is on
// the strip, with its number as its key.
func (p *Page) cellButtons() []control.Button {
	strip, tap, _, _ := p.rhythmParts()
	gap := float32(look.ButtonGap)
	if look.Touch {
		gap = look.Pad
	}
	// the strip's beats, as drawRhythmStrip lays them out
	in := float32(look.Pad)
	bw := (strip.Width - 2*in) / (drill.RhythmBeats + 0.5)
	h := cellHeight(tap.Rect.Height)
	var out []control.Button
	b := 0
	for i, c := range p.round.bars[drill.HandR] {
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

// Update runs the rhythm screen for a frame. In gjentaking, when
// Neste is pressed on an answered card, it reports next, and whether
// that card was answered right: the game then counts it and asks the
// next card.
func (p *Page) Update() (next, right bool) {
	r := &p.round
	now := look.Seconds()
	if p.Frame.BackPressed() {
		p.leaveRhythm()
		return false, false
	}
	p.clickRhythm(now)
	r.soundCues(now)
	switch {
	case r.state == rhythmPlays:
		r.open(now)
	case r.state == rhythmWaits && r.step == drill.StepCorrect:
		p.takeCell()
	case r.state == rhythmWaits:
		p.takeStrokes(now)
	}
	// one of the buttons at the foot in a frame
	if p.tempoPressed() || p.againPressed() || !p.nextPressed() {
		return false, false
	}
	if r.cardID != "" {
		return true, r.good // the game asks the next card
	}
	if r.total > 0 && r.asked >= r.total {
		p.endRhythm()
		return false, false
	}
	p.nextRhythm()
	return false, false
}

// soundCues sounds the strokes of the bar whose moment has come.
func (r *round) soundCues(now float64) {
	for i := range r.cues {
		c := &r.cues[i]
		if c.sounded || now < c.at {
			continue
		}
		c.sounded = true
		handClap(c.hand).Play()
	}
}

// open lets the player in when the bar has been heard; where nothing is
// asked of them, the question is done.
func (r *round) open(now float64) {
	if now < r.opens {
		return
	}
	r.state = rhythmWaits
	if r.listen || r.replay {
		r.state = rhythmDone
	}
}

// takeCell takes the answer in Finn feilen: the cell that was played
// otherwise than it is written.
func (p *Page) takeCell() {
	for i, b := range p.cellButtons() {
		key := rl.KeyOne + int32(i)
		if control.Pressed(b) || p.Frame.KeyHit(key) {
			p.round.chosen = i
			p.judgeRhythm()
			return
		}
	}
}

// takeStrokes takes the strokes of this frame, and judges the bar when it
// is over: when its length has gone since the first stroke (a long last
// note is held to its end), or with a stroke too many. The click goes on.
func (p *Page) takeStrokes(now float64) {
	r := &p.round
	_, tap, _, _ := p.rhythmParts()
	pads, keys := p.rhythmPads(tap)
	many := false
	for h := 0; h < r.hands(); h++ {
		byKey := p.Frame.KeyHit(keys[h])
		if byKey || control.PressedSilently(pads[h]) {
			r.taps[h] = append(r.taps[h], now)
			r.lifts[h] = append(r.lifts[h], -1)
			r.via[h] = byKey
			r.downAt[h] = now
			handClap(h).Play()
		}
		r.letGo(h, pads[:r.hands()], keys[h], now)
		many = many || len(r.taps[h]) > len(r.onsets[h])
	}
	t0, struck := r.firstTap()
	if struck && (many || now-t0 > r.wait()*r.beat) {
		p.judgeRhythm()
	}
}

// tempoPressed sets the tempo slower or faster when a button for it is
// pressed, in any state, and reports whether it did. A bar not yet
// answered begins again in the new tempo (setTempo).
func (p *Page) tempoPressed() bool {
	slower, faster, _ := p.rhythmTempo()
	bpm := p.rhythmBpm(p.round)
	if control.Pressed(slower) && bpm > drill.RhythmBpmMin {
		p.setTempo(bpm - drill.RhythmBpmStep)
		return true
	}
	if control.Pressed(faster) && bpm < drill.RhythmBpmMax {
		p.setTempo(bpm + drill.RhythmBpmStep)
		return true
	}
	return false
}

// againPressed lets the bar be heard again when Høyr att is pressed, and
// reports whether it was. An answered bar keeps its answer; one that
// waits is begun again, and is then not right at the first try (retried).
func (p *Page) againPressed() bool {
	r := &p.round
	_, _, again, _ := p.rhythmParts()
	if r.state == rhythmPlays || !control.Pressed(again) {
		return false
	}
	if r.state == rhythmDone {
		p.replayRhythm()
	} else {
		r.retried = true
		p.playRhythm()
	}
	return true
}

// nextPressed reports whether Neste is pressed on an answered bar, or
// return hit. The key is taken in any state, so nothing else gets it.
func (p *Page) nextPressed() bool {
	_, _, _, next := p.rhythmParts()
	enter := p.Frame.KeyHit(rl.KeyEnter) ||
		p.Frame.KeyHit(rl.KeyKpEnter)
	return p.round.state == rhythmDone &&
		(control.Pressed(next) || enter)
}

// opensBar reports whether click n, counted from the origin, is the
// first beat of a bar: the bar line, where the click is heavier.
func opensBar(n int) bool { return n%drill.RhythmBeats == 0 }

// clickRhythm sounds the beat's clicks, each at its moment: one every
// beat, as long as the screen is open, the first of each bar heavier, so
// the bar line pulls.
func (p *Page) clickRhythm(now float64) {
	r := &p.round
	for {
		at := r.origin + float64(r.clicks)*r.beat
		if now < at {
			return
		}
		clip := p.Beat
		if opensBar(r.clicks) {
			clip = p.Downbeat
		}
		// a click whose moment is long gone (the app slept): left out
		if clip != nil && at > now-0.05 {
			clip.Play()
		}
		r.clicks++
	}
}

// endRhythm keeps the lesson's score and goes back to the list.
func (p *Page) endRhythm() {
	r := &p.round
	if r.p >= 0 && !r.listen {
		p.Progress.Record(p.Programs[r.p].ID, r.n,
			100*r.right/r.total)
	}
	p.leaveRhythm()
}

// leaveRhythm goes back where the exercise was started: the lesson
// list, or from free practice the group's home.
func (p *Page) leaveRhythm() {
	p.Player.Stop()
	p.round.cues = nil
	p.Screen = commons.ScreenProgram
	if p.round.p < 0 {
		p.Screen = commons.ScreenHome
	}
}

// AskCard asks rhythm card c, whose id is id, in gjentaking as its
// task asks: heard and struck back (Høyr og slå), read and struck
// (Les og slå), or read while another is heard (Finn feilen).
//
// The click goes on from the card before when that was a rhythm card
// at the same tempo; then AskCard reports kept. Otherwise what
// sounded is hushed, and the click begins anew; but what is said of a
// rhythm card just answered is said to its end.
func (p *Page) AskCard(id string, c drill.RhythmCard) (kept bool) {
	old := p.round
	step := drill.StepRead
	switch c.Task {
	case drill.TaskEcho:
		step = drill.StepHear
	case drill.TaskCorrect:
		step = drill.StepCorrect
	}
	r := round{p: -1, stage: drill.RhythmStages[c.Stage], step: step,
		cardID: id}
	r.tempoKey = r.stage.Title
	r.beat = 60 / p.rhythmBpm(r)
	r.origin, r.clicks = look.Seconds()+0.4, 0
	wasHere := p.Screen == commons.ScreenRhythm
	kept = wasHere && old.beat == r.beat
	if kept {
		r.origin, r.clicks = old.origin, old.clicks
	} else {
		p.Player.Stop()
	}
	if !wasHere {
		p.Voice.Hush()
	}
	r.bars = c.Bars
	r.setLines()
	if r.step == drill.StepCorrect && r.changed < 0 {
		r.step = drill.StepRead // nothing to swap: read it
	}
	p.round = r
	p.Screen = commons.ScreenRhythm
	p.playRhythm()
	return kept
}
