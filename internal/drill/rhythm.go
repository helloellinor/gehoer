package drill

import (
	"fmt"
	"math/rand"
	"strings"
)

// Rytme: rhythms learned by ear and eye together, then read alone.
// This file is what is taught: the cells, the stages and their steps.
// How a question runs is in internal/game/rhythmround.go, how it is
// judged in rhythmjudge.go, and how it is drawn in rhythmdraw.go.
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

// A Cell is a piece of a bar, one or two beats long: its notes, how
// they are beamed, and its name in syllables.
type Cell struct {
	name   string
	Beats  int
	Triple bool // of triple meter: the beat is a dotted quarter
	Notes  []rnote
	Beams  [][2]int // notes joined by a beam: first and last
	Beams2 [][2]int // by a second beam (sixteenths)
	says   []string // each note's syllable, where name does not split so
}

// Syllables are what is said on each note of the cell: the name split
// at its hyphens, one piece a note, or says where a note holds two.
func (c Cell) Syllables() []string {
	if c.says != nil {
		return c.says
	}
	return strings.Split(c.name, "-")
}

// rnote is a note of a cell as it is written.
type rnote struct {
	At   float64 // in beats from the cell's start
	Head int
	Dot  bool
	Flag bool // a single eighth: a flag on its stem
	Tie  bool // tied to the next note, which is then not struck
}

const (
	headBlack = iota
	HeadHalf
	HeadRest  // a quarter rest: no stroke
	HeadRest8 // an eighth rest
)

// Indices into cells.
const (
	CellTa = iota
	CellTaka
	CellTiki
	CellTaTiki
	CellTikiTa
	CellTaa
	CellTaaKa
	CellPause
	CellTieTaka
	CellTieTaa
	CellTri
	CellTakada
	CellTaDa
	CellKa
	CellHemi
)

var Cells = [...]Cell{
	CellTa: {name: "ta", Beats: 1, Notes: []rnote{{}}},
	CellTaka: {name: "ta-ka", Beats: 1, Notes: []rnote{{}, {At: 0.5}},
		Beams: [][2]int{{0, 1}}},
	CellTiki: {name: "ti-ki-ti-ki", Beats: 1,
		Notes: []rnote{{}, {At: 0.25}, {At: 0.5}, {At: 0.75}},
		Beams: [][2]int{{0, 3}}, Beams2: [][2]int{{0, 3}}},
	CellTaTiki: {name: "ta-ti-ki", Beats: 1,
		Notes: []rnote{{}, {At: 0.5}, {At: 0.75}},
		Beams: [][2]int{{0, 2}}, Beams2: [][2]int{{1, 2}}},
	CellTikiTa: {name: "ti-ki-ta", Beats: 1,
		Notes: []rnote{{}, {At: 0.25}, {At: 0.5}},
		Beams: [][2]int{{0, 2}}, Beams2: [][2]int{{0, 1}}},
	CellTaa: {name: "ta-a", Beats: 2,
		Notes: []rnote{{Head: HeadHalf}}, says: []string{"ta-a"}},
	CellTaaKa: {name: "ta-a-ka", Beats: 2,
		Notes: []rnote{{Dot: true}, {At: 1.5, Flag: true}},
		says:  []string{"ta-a", "ka"}},
	CellPause: {name: "", Beats: 1,
		Notes: []rnote{{Head: HeadRest}}},
	// the same sounds as ta-ka ta-ka with the third not struck, and
	// as ta-a-ka: a tie is another way to write a long tone
	CellTieTaka: {name: "ta-ka-a-ka", Beats: 2,
		Notes: []rnote{{}, {At: 0.5, Tie: true}, {At: 1}, {At: 1.5}},
		Beams: [][2]int{{0, 1}, {2, 3}}},
	CellTieTaa: {name: "ta-a-ka", Beats: 2,
		Notes: []rnote{{Tie: true}, {At: 1}, {At: 1.5}},
		Beams: [][2]int{{1, 2}}},
	CellTri: {name: "ta", Beats: 1, Triple: true,
		Notes: []rnote{{Dot: true}}},
	CellTakada: {name: "ta-ka-da", Beats: 1, Triple: true,
		Notes: []rnote{{}, {At: 1.0 / 3}, {At: 2.0 / 3}},
		Beams: [][2]int{{0, 2}}},
	CellTaDa: {name: "ta-da", Beats: 1, Triple: true,
		Notes: []rnote{{}, {At: 2.0 / 3, Flag: true}}},
	// the second half of the beat alone: the other hand has the first
	CellKa: {name: "ka", Beats: 1,
		Notes: []rnote{{Head: HeadRest8}, {At: 0.5, Flag: true}},
		says:  []string{"", "ka"}},
	// three even strokes over two beats of triple meter: with two
	// beats in the other hand, two against three
	CellHemi: {name: "ta-ta-ta", Beats: 2, Triple: true,
		Notes: []rnote{{}, {At: 2.0 / 3}, {At: 4.0 / 3}}},
}

// How the two hands of a stage go together.
const (
	HandsOne   = iota // one hand, one line
	HandsSame         // both strike the same
	handsTurns        // by turns: one on the beat, the other after it
	handsPulse        // one holds the beat, the other has the rhythm
	handsFree         // a rhythm each
	HandsCross        // two against three
)

// The two hands: each has a line of notes, a pad and a sound.
const (
	HandR = iota // the upper line; the only hand of a one-hand stage
	HandL
)

// Rstage is one kind of rhythm content: a card on Rytme's home.
type Rstage struct {
	Title, about string
	Cells        []int
	Bpm          float64
	Triple       bool
	Hands        int // handsOne, or how two hands go together
}

// RhythmStages in the order they are learned.
var RhythmStages = []Rstage{
	{"Ta og ta-ka", "Slaget og dei to halvdelane av det.",
		[]int{CellTa, CellTaka}, 80, false, HandsOne},
	{"Tredelt takt", "Slaget delt i tre: ta-ka-da.",
		[]int{CellTri, CellTakada, CellTaDa}, 72, true, HandsOne},
	{"Sekstendelar", "Slaget delt i fire: ti-ki-ti-ki.",
		[]int{CellTa, CellTaka, CellTiki, CellTaTiki, CellTikiTa},
		66, false, HandsOne},
	{"Lange notar", "Tonar som varer over fleire slag: ta-a.",
		[]int{CellTa, CellTaka, CellTaa, CellTaaKa}, 80, false,
		HandsOne},
	{"Pausar", "Slag der det er stilt.",
		[]int{CellTa, CellTaka, CellTaa, CellPause}, 80, false,
		HandsOne},
	{"Bindebogar", "To notar bundne saman til éin lang tone.",
		[]int{CellTa, CellTaka, CellTieTaka, CellTieTaa}, 80, false,
		HandsOne},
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
		[]int{CellTa, CellTaka}, 66, false, HandsSame},
	{"Annankvar", "Éi hand på slaget, hi midt imillom.",
		[]int{CellTa, CellKa}, 60, false, handsTurns},
	{"Puls og rytme", "Éi hand held slaget, hi slår rytmen.",
		[]int{CellTa, CellTaka}, 60, false, handsPulse},
	{"To rytmar", "Kvar hand sin eigen rytme.",
		[]int{CellTa, CellTaka, CellTaa}, 60, false, handsFree},
	{"To mot tre", "Tri slag i éi hand mot to i hi.",
		[]int{CellTri, CellHemi}, 56, true, HandsCross},
}

// The four steps of a stage, one lesson each. The notes are shown in
// all of them (Sak 143): the steps differ in what else helps.
const (
	stepHear      = iota // heard, then played in
	StepName             // heard, with the syllables over the notes
	StepReadNamed        // not heard: read, with the syllables
	StepRead             // read alone; the syllables when done
)

var rhythmSteps = [...]string{"Høyr og slå", "Med stavingar",
	"Les med stavingar", "Les og slå"}

// RhythmBeats is the length of a bar asked. Its strokes sound as a
// clap (clap.go), the beat as the click of a button.
const RhythmBeats = 4

// rhythmPrograms are the stages, each a program of the four steps.
func rhythmPrograms() []Program {
	var out []Program
	for i, st := range RhythmStages {
		p := Program{ID: fmt.Sprint("rytme-", i+1), Title: st.Title,
			About: st.about, Kind: KindRhythm, Stage: i}
		for _, step := range rhythmSteps {
			p.Lessons = append(p.Lessons, Lesson{Title: step,
				Choices: st.Cells, Questions: 8})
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
	gr := Group{Title: "Rytme", About: rhythmAbout, Kind: KindRhythm}
	for i, p := range programs {
		if p.Kind == KindRhythm {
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
		if RhythmStages[programs[p].Stage].Hands != HandsOne {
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

// MakeBar fills four beats with cells picked from among from. A bar
// never begins with silence, and a cell of two beats needs the room.
func MakeBar(from []int) []int {
	var bar []int
	for b := 0; b < RhythmBeats; {
		c := from[rand.Intn(len(from))]
		fits := b+Cells[c].Beats <= RhythmBeats
		if !fits || c == CellPause && b == 0 {
			c = from[0] // the stage's plain beat
		}
		bar = append(bar, c)
		b += Cells[c].Beats
	}
	return bar
}

// MakeBars makes a bar for each hand of stage st, as its hands go
// together; a one-hand stage has the right hand's only.
func MakeBars(st Rstage) (bars [2][]int) {
	one := MakeBar(st.Cells)
	plain := []int{st.Cells[0], st.Cells[0], st.Cells[0], st.Cells[0]}
	switch st.Hands {
	case HandsOne:
		bars[HandR] = one
	case HandsSame:
		bars[HandR], bars[HandL] = one, one
	case handsPulse:
		bars[HandR], bars[HandL] = one, plain
	case handsFree:
		bars[HandR], bars[HandL] = one, MakeBar(st.Cells)
	case handsTurns:
		// each beat: both on it, or one on it and the other after
		for b := 0; b < RhythmBeats; b++ {
			pair := [][2]int{{CellTa, CellTa}, {CellTa, CellKa},
				{CellKa, CellTa}}[rand.Intn(3)]
			bars[HandR] = append(bars[HandR], pair[HandR])
			bars[HandL] = append(bars[HandL], pair[HandL])
		}
	case HandsCross:
		// each half: three against two, or both on the two beats
		two := []int{CellTri, CellTri}
		for half := 0; half < 2; half++ {
			pair := [][2][]int{{{CellHemi}, two}, {two, {CellHemi}},
				{two, two}}[rand.Intn(3)]
			bars[HandR] = append(bars[HandR], pair[HandR]...)
			bars[HandL] = append(bars[HandL], pair[HandL]...)
		}
	}
	// either hand may have the harder line
	if st.Hands > HandsSame && rand.Intn(2) == 0 {
		bars[HandR], bars[HandL] = bars[HandL], bars[HandR]
	}
	return bars
}

// BarOnsets are the strokes of a bar, in beats from its start: its
// notes, but not rests and not the notes a tie holds on to.
func BarOnsets(bar []int) []float64 {
	var out []float64
	b := 0.0
	for _, c := range bar {
		tied := false
		for _, n := range Cells[c].Notes {
			if n.Head < HeadRest && !tied {
				out = append(out, b+n.At)
			}
			tied = n.Tie
		}
		b += float64(Cells[c].Beats)
	}
	return out
}

// BarDurs is how long each stroke of barOnsets lasts, in beats: to the
// next note or rest of its cell, or to the cell's end. A tie holds the
// stroke through the note it is tied to. A quarter before a rest is
// one beat; a half note is two.
func BarDurs(bar []int) []float64 {
	var out []float64
	for _, c := range bar {
		cl := Cells[c]
		for i, n := range cl.Notes {
			if n.Head >= HeadRest || i > 0 && cl.Notes[i-1].Tie {
				continue
			}
			next := i + 1
			if n.Tie {
				next++
			}
			end := float64(cl.Beats)
			if next < len(cl.Notes) {
				end = cl.Notes[next].At
			}
			out = append(out, end-n.At)
		}
	}
	return out
}

func SameBar(a, b []int) bool {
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
	At  float64
	Who string
}

// Weave is the two hands' strokes as the one rhythm they make.
func Weave(onsets [2][]float64) []stroke {
	var out []stroke
	i, j := 0, 0
	r, l := onsets[HandR], onsets[HandL]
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
