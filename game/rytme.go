package game

import (
	"fmt"
	"math"
	"math/rand"
	"strings"

	"gehoer/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Rytme: rhythms learned by ear first, then by name, then as notes.
//
// What it rests on (Sak 139):
//   - Sound before symbol: a pattern is heard and played before it
//     is named, and named before its notes are shown; reading is to
//     know again what the ear has (Gordon's skill learning sequence:
//     aural/oral, verbal association, symbolic association).
//   - The order of the content is Gordon's rhythm content sequence:
//     the beat and its halves in duple meter, then triple meter, then
//     divisions, elongations, rests and last ties.
//   - Syllables carry rhythm better than counting (Bebeau 1982,
//     Colley 1987). The names here are the user's own: ta, ta-ka.
//   - The hard part of reading rhythm is holding the pulse, more than
//     misreading (Univ. of Washington, internal pulse): so the click
//     goes on while the bar is played in, as an echo in tempo.
//
// Each stage has the same four steps, one lesson each (rhythmSteps).

// A cell is a piece of a bar, one or two beats long: its notes, how
// they are beamed, and its name in syllables.
type cell struct {
	name   string
	beats  int
	triple bool // of triple meter: the beat is a dotted quarter
	notes  []rnote
	beams  [][2]int // notes joined by a beam: first and last
	beams2 [][2]int // by a second beam (sixteenths)
	says   []string // each note's syllable, where name does not split so
}

// syllables are what is said on each note of the cell: the name split
// at its hyphens, one piece a note, or says where a note holds two.
func (c cell) syllables() []string {
	if c.says != nil {
		return c.says
	}
	return strings.Split(c.name, "-")
}

// rnote is a note of a cell as it is written.
type rnote struct {
	at   float64 // in beats from the cell's start
	head int
	dot  bool
	flag bool // a single eighth: a flag on its stem
	tie  bool // tied to the next note, which is then not struck
}

const (
	headBlack = iota
	headHalf
	headRest // a quarter rest: no stroke
)

// Indices into cells.
const (
	cellTa = iota
	cellTaka
	cellTiki
	cellTaTiki
	cellTikiTa
	cellTaa
	cellTaaKa
	cellPause
	cellTieTaka
	cellTieTaa
	cellTri
	cellTakada
	cellTaDa
)

var cells = [...]cell{
	cellTa: {name: "ta", beats: 1, notes: []rnote{{}}},
	cellTaka: {name: "ta-ka", beats: 1, notes: []rnote{{}, {at: 0.5}},
		beams: [][2]int{{0, 1}}},
	cellTiki: {name: "ti-ki-ti-ki", beats: 1,
		notes: []rnote{{}, {at: 0.25}, {at: 0.5}, {at: 0.75}},
		beams: [][2]int{{0, 3}}, beams2: [][2]int{{0, 3}}},
	cellTaTiki: {name: "ta-ti-ki", beats: 1,
		notes: []rnote{{}, {at: 0.5}, {at: 0.75}},
		beams: [][2]int{{0, 2}}, beams2: [][2]int{{1, 2}}},
	cellTikiTa: {name: "ti-ki-ta", beats: 1,
		notes: []rnote{{}, {at: 0.25}, {at: 0.5}},
		beams: [][2]int{{0, 2}}, beams2: [][2]int{{0, 1}}},
	cellTaa: {name: "ta-a", beats: 2,
		notes: []rnote{{head: headHalf}}, says: []string{"ta-a"}},
	cellTaaKa: {name: "ta-a-ka", beats: 2,
		notes: []rnote{{dot: true}, {at: 1.5, flag: true}},
		says:  []string{"ta-a", "ka"}},
	cellPause: {name: "", beats: 1,
		notes: []rnote{{head: headRest}}},
	// the same sounds as ta-ka ta-ka with the third not struck, and
	// as ta-a-ka: a tie is another way to write a long tone
	cellTieTaka: {name: "ta-ka-a-ka", beats: 2,
		notes: []rnote{{}, {at: 0.5, tie: true}, {at: 1}, {at: 1.5}},
		beams: [][2]int{{0, 1}, {2, 3}}},
	cellTieTaa: {name: "ta-a-ka", beats: 2,
		notes: []rnote{{tie: true}, {at: 1}, {at: 1.5}},
		beams: [][2]int{{1, 2}}},
	cellTri: {name: "ta", beats: 1, triple: true,
		notes: []rnote{{dot: true}}},
	cellTakada: {name: "ta-ka-da", beats: 1, triple: true,
		notes: []rnote{{}, {at: 1.0 / 3}, {at: 2.0 / 3}},
		beams: [][2]int{{0, 2}}},
	cellTaDa: {name: "ta-da", beats: 1, triple: true,
		notes: []rnote{{}, {at: 2.0 / 3, flag: true}}},
}

// rstage is one kind of rhythm content: a card on Rytme's home.
type rstage struct {
	title, about string
	cells        []int
	bpm          float64
	triple       bool
}

// rhythmStages in the order they are learned.
var rhythmStages = []rstage{
	{"Ta og ta-ka", "Slaget og dei to halvdelane av det.",
		[]int{cellTa, cellTaka}, 80, false},
	{"Tredelt takt", "Slaget delt i tre: ta-ka-da.",
		[]int{cellTri, cellTakada, cellTaDa}, 72, true},
	{"Sekstendelar", "Slaget delt i fire: ti-ki-ti-ki.",
		[]int{cellTa, cellTaka, cellTiki, cellTaTiki, cellTikiTa},
		66, false},
	{"Lange notar", "Tonar som varer over fleire slag: ta-a.",
		[]int{cellTa, cellTaka, cellTaa, cellTaaKa}, 80, false},
	{"Pausar", "Slag der det er stilt.",
		[]int{cellTa, cellTaka, cellTaa, cellPause}, 80, false},
	{"Bindebogar", "To notar bundne saman til éin lang tone.",
		[]int{cellTa, cellTaka, cellTieTaka, cellTieTaa}, 80, false},
}

// The four steps of a stage, one lesson each.
const (
	stepHear = iota // heard and played in; shown as strokes only
	stepName        // the syllables are shown as it sounds
	stepSee         // the notes are shown as it sounds
	stepRead        // the notes alone: read and played, then heard
)

var rhythmSteps = [...]string{"Høyr og slå", "Med stavingar",
	"Sjå notane", "Les og slå"}

// rhythmBeats is the length of a bar asked. Its strokes sound as a
// clap (klapp.go), the beat as the click of a button.
const rhythmBeats = 4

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
	p, n         int // program and lesson; p < 0: free practice
	stage        rstage
	step         int
	beat         float64 // seconds a beat lasts
	total        int     // questions; 0: endless
	asked, right int
	listen       bool // only heard and shown, nothing asked

	bar    []int     // the cells of the bar asked
	onsets []float64 // its strokes, in beats from its start
	state  int
	start  float64 // when the count began
	opens  float64 // when the player's strokes begin to count
	cues   []cue
	taps   []float64 // when the player struck
	hit    []bool    // which strokes came at their time
	good   bool
	downAt float64 // the pad went down: it stays down a moment
	replay bool    // the answered bar is heard again, without a count
}

// rhythmPrograms are the stages, each a program of the four steps.
func rhythmPrograms() []Program {
	var out []Program
	for i, st := range rhythmStages {
		p := Program{ID: fmt.Sprint("rytme-", i+1), Title: st.title,
			About: st.about, Kind: kindRhythm, Stage: i}
		for _, step := range rhythmSteps {
			p.Lessons = append(p.Lessons, Lesson{Title: step,
				Choices: st.cells, Questions: 8})
		}
		out = append(out, p)
	}
	return out
}

// rhythmAbout is what Rytme is, on its home card.
const rhythmAbout = "Høyr ein rytme, slå han inn og lær å lesa han."

// rhythmGroup is Rytme's home card: a card for each stage on its
// own home, in the order they are learned.
func rhythmGroup(programs []Program) Group {
	gr := Group{Title: "Rytme", About: rhythmAbout, Kind: kindRhythm}
	for i, p := range programs {
		if p.Kind == kindRhythm {
			gr.Programs = append(gr.Programs, i)
			gr.Headings = append(gr.Headings, p.Title)
		}
	}
	return gr
}

// rhythmFreeAbout is what free practice of rhythm is, on its card.
const rhythmFreeAbout = "Les og slå taktar utan ende, med alt i."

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
		r.step = stepSee // heard with its notes
	}
	r.beat = 60 / r.stage.bpm
	g.rhythm = r
	g.screen = screenRhythm
	g.nextRhythm()
}

// nextRhythm makes a new bar and begins it.
func (g *Game) nextRhythm() {
	r := &g.rhythm
	old := r.bar
	for try := 0; try < 20; try++ {
		r.bar = makeBar(r.stage.cells)
		if len(barOnsets(r.bar)) >= 2 && !sameBar(r.bar, old) {
			break
		}
	}
	r.onsets = barOnsets(r.bar)
	r.replay = false
	g.playRhythm()
}

// makeBar fills four beats with cells picked from among from. A bar
// never begins with silence, and a cell of two beats needs the room.
func makeBar(from []int) []int {
	var bar []int
	for b := 0; b < rhythmBeats; {
		c := from[rand.Intn(len(from))]
		fits := b+cells[c].beats <= rhythmBeats
		if !fits || c == cellPause && b == 0 {
			c = from[0] // the stage's plain beat
		}
		bar = append(bar, c)
		b += cells[c].beats
	}
	return bar
}

// barOnsets are the strokes of a bar, in beats from its start: its
// notes, but not rests and not the notes a tie holds on to.
func barOnsets(bar []int) []float64 {
	var out []float64
	b := 0.0
	for _, c := range bar {
		tied := false
		for _, n := range cells[c].notes {
			if n.head != headRest && !tied {
				out = append(out, b+n.at)
			}
			tied = n.tie
		}
		b += float64(cells[c].beats)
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

// playRhythm begins the question: four beats counted in, the bar
// over four more, then the click goes on while it is played in, as
// an echo in tempo. The reading step has no bar to hear: the count,
// then the player.
func (g *Game) playRhythm() {
	r := &g.rhythm
	r.state, r.taps, r.hit = rhythmPlays, nil, nil
	r.start = rl.GetTime() + 0.4
	r.cues = r.cues[:0]
	clicks := 4 * rhythmBeats
	if r.listen {
		clicks = 2 * rhythmBeats
	}
	for i := 0; i < clicks; i++ {
		r.cues = append(r.cues, cue{at: r.start + float64(i)*r.beat})
	}
	if r.step == stepRead && !r.listen {
		r.opens = r.start + (rhythmBeats-0.4)*r.beat
		return
	}
	for _, o := range r.onsets {
		at := r.barStart() + o*r.beat
		r.cues = append(r.cues, cue{at: at, tone: true})
	}
	r.opens = r.barStart() + (rhythmBeats-0.4)*r.beat
}

// replayRhythm sounds the answered bar again, without a count, and
// leaves the answer standing.
func (g *Game) replayRhythm() {
	r := &g.rhythm
	now := rl.GetTime()
	r.state, r.replay = rhythmPlays, true
	r.start = now + 0.4 - rhythmBeats*r.beat
	r.cues = r.cues[:0]
	for i := 0; i < rhythmBeats; i++ {
		at := r.barStart() + float64(i)*r.beat
		r.cues = append(r.cues, cue{at: at})
	}
	for _, o := range r.onsets {
		at := r.barStart() + o*r.beat
		r.cues = append(r.cues, cue{at: at, tone: true})
	}
	r.opens = r.barStart() + rhythmBeats*r.beat
}

// barStart is when the bar begins: after the four beats counted in.
func (r *rhythm) barStart() float64 {
	return r.start + rhythmBeats*r.beat
}

// rhythmTolerance is how far from its time a stroke may come, in
// beats: a fifth of a beat, and never as much as half the shortest
// way between two strokes of the bar.
func rhythmTolerance(onsets []float64) float64 {
	tol := 0.2
	for i := 1; i < len(onsets); i++ {
		tol = math.Min(tol, 0.42*(onsets[i]-onsets[i-1]))
	}
	return tol
}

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
	tol := rhythmTolerance(r.onsets)
	for i, t := range r.taps {
		if i >= len(r.onsets) {
			break
		}
		got := (t - r.taps[0]) / r.beat
		want := r.onsets[i] - r.onsets[0]
		r.hit[i] = math.Abs(got-want) <= tol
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
	stripH := min(rest*0.5, 340)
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
			clap().PlayIn(c.at - now)
		} else if thwockClip != nil {
			thwockClip.PlayIn(c.at - now)
		}
	}
	_, tap, again, next := g.rhythmParts()
	struck := pressedAt(tap) || rl.IsKeyPressed(rl.KeySpace)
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
		if struck {
			r.taps = append(r.taps, now)
			r.downAt = now
			clap().Play()
		}
		if len(r.taps) == 0 {
			break
		}
		// over when the bar's length has gone since the first stroke,
		// or with a stroke too many
		last := r.onsets[len(r.onsets)-1] - r.onsets[0]
		late := now-r.taps[0] > (last+0.9)*r.beat
		if late || len(r.taps) > len(r.onsets) {
			r.cues = r.cues[:0] // the click stops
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

// shows is what of the bar is to be seen now: its syllables, its
// notes. By the step: nothing while it is only heard, the names from
// the second step, the notes from the third, both as it sounds; the
// reading step shows the notes at once and the names when done.
func (r *rhythm) shows() (names, notes bool) {
	switch r.step {
	case stepHear:
		return false, false
	case stepName:
		return true, false
	case stepSee:
		return true, true
	}
	return r.state == rhythmDone || r.replay, true
}

// drawRhythmStrip draws the bar on a panel: a mark for each beat,
// lit as it sounds; the bar as the step shows it (shows); and under
// it the player's strokes, green where they came in time.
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
	bw := (s.Width - 2*in) / (rhythmBeats + 0.5)
	x := func(beat float64) float32 {
		return s.X + in + (float32(beat)+0.75)*bw
	}
	sp := min(s.Height*0.075, bw*0.14) // a staff space
	line := s.Y + s.Height*0.5         // the line the notes stand on
	tapsY := s.Y + s.Height*0.8
	dot := 0.8 * sp

	// the beat sounding now: counted in, then through the bars
	sounding := -1
	if r.state != rhythmDone && now >= r.start && len(r.cues) > 0 {
		sounding = int((now - r.start) / r.beat)
	}
	counting := sounding >= 0 && sounding < rhythmBeats &&
		r.state == rhythmPlays
	for b := 0; b < rhythmBeats; b++ {
		ink := colFaint
		if sounding >= 0 && sounding%rhythmBeats == b {
			ink = colInk
		}
		h := 1.2 * sp
		if counting {
			h = 2.4 * sp // tall marks while it counts in
		}
		mark := rl.NewRectangle(x(float64(b))-1.5, tapsY-h/2, 3, h)
		rl.DrawRectangleRec(mark, ink)
	}

	names, notes := r.shows()
	done := r.state == rhythmDone || r.replay
	if notes {
		g.drawRhythmNotes(s, x, line, sp)
	} else if done {
		// heard only: the bar as balls, a long tone drawn out
		g.drawRhythmBalls(x, line, dot)
	}
	if names {
		b := 0.0
		for _, c := range r.bar {
			y := s.Y + in/2
			// each syllable over the middle of its own note
			for i, say := range cells[c].syllables() {
				at := x(b + cells[c].notes[i].at)
				g.textCentered(say, at, y, 20, colMuted)
			}
			b += float64(cells[c].beats)
		}
	}
	g.drawRhythmTaps(x, tapsY, dot, done)
}

// drawRhythmBalls draws the bar as it sounds: a ball for each stroke,
// drawn out to the next stroke when the tone is longer than a beat.
func (g *Game) drawRhythmBalls(x func(float64) float32, y, dot float32) {
	r := &g.rhythm
	for i, o := range r.onsets {
		until := float64(rhythmBeats)
		if i+1 < len(r.onsets) {
			until = r.onsets[i+1]
		}
		if until-o > 1 && !r.restAfter(o) {
			long := rl.NewRectangle(x(o)-dot, y-dot,
				x(until-1)-x(o)+2*dot, 2*dot)
			drawShape(long, roundCorners(long, 1), colInk)
			continue
		}
		g.rhythmBall(x(o), y, dot, colInk)
	}
}

// restAfter reports whether the beat after the stroke at o is a
// rest: then the tone is not long, the bar is silent there.
func (r *rhythm) restAfter(o float64) bool {
	b := 0.0
	for _, c := range r.bar {
		if c == cellPause && b > o && b <= o+1 {
			return true
		}
		b += float64(cells[c].beats)
	}
	return false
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
		if beat < rhythmBeats+0.25 {
			g.rhythmBall(x(beat), y, dot, ink)
		}
	}
}

// rhythmBall is a stroke's mark: a round ball.
func (g *Game) rhythmBall(cx, cy, radius float32, ink rl.Color) {
	ball := rl.NewRectangle(cx-radius, cy-radius, 2*radius, 2*radius)
	drawShape(ball, roundCorners(ball, 1), ink)
}

// PreviewRhythm opens a rhythm lesson of stage st at its step: asked,
// or answered with one stroke out of time.
func (g *Game) PreviewRhythm(st, step int, answered bool) {
	for p, prog := range g.programs {
		if prog.Kind == kindRhythm && prog.Stage == st {
			g.startRhythm(p, step, false)
		}
	}
	r := &g.rhythm
	switch st {
	case 0:
		r.bar = []int{cellTa, cellTaka, cellTaka, cellTa}
	case 1:
		r.bar = []int{cellTri, cellTakada, cellTaDa, cellTri}
	case 2:
		r.bar = []int{cellTiki, cellTaTiki, cellTikiTa, cellTa}
	case 3:
		r.bar = []int{cellTaaKa, cellTaa}
	case 4:
		r.bar = []int{cellTa, cellPause, cellTaka, cellPause}
	case 5:
		r.bar = []int{cellTieTaka, cellTieTaa}
	}
	r.onsets = barOnsets(r.bar)
	r.cues = nil
	r.state = rhythmWaits
	if answered {
		t := rl.GetTime()
		for i, o := range r.onsets {
			if i == 2 {
				o += 0.3 // one stroke late
			}
			r.taps = append(r.taps, t+o*r.beat)
		}
		g.judgeRhythm()
	}
}
