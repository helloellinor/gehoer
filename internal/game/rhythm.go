package game

import (
	"fmt"
	"math/rand"
	"strings"
)

// Rytme: rhythms learned by ear and eye together, then read alone.
// This file is what is taught: the cells, the stages and their steps.
// How a question runs and is drawn is in rhythmround.go.
//
// What it rests on (Sak 139):
//   - Sound before symbol: a pattern is heard and played before it
//     is named, and named before it is read alone; reading is to
//     know again what the ear has (Gordon's skill learning sequence:
//     aural/oral, verbal association, symbolic association). Since
//     Sak 143 the notes stand there from the first step, as asked:
//     they are seen while the bar is heard, a cursor going over them.
//   - The order of the content is Gordon's rhythm content sequence:
//     the beat and its halves in duple meter, then triple meter, then
//     divisions, elongations, rests and last ties.
//   - Syllables carry rhythm better than counting (Bebeau 1982,
//     Colley 1987). The names here are the user's own: ta, ta-ka.
//   - The hard part of reading rhythm is holding the pulse, more than
//     misreading (Univ. of Washington, internal pulse): so the click
//     never stops (Sak 142), and every bar begins on its bar line.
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
	headRest  // a quarter rest: no stroke
	headRest8 // an eighth rest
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
	cellKa
	cellHemi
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
	// the second half of the beat alone: the other hand has the first
	cellKa: {name: "ka", beats: 1,
		notes: []rnote{{head: headRest8}, {at: 0.5, flag: true}},
		says:  []string{"", "ka"}},
	// three even strokes over two beats of triple meter: with two
	// beats in the other hand, two against three
	cellHemi: {name: "ta-ta-ta", beats: 2, triple: true,
		notes: []rnote{{}, {at: 2.0 / 3}, {at: 4.0 / 3}}},
}

// How the two hands of a stage go together.
const (
	handsOne   = iota // one hand, one line
	handsSame         // both strike the same
	handsTurns        // by turns: one on the beat, the other after it
	handsPulse        // one holds the beat, the other has the rhythm
	handsFree         // a rhythm each
	handsCross        // two against three
)

// The two hands: each has a line of notes, a pad and a sound.
const (
	handR = iota // the upper line; the only hand of a one-hand stage
	handL
)

// rstage is one kind of rhythm content: a card on Rytme's home.
type rstage struct {
	title, about string
	cells        []int
	bpm          float64
	triple       bool
	hands        int // handsOne, or how two hands go together
}

// rhythmStages in the order they are learned.
var rhythmStages = []rstage{
	{"Ta og ta-ka", "Slaget og dei to halvdelane av det.",
		[]int{cellTa, cellTaka}, 80, false, handsOne},
	{"Tredelt takt", "Slaget delt i tre: ta-ka-da.",
		[]int{cellTri, cellTakada, cellTaDa}, 72, true, handsOne},
	{"Sekstendelar", "Slaget delt i fire: ti-ki-ti-ki.",
		[]int{cellTa, cellTaka, cellTiki, cellTaTiki, cellTikiTa},
		66, false, handsOne},
	{"Lange notar", "Tonar som varer over fleire slag: ta-a.",
		[]int{cellTa, cellTaka, cellTaa, cellTaaKa}, 80, false,
		handsOne},
	{"Pausar", "Slag der det er stilt.",
		[]int{cellTa, cellTaka, cellTaa, cellPause}, 80, false,
		handsOne},
	{"Bindebogar", "To notar bundne saman til éin lang tone.",
		[]int{cellTa, cellTaka, cellTieTaka, cellTieTaa}, 80, false,
		handsOne},
	// Two hands (Sak 144). What it rests on:
	//   - Two hands do not become independent: also skilled players
	//     strike one rhythm woven of both (Klapp 1985, 1998; Summers
	//     1993; Ivry and Hazeltine 1999). So both lines are shown and
	//     heard together, and named as one: S(aman), H(øgre),
	//     V(enstre). Each hand alone first helps little.
	//   - Together is the steadiest, by turns harder, and it falls
	//     back to together as the tempo rises (Kelso): so that order,
	//     and slowly.
	//   - Thin: the order after that (pulse against rhythm, a rhythm
	//     each, two against three) follows how uneven the hands are;
	//     it is not tried on beginners.
	{"Saman", "Båe hender slår same rytmen.",
		[]int{cellTa, cellTaka}, 66, false, handsSame},
	{"Annankvar", "Éi hand på slaget, hi midt imillom.",
		[]int{cellTa, cellKa}, 60, false, handsTurns},
	{"Puls og rytme", "Éi hand held slaget, hi slår rytmen.",
		[]int{cellTa, cellTaka}, 60, false, handsPulse},
	{"To rytmar", "Kvar hand sin eigen rytme.",
		[]int{cellTa, cellTaka, cellTaa}, 60, false, handsFree},
	{"To mot tre", "Tri slag i éi hand mot to i hi.",
		[]int{cellTri, cellHemi}, 56, true, handsCross},
}

// The four steps of a stage, one lesson each. The notes are shown in
// all of them (Sak 143): the steps differ in what else helps.
const (
	stepHear      = iota // heard, then played in
	stepName             // heard, with the syllables over the notes
	stepReadNamed        // not heard: read, with the syllables
	stepRead             // read alone; the syllables when done
)

var rhythmSteps = [...]string{"Høyr og slå", "Med stavingar",
	"Les med stavingar", "Les og slå"}

// rhythmBeats is the length of a bar asked. Its strokes sound as a
// clap (clap.go), the beat as the click of a button.
const rhythmBeats = 4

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

// What Rytme's two pages are, on their cards.
const (
	rhythmOneAbout = "Slaget og delingane av det, lange notar, " +
		"pausar og bogar."
	rhythmTwoAbout = "Båe hender: saman, annankvar og kvar sin rytme."
)

// rhythmPages gives Rytme, the last of groups, a page for one hand
// and a page for two: its stages were too many for one home (Sak 158).
func rhythmPages(programs []Program, groups []Group) []Group {
	r := len(groups) - 1
	one, two := groups[r], groups[r]
	one.Title, one.About = "Éi hand", rhythmOneAbout
	two.Title, two.About = "To hender", rhythmTwoAbout
	one.Programs, one.Headings = nil, nil
	two.Programs, two.Headings = nil, nil
	for _, p := range groups[r].Programs {
		page := &one
		if rhythmStages[programs[p].Stage].hands != handsOne {
			page = &two
		}
		page.Programs = append(page.Programs, p)
		page.Headings = append(page.Headings, programs[p].Title)
	}
	one.Under, two.Under = r+1, r+1
	groups[r].Subs = []int{len(groups), len(groups) + 1}
	return append(groups, one, two)
}

// rhythmFreeAbout is what free practice of rhythm is, on its card.
const rhythmFreeAbout = "Les og slå taktar utan ende, med alt i."

// rhythmAt reports whether program p (p < 0: the open group's free
// practice) is rhythm.
func (g *core) rhythmAt(p int) bool {
	if p < 0 {
		return g.groups[g.group].Kind == kindRhythm
	}
	return g.programs[p].Kind == kindRhythm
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

// makeBars makes a bar for each hand of stage st, as its hands go
// together; a one-hand stage has the right hand's only.
func makeBars(st rstage) (bars [2][]int) {
	one := makeBar(st.cells)
	plain := []int{st.cells[0], st.cells[0], st.cells[0], st.cells[0]}
	switch st.hands {
	case handsOne:
		bars[handR] = one
	case handsSame:
		bars[handR], bars[handL] = one, one
	case handsPulse:
		bars[handR], bars[handL] = one, plain
	case handsFree:
		bars[handR], bars[handL] = one, makeBar(st.cells)
	case handsTurns:
		// each beat: both on it, or one on it and the other after
		for b := 0; b < rhythmBeats; b++ {
			pair := [][2]int{{cellTa, cellTa}, {cellTa, cellKa},
				{cellKa, cellTa}}[rand.Intn(3)]
			bars[handR] = append(bars[handR], pair[handR])
			bars[handL] = append(bars[handL], pair[handL])
		}
	case handsCross:
		// each half: three against two, or both on the two beats
		two := []int{cellTri, cellTri}
		for half := 0; half < 2; half++ {
			pair := [][2][]int{{{cellHemi}, two}, {two, {cellHemi}},
				{two, two}}[rand.Intn(3)]
			bars[handR] = append(bars[handR], pair[handR]...)
			bars[handL] = append(bars[handL], pair[handL]...)
		}
	}
	// either hand may have the harder line
	if st.hands > handsSame && rand.Intn(2) == 0 {
		bars[handR], bars[handL] = bars[handL], bars[handR]
	}
	return bars
}

// barOnsets are the strokes of a bar, in beats from its start: its
// notes, but not rests and not the notes a tie holds on to.
func barOnsets(bar []int) []float64 {
	var out []float64
	b := 0.0
	for _, c := range bar {
		tied := false
		for _, n := range cells[c].notes {
			if n.head < headRest && !tied {
				out = append(out, b+n.at)
			}
			tied = n.tie
		}
		b += float64(cells[c].beats)
	}
	return out
}

// barDurs is how long each stroke of barOnsets lasts, in beats: to the
// next note or rest of its cell, or to the cell's end. A tie holds the
// stroke through the note it is tied to. A quarter before a rest is
// one beat; a half note is two.
func barDurs(bar []int) []float64 {
	var out []float64
	for _, c := range bar {
		cl := cells[c]
		for i, n := range cl.notes {
			if n.head >= headRest || i > 0 && cl.notes[i-1].tie {
				continue
			}
			next := i + 1
			if n.tie {
				next++
			}
			end := float64(cl.beats)
			if next < len(cl.notes) {
				end = cl.notes[next].at
			}
			out = append(out, end-n.at)
		}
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

// stroke is a moment of a two-hand bar and who strikes it: S both
// (saman), H the right (høgre), V the left (venstre).
type stroke struct {
	at  float64
	who string
}

// weave is the two hands' strokes as the one rhythm they make.
func weave(onsets [2][]float64) []stroke {
	var out []stroke
	i, j := 0, 0
	r, l := onsets[handR], onsets[handL]
	for i < len(r) || j < len(l) {
		switch {
		case j == len(l) || i < len(r) && r[i] < l[j]-1e-6:
			out = append(out, stroke{r[i], "H"})
			i++
		case i == len(r) || l[j] < r[i]-1e-6:
			out = append(out, stroke{l[j], "V"})
			j++
		default:
			out = append(out, stroke{r[i], "S"})
			i, j = i+1, j+1
		}
	}
	return out
}
