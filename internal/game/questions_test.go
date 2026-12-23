package game

// The question table: what every question does, written down as text.
//
// For each way to be asked and each answer it may have, the table tells
// what is spelled, which tones sound, which answer counts as right, how
// a wrong one is compared, and what the buttons and the names say. It is
// a golden file, as the trace is (trace_test.go): it was written on a day
// when the game was right, and is there so that these rules can be moved
// from place to place in the code and stay the same.
//
// The trace follows a few questions through everything the player meets,
// praise and confetti too. This table goes through all the questions, and
// tells of their rules only. Nothing in it hangs on chance: a question is
// drawn until the one wanted comes. So a move that draws in another order
// changes the trace, and nothing here.
//
// When the test fails, read the difference: lines with - are gone, lines
// with + are new, each under the question it belongs to. If the player
// was meant to meet something new, write the file again and commit it
// with the change that caused it:
//
//	go test ./internal/game -run TestQuestions -update
//	go test -tags touch ./internal/game -run TestQuestions
//
// The keyboard is not tried: no test here can press a key of it.
//
// It needs a window and the sound, so TestMain makes it.

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/voice"
)

const questionsFile = "testdata/questions.golden"

// questionsHead opens the golden file, for whoever reads it first there.
const questionsHead = `What every question does, answer by answer.
Written by questions_test.go, which tells how and when to write it again.

Tones as they are spelled have the game's names, e4 or aiss4; those
that sound have the piano's, E4 or A#4. C4 is middle C. Times are in
seconds, and + joins tones that sound together.

  asked     the question: its answer, its root, its clef
  labels    the answer buttons, written when they change
  roots     the roots the question may stand on, written when they
            change; inversions: how many of the lowest tones go up an
            octave
  spelled   its tones, and their places on the staff; 0 is the bottom
            line
  sounds    what is heard: * its key is seen going down, v it lies
            under the octave of the key; open: from when an answer is
            taken
  right     the answers that count as right, of all the buttons
  piano     the answer each key gives, if any does
  then      after the right answer: what sounds, from its first tone,
            and the names shown with it
  bonus     the tone's name asked for, and the keys that are right
  again     what sounds when it is played again after that
  answered  a wrong answer: the button after the right one
  yours     the tones that answer would have been, and their places
  compare   a part of the comparison: when, its text, and its tones
  over      when it ends, and the names shown while it lasted
  shows     Lytt: a shape shown and not asked for
`

// questionsMade is the table TestMain made, and questionsFault why it
// could not.
var questionsMade, questionsFault string

// TestQuestions compares the table with the golden file.
func TestQuestions(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the questions need a window: " + windowSkip)
	}
	if questionsFault != "" {
		t.Fatal(questionsFault)
	}
	checkGolden(t, questionsFile, questionsMade)
}

// makeQuestions writes the table. It needs a window, so TestMain runs it.
func makeQuestions() (table, fault string) {
	tr, done, fault := openTracer()
	defer done()
	if fault != "" {
		return "", fault
	}
	// some thousand answers are given: saving each to the disk would
	// take two minutes
	tr.home = ""
	defer os.Setenv("HOME", os.Getenv("HOME"))
	tr.out.WriteString(questionsHead)
	for _, r := range append(moreWays(), kindRows()...) {
		tr.way(r)
	}
	tr.listened()
	return tr.out.String(), ""
}

// moreWays are ways to be asked that kindRows has not: there one of each
// kind is enough, here every direction and clef is wanted.
func moreWays() []kindRow {
	way := func(name string, start func(*tracer)) kindRow {
		return kindRow{name: name, start: start}
	}
	return []kindRow{
		way("interval, augmented and diminished",
			lesson("intervall", 20)),
		way("interval, down, F clef", lesson("bass", 6)),
		way("interval, together, F clef", lesson("bass", 7)),
		way("chord, down", turned(free(drill.KindChord, false),
			drill.StyleDown, false)),
		way("chord of four tones, inverted", lesson("akkordar", 15)),
		way("scale, together", turned(free(drill.KindScale, false),
			drill.StyleTogether, false)),
		way("card, interval down in the F clef", review(drill.Card{
			Kind: drill.KindInterval, Shape: drill.Min3,
			Style: drill.StyleDown, Bass: true}, drill.Maj3)),
		way("card, minor key on the circle", review(drill.Card{
			Kind: drill.KindDegree, Shape: 5, Circle: true}, 0, 1)),
		way("Spel, level 6, down in the F clef",
			turned(spel(5), drill.StyleDown, true)),
		way("Spel, level 6, together",
			turned(spel(5), drill.StyleTogether, false)),
	}
}

// turned starts as start does, and then sets the way the tones go: as the
// button for it does in free practice, and as Spel draws it. bass is the
// F clef, in Spel only.
func turned(start func(*tracer), s drill.Style, bass bool) func(*tracer) {
	return func(tr *tracer) {
		start(tr)
		tr.g.q.style, tr.g.q.blitz.Bass = s, bass
	}
}

// staged is a question wanted: the answer it has, and where it stands.
type staged struct {
	row                     kindRow
	choice, root, inversion int
}

// way writes down every question of one way to be asked.
func (tr *tracer) way(r kindRow) {
	tr.title(r.name)
	tr.begin(r)
	var labels, stands string // as written last
	for i := range tr.g.q.lesson.Choices {
		roots, inversions := tr.places(r, i)
		// another root for each answer, so all are seen in the table
		q := staged{r, i, roots[i%len(roots)],
			inversions[i%len(inversions)]}
		tr.stage(q)
		clef := "G"
		if tr.g.q.bass() {
			clef = "F"
		}
		fmt.Fprintf(&tr.out, "asked %s on %s, %s clef\n", tr.shape(i),
			tr.spelled(gamut.Tone{Diatonic: q.root}), clef)
		if now := tr.labels(); now != labels {
			labels = now
			tr.out.WriteString(labels)
		}
		if now := tr.stands(roots, inversions); now != stands {
			stands = now
			tr.out.WriteString(stands)
		}
		tr.questionAsked(q)
		tr.answeredRight(q)
		tr.answeredWrong(q)
	}
}

// begin starts the way anew, with nothing saved.
func (tr *tracer) begin(r kindRow) {
	tr.fresh()
	r.start(tr)
	tr.g.syncChoiceButtons() // as each frame does (Run)
}

// places are the roots and the inversions a question with this answer
// comes on: so many are drawn that each is met.
func (tr *tracer) places(r kindRow, choice int) (roots, inversions []int) {
	tr.begin(r)
	for range 250 {
		tr.g.ask(choice)
		q := &tr.g.q
		if !slices.Contains(roots, q.Root) {
			roots = append(roots, q.Root)
		}
		if !slices.Contains(inversions, q.Inversion) {
			inversions = append(inversions, q.Inversion)
		}
	}
	slices.Sort(roots)
	slices.Sort(inversions)
	return roots, inversions
}

// stage begins the way anew and asks until the question wanted comes.
func (tr *tracer) stage(q staged) {
	tr.begin(q.row)
	g := tr.g
	g.Voice.Hush() // the tones never wait for what was said before
	for range 10000 {
		g.ask(q.choice)
		if g.q.Root == q.root && g.q.Inversion == q.inversion {
			return
		}
	}
	panic(fmt.Sprintf("%s: answer %d never comes on root %d, inversion %d",
		tr.name, q.choice, q.root, q.inversion))
}

// restore puts the question staged back to when it had just sounded, so
// another answer can be given to it.
func (tr *tracer) restore(q staged) {
	g := tr.g
	if g.q.weeklyTest.Running {
		tr.stage(q) // an answer there asks the next at once
	}
	g.q.answered, g.q.chosen, g.q.bonus = false, -1, bonus{}
	g.q.unlockAt, g.q.Way = 0, nil
	g.comparison.stop()
	g.Timeline.Clear()
	g.Voice.Hush()
}

// labels are what the answer buttons say.
func (tr *tracer) labels() string {
	var out []string
	for _, b := range tr.g.buttons {
		out = append(out, b.Label)
	}
	return "  labels " + strings.Join(out, " | ") + "\n"
}

// stands tells where a question may stand.
func (tr *tracer) stands(roots, inversions []int) string {
	out := "  roots"
	for _, d := range roots {
		out += " " + tr.spelled(gamut.Tone{Diatonic: d})
	}
	if len(inversions) > 1 || inversions[0] != 0 {
		out += fmt.Sprint("; inversions ", inversions)
	}
	return out + "\n"
}

// questionAsked writes down the question before it is answered, and which
// answers would be right.
func (tr *tracer) questionAsked(q staged) {
	g := tr.g
	fmt.Fprintf(&tr.out, "  spelled %s\n", tr.notes(g.q.Tones))
	fmt.Fprintf(&tr.out, "  sounds %s; open %s\n",
		tr.tones(g.q.askedAt, math.Inf(1), g.q.askedAt),
		seconds(g.q.unlockAt-g.q.askedAt))
	var right []string
	for c := range g.q.lesson.Choices {
		tr.restore(q)
		if tr.countsRight(c) {
			right = append(right, tr.shape(c))
		}
	}
	fmt.Fprintf(&tr.out, "  right %s\n", strings.Join(right, ", "))
	var keys []string
	for p := range 12 {
		tr.restore(q)
		g.pianoTap(p, tr.now)
		if g.q.answered {
			keys = append(keys, keyName(p)+"="+tr.shape(g.q.chosen))
		}
	}
	if len(keys) > 0 {
		fmt.Fprintf(&tr.out, "  piano %s\n", strings.Join(keys, ", "))
	}
}

// countsRight answers the question, and reports whether that was counted
// as right.
func (tr *tracer) countsRight(choice int) bool {
	g := tr.g
	if t := &g.q.weeklyTest; t.Running {
		// it was begun anew just now, so this is its first answer
		g.answer(choice)
		return len(t.Right) == 1 && t.Right[0]
	}
	before := g.right
	g.answer(choice)
	return g.right == before+1
}

// answeredRight writes down what follows the right answer.
func (tr *tracer) answeredRight(q staged) {
	g := tr.g
	tr.restore(q)
	test := g.q.weeklyTest.Running
	g.answer(q.choice)
	if test {
		tr.out.WriteString("  then nothing is told\n")
		return
	}
	fmt.Fprintf(&tr.out, "  then %s%s\n", tr.fromFirst(), tr.names())
	if g.q.bonus.Open() {
		var keys []string
		for p := range 12 {
			if g.q.pianoRight(p, g.pianoRange()) {
				keys = append(keys, keyName(p))
			}
		}
		fmt.Fprintf(&tr.out, "  bonus %s, on %s\n",
			strings.Join(g.q.bonus.Names, " or "),
			strings.Join(keys, ", "))
	}
	g.Voice.Hush()
	g.Timeline.Clear()
	g.replayQuestion()
	fmt.Fprintf(&tr.out, "  again %s%s\n", tr.fromFirst(), tr.names())
}

// answeredWrong writes down what follows a wrong answer, the one after
// the right.
func (tr *tracer) answeredWrong(q staged) {
	g := tr.g
	tr.restore(q)
	wrong := (q.choice + 1) % len(g.q.lesson.Choices)
	test := g.q.weeklyTest.Running
	fmt.Fprintf(&tr.out, "answered %s\n  yours %s\n", tr.shape(wrong),
		tr.notes(g.q.shapeTones(wrong)))
	g.answer(wrong)
	switch {
	case test:
		tr.out.WriteString("  then nothing is told\n")
	case !g.comparison.playing():
		fmt.Fprintf(&tr.out, "  compare nothing; sounds %s\n",
			tr.fromFirst())
	default:
		tr.compared()
	}
}

// compared writes down the comparison, each part with its own tones.
func (tr *tracer) compared() {
	parts := tr.g.comparison.parts
	first := parts[0].At
	for i, s := range parts {
		end := math.Inf(1)
		if i+1 < len(parts) {
			end = parts[i+1].At
		}
		fmt.Fprintf(&tr.out, "  compare %s %q %s\n",
			seconds(s.At-first), partText(s),
			tr.tones(s.At, end, s.At))
	}
	fmt.Fprintf(&tr.out, "  over %s%s\n",
		seconds(tr.g.comparison.end-first), tr.names())
}

// listened writes down Lytt, where a lesson's shapes are shown in turn
// and nothing is asked. They begin on C, and stay there in the lessons
// chosen here.
func (tr *tracer) listened() {
	for _, l := range []struct {
		title, program string
		lesson         int
	}{
		{"Lytt, intervals", "intervall", 12},
		{"Lytt, intervals down", "intervall", 13},
		{"Lytt, chords together", "akkordar", 12},
		{"Lytt, scales", "skalaer", 8},
		{"Lytt, degrees", "tonetrinn", 5},
		{"Lytt, the circle", "kvintsirkel", 6},
	} {
		tr.title(l.title)
		tr.fresh()
		g := tr.g
		for range 1000 {
			g.startListen(tr.program(l.program), l.lesson)
			if g.q.Root == gamut.MiddleC {
				break
			}
		}
		for i := range g.q.lesson.Choices {
			if i > 0 {
				g.Voice.Hush()
				g.nextShape()
			}
			fmt.Fprintf(&tr.out, "shows %s: %s; sounds %s%s\n",
				tr.shape(g.q.Choice), tr.notes(g.q.Tones),
				tr.tones(g.q.askedAt, math.Inf(1), g.q.askedAt),
				tr.names())
		}
	}
}

// shape is an answer's name. A degree's own is that of its note in C,
// whatever the key, so its number stands there instead.
func (tr *tracer) shape(choice int) string {
	g := tr.g
	if g.q.kind == drill.KindDegree {
		return fmt.Sprintf("degree %d", g.q.lesson.Choices[choice]+1)
	}
	return g.q.shapeOf(choice).Name
}

// pos is a tone's place on the staff in the clef in use.
func (g *Game) pos(t gamut.Tone) int {
	return gamut.StaffPos(t.Diatonic + g.q.shift())
}

// notes are tones as they are spelled, and their places on the staff.
func (tr *tracer) notes(tones []gamut.Tone) string {
	var names, places []string
	for _, t := range tones {
		names = append(names, tr.spelled(t))
		places = append(places, fmt.Sprint(tr.g.pos(t)))
	}
	return strings.Join(names, " ") + " at " + strings.Join(places, " ")
}

// spelled is a tone's name in the game, and its octave.
func (tr *tracer) spelled(t gamut.Tone) string {
	return fmt.Sprintf("%s%d", tr.g.noteNames(t)[0], t.Diatonic/7)
}

// keyName is the name of a piano key, counted from a C.
func keyName(p int) string {
	name, _, _ := strings.Cut(toneName(60+p), "4/")
	return name
}

// tones are those queued to sound from one moment till another, their
// times counted from zero.
func (tr *tracer) tones(from, till, zero float64) string {
	const near = 0.001 // sums of times are never quite even
	var out []string
	last := math.Inf(-1)
	for _, e := range tr.g.Timeline.Events {
		if e.At < from-near || e.At > till-near {
			continue
		}
		name, _, _ := strings.Cut(toneName(e.Midi), "/")
		if e.Show {
			name += "*"
		}
		if e.Low {
			name += "v"
		}
		if e.At-last < near {
			out[len(out)-1] += "+" + name
			continue
		}
		out = append(out, seconds(e.At-zero)+" "+name)
		last = e.At
	}
	if len(out) == 0 {
		return "nothing"
	}
	return strings.Join(out, ", ")
}

// fromFirst are all the tones queued, counted from the first of them: how
// long the praise before them lasts is a matter of chance.
func (tr *tracer) fromFirst() string {
	if tr.g.Timeline.Empty() {
		return "nothing"
	}
	return tr.tones(0, math.Inf(1), tr.g.Timeline.Events[0].At)
}

// names lets the clock go to when all is heard, and gives the names shown
// at the tones' own moments. What is said in its turn, as praise is, is
// left out.
func (tr *tracer) names() string {
	var out []string
	tr.now += 60
	tr.g.Voice.Update(tr.now, func(text string, st voice.Style,
		_, _ float64) {
		if st.At > 0 {
			out = append(out, fmt.Sprintf("%q", text))
		}
	})
	if len(out) == 0 {
		return ""
	}
	return "; names " + strings.Join(out, " ")
}

// seconds writes a time with two decimals.
func seconds(t float64) string {
	if t = round3(t); t == 0 {
		t = 0 // never -0.00
	}
	return fmt.Sprintf("%.2f", t)
}
