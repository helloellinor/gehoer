//go:debug randseednop=0

package game

// The golden trace: what the player meets in each kind of question,
// written down as text.
//
// A trace is a log of what the game decided to do: which tones sound and
// when, what the buttons say, when an answer is taken, what is compared
// after a wrong one, and what is saved. A golden file is such a log kept
// in the repository, from a day when the game was right. This test plays
// the same questions again, writes a new log, and compares the two. It
// does not know what is correct, only what has changed. That is what is
// wanted while code is moved from place to place: the code may look
// quite different, and the file must stay the same.
//
// The questions come out alike each time because nothing is left to
// chance: the clock stands still until the test moves it, the draws are
// seeded before every question and every answer, the date is fixed, and
// each question starts with nothing saved.
//
// When the test fails, read the difference: lines with - are gone, lines
// with + are new. If the player was meant to meet something new, write
// the file again and commit it with the change that caused it:
//
//	go test ./internal/game -run TestTrace -update
//	go test -tags touch ./internal/game -run TestTrace
//
// Do not write it again to make a move of code pass. There a difference
// is the mistake this test is here to find. One kind is less than it
// looks: if only the wording of "say" lines and the times after them
// differ, a random number may be drawn earlier or later than before (the
// sparks and the voice draw from the same source). Find out that this is
// the reason before the file is written again.
//
// The trace needs a window and the sound device, so it is made in
// TestMain. The window is hidden and the sound muted. CI has no screen,
// so TestTrace skips in the plain run of all tests there; a step of its
// own then runs this package on a virtual screen, with and without the
// touch tag, and fails if TestTrace did not pass
// (.github/workflows/go.yml). It uses the same golden file.

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"hash/crc32"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/quiz"
	"gehoer/internal/run"
	"gehoer/internal/sound"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

var updateGolden = flag.Bool("update", false,
	"write the golden files of the tests that run anew")

const traceFile = "testdata/trace.golden"

// traceHead opens the golden file, for whoever reads it first there.
const traceHead = `What the player meets in each kind of question.
Written by trace_test.go, which tells how and when to write it again.

Times are in seconds: under "asked" from when the question is asked,
under "answered" from when the answer is given.

  note     a tone of the question on the staff; place 0 is the bottom line;
           name is the game's, tone the pitch (black keys as sharps)
           and its MIDI number: C4/60 is middle C
  button   an answer button, and the key that presses it; first-frame:
           what it says for one frame, where that is something else
  unlock   from when an answer is taken; early: one given just before
  sound    a tone to be played; shown: its key is seen going down;
           low: it lies under the octave of the key asked in
  compare  a part of the replay after a wrong answer, and its text
  say      words flashed, as they are spoken
  voice    a recording of the voice, by its file's name, whether or not
           its words are flashed; at is when it begins
  clip     a sound that is no tone and no voice: the knock of a wrong
           answer, the pop of the confetti
  bonus    the tone to name after a right answer, and until when
  next     when the next question may come by itself, once all is said
  record   the line saved in the log of answers
`

// traceMade is the trace TestMain made, and traceFault why it could not.
var traceMade, traceFault string

// TestTrace compares the trace with the golden file.
func TestTrace(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the trace needs a window: " + windowSkip)
	}
	if traceFault != "" {
		t.Fatal(traceFault)
	}
	checkGolden(t, traceFile, traceMade)
}

// keepMade writes what was made where a golden file says otherwise into the
// folder GOLDEN_MADE names, if any. CI sets it and keeps the folder: the
// tables are made without the licensed fonts, and CI has none.
func keepMade(t *testing.T, file, made string) {
	t.Helper()
	folder := os.Getenv("GOLDEN_MADE")
	if folder == "" {
		return
	}
	to := filepath.Join(folder, filepath.Base(file))
	if err := os.WriteFile(to, []byte(made), 0o644); err != nil {
		t.Error(err)
	}
}

// checkGolden compares what was made now with a golden file; with -update
// it writes the file first.
func checkGolden(t *testing.T, file, made string) {
	t.Helper()
	if *updateGolden {
		err := os.MkdirAll(filepath.Dir(file), 0o755)
		if err != nil {
			t.Fatal(err)
		}
		err = os.WriteFile(file, []byte(made), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if d := traceDiff(string(want), made); d != "" {
		keepMade(t, file, made)
		t.Errorf("the player meets something else than %s says "+
			"(- the file, + now):\n%s", file, d)
	}
}

// tracer plays questions on a clock of its own and writes down what the
// game does.
type tracer struct {
	g    *Game
	out  strings.Builder
	name string  // the title of the question now traced
	home string  // each question's saved files get a folder in it
	runs int     // how many folders are made
	now  float64 // the clock, in seconds
	zero float64 // the moment the times are written from
	// what the voice shows and what is heard besides the tones, since
	// it was last written down (takeHeard)
	heard strings.Builder
}

// makeTrace plays every question of the trace. It needs a window, so
// TestMain runs it.
func makeTrace() (trace, fault string) {
	home, err := os.MkdirTemp("", "trace")
	if err != nil {
		return "", err.Error()
	}
	defer os.RemoveAll(home)
	oldHome := os.Getenv("HOME")
	wd, _ := os.Getwd()
	os.Setenv("HOME", home) // a progress of its own
	defer os.Setenv("HOME", oldHome)
	os.Chdir("../..") // the assets lie at the project's root
	defer os.Chdir(wd)
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(1200, 800, "trace")
	defer rl.CloseWindow()
	FitScreen()
	g := New(new(fakePlatform).Platform())
	// never heard: the user may be playing on this Mac (Sak 269)
	if rl.SetMasterVolume(0); rl.GetMasterVolume() != 0 {
		return "", "the sound would be heard"
	}

	tr := &tracer{g: g, home: home}
	seconds, today, draw := look.Seconds, drill.Now, luckDraw
	defer func() {
		look.Seconds, drill.Now, luckDraw = seconds, today, draw
	}()
	look.Seconds = func() float64 { return tr.now }
	noon := time.Date(2026, time.January, 5, 12, 0, 0, 0, time.UTC)
	drill.Now = func() time.Time { return noon }
	luckDraw = func() float64 { return 0.5 } // no luck
	sound.Heard = tr.hear
	defer func() { sound.Heard = nil }()

	tr.out.WriteString(traceHead)
	tr.lessons()
	tr.reviews()
	tr.game()
	tr.weeklyTest()
	return tr.out.String(), ""
}

// lessons traces every kind of question, each in a lesson that asks it.
func (tr *tracer) lessons() {
	const first = -1 // the lesson's first question, as it is drawn
	for _, l := range []struct {
		title, program string
		lesson         int
		// second is the choice asked for in the lesson's second
		// question, or first. There the key has moved, and the
		// buttons must take their names from the new one.
		second int
	}{
		{"Interval, upward", "intervall", 12, first},
		{"Interval, downward", "intervall", 13, first},
		{"Interval, together", "intervall", 14, first},
		{"Interval, the notes shown", "intervall", 15, first},
		{"Interval, F clef", "bass", 5, first},
		{"Interval, silent reading", "intervall-stille", 3, first},
		{"Chord, broken", "akkordar", 0, first},
		{"Chord, together", "akkordar", 4, first},
		{"Chord, inverted", "akkordar", 14, first},
		{"Scale, upward", "skalaer", 3, first},
		{"Scale, downward", "skalaer", 9, first},
		{"Degree, the first question", "tonetrinn", 6, first},
		{"Degree 4, home downward", "tonetrinn", 6, 3},
		{"Degree 5, home upward", "tonetrinn", 6, 4},
		{"Circle, heard, a minor key", "kvintsirkel", 8, 1},
		{"Circle, read, a major key", "kvintsirkel", 7, 4},
	} {
		tr.question(l.title, func(g *Game) {
			g.startLesson(tr.program(l.program), l.lesson)
			if l.second != first {
				g.syncChoiceButtons()
				g.ask(l.second)
			}
		})
	}
}

// program is the index of the program with the given ID.
func (tr *tracer) program(id string) int {
	for i, p := range tr.g.Programs {
		if p.ID == id {
			return i
		}
	}
	panic("no program " + id)
}

// reviews traces a card of gjentaking in the F clef.
func (tr *tracer) reviews() {
	tr.question("Review card, F clef", func(g *Game) {
		// this week's Vekeprøve is taken: the cards come at once
		g.Progress.WeeklyTests = []drill.WeeklyTest{
			{Day: drill.Today()}}
		card := func(shape int) drill.Card {
			return drill.Card{Kind: drill.KindInterval,
				Shape: shape, Bass: true}
		}
		tr.know(card(drill.Maj3), card(drill.Perf4), card(drill.Octave))
		g.Cards.Introduce(card(drill.Perf5)) // the one due
		g.startReview()
	})
}

// know makes cards the player knows, none of them due.
func (tr *tracer) know(cards ...drill.Card) {
	for _, c := range cards {
		tr.g.Cards.Introduce(c)
		tr.g.Cards.Review(c.ID(), fsrs.Easy)
	}
}

// game traces Spel: its first question, a later level with more ways to
// ask, a new level, and a question left too long.
func (tr *tracer) game() {
	atLevel := func(level, asked int) func(g *Game) {
		return func(g *Game) {
			g.Progress.BestLevel = level + 1
			g.startBlitz()
			g.q.blitz.Level, g.asked = level, asked
			g.setBlitzLevel()
			tr.seed()
			g.newQuestion()
		}
	}
	tr.question("Spel, level 1", atLevel(0, 0))
	tr.question("Spel, level 6, downward", atLevel(5, 1))

	tr.title("Spel, up to level 2")
	tr.fresh()
	atLevel(0, 0)(tr.g)
	tr.g.q.blitz.Pips = run.PipsPerLevel - 1
	tr.out.WriteString(tr.asked())
	tr.answer(true)

	tr.title("Spel, out of time")
	tr.fresh()
	atLevel(0, 0)(tr.g)
	tr.out.WriteString(tr.asked())
	fmt.Fprintf(&tr.out, "deadline at=%s\n", tr.at(tr.g.q.deadline()))
	tr.wait(tr.g.q.deadline() + 0.1)
	tr.answered("nothing in time", func(g *Game) {
		g.timeMovesOn(tr.now)
	})
}

// weeklyTest traces a whole Vekeprøve, the second question wrong.
func (tr *tracer) weeklyTest() {
	tr.name = "Vekeprøve"
	tr.fresh()
	for _, s := range []int{drill.Maj3, drill.Perf5, drill.Octave} {
		tr.know(drill.Card{Kind: drill.KindInterval, Shape: s})
	}
	tr.seed()
	tr.g.startReview()
	n := len(tr.g.q.weeklyTest.Shapes)
	for i := range n {
		tr.title(fmt.Sprintf("Vekeprøve, question %d of %d", i+1, n))
		tr.out.WriteString(tr.asked())
		g, right := tr.g, i != 1
		choice := tr.think(right)
		label := g.buttons[choice].Label
		// the answer asks the next question at once: what sounds
		// after it is written there
		tr.seed()
		g.answer(choice)
		tr.zero = tr.now
		fmt.Fprintf(&tr.out, "\nanswered %s: %q\n%s",
			rightOrWrong(right), label, tr.record())
	}
	fmt.Fprintf(&tr.out, "result right=%d total=%d\n", tr.g.right,
		tr.g.total)
}

// question traces one question, answered right and answered wrong. start
// brings the game to it, twice; it must be the same question both times.
func (tr *tracer) question(title string, start func(g *Game)) {
	tr.title(title)
	var first string
	for _, right := range []bool{true, false} {
		tr.fresh()
		start(tr.g)
		asked := tr.asked()
		if right {
			first = asked
			tr.out.WriteString(asked)
		} else if asked != first {
			tr.out.WriteString("\nNOT THE SAME QUESTION AGAIN\n" +
				asked)
		}
		tr.answer(right)
	}
}

func (tr *tracer) title(title string) {
	tr.name = title
	fmt.Fprintf(&tr.out, "\n==== %s ====\n", title)
}

// fresh gives the game to a new player, whose clock stands at 100. With
// no folder for the saved files (home) nothing is saved: the game finds
// no HOME, and then keeps all in memory.
func (tr *tracer) fresh() {
	tr.runs++
	home := ""
	if tr.home != "" {
		home = filepath.Join(tr.home, fmt.Sprint(tr.runs))
		os.MkdirAll(home, 0o755)
	}
	os.Setenv("HOME", home)
	g := tr.g
	g.Voice.Hush()
	g.Player.Stop()
	g.Timeline.Clear()
	g.stage.Due = nil
	tr.heard.Reset()
	tr.now = 100
	tr.zero = tr.now
	g.Tongue = localization.Nynorsk
	g.Progress = drill.LoadProgress()
	g.Progress.RollDay() // the day's head start is given
	g.Progress.StreakLast = drill.Today()
	g.Cards = drill.LoadCards()
	g.readAnswers()
	// as when the game is just opened: no question yet, no buttons
	g.q.Question = quiz.Question{}
	g.buttons, g.buttonsCacheKey = nil, buttonsKey{}
	tr.seed()
}

// seed makes the draws from here on the same each time. The seed is made
// of the title, so the questions differ from each other, and a new one
// put in among them changes none of the rest.
func (tr *tracer) seed() {
	// a source of the test's own would need a hook in the game; so the
	// shared one is seeded, which the first line of this file allows
	seed := int64(crc32.ChecksumIEEE([]byte(tr.name)))
	rand.Seed(seed) //nolint:staticcheck // see above
	// the voice's lines are chosen as each question comes
	tr.g.Voice.Dice = rand.New(rand.NewSource(seed)).Intn
}

// asked writes down the question now on the screen.
func (tr *tracer) asked() string {
	g := tr.g
	// the frame the question comes in is drawn before the buttons are
	// laid out again
	var first []string
	for _, c := range g.buttons {
		first = append(first, c.Label)
	}
	g.syncChoiceButtons() // as each frame does (Run)
	tr.zero = tr.now
	var b strings.Builder
	clef := "G"
	if g.q.bass() {
		clef = "F"
	}
	style := [...]string{"up", "down", "together"}[g.q.style]
	fmt.Fprintf(&b, "asked clef=%s style=%s inversion=%d answer=%q\n",
		clef, style, g.q.Inversion, g.buttons[g.q.Choice].Label)
	for _, t := range g.q.Tones {
		accidental := t.Accidental
		if accidental == "" {
			accidental = "none"
		}
		fmt.Fprintf(&b, "note name=%s tone=%s place=%d accidental=%s\n",
			g.noteNames(t)[0], toneName(t.Midi), g.pos(t),
			accidental)
	}
	for i, c := range g.buttons {
		fmt.Fprintf(&b, "button label=%q key=%q", c.Label, c.Key)
		if first[i] != c.Label {
			fmt.Fprintf(&b, " first-frame=%q", first[i])
		}
		b.WriteString("\n")
	}
	// an answer just before the time must be refused
	early := "none, open at once"
	if g.q.unlockAt > tr.now {
		tr.now = g.q.unlockAt - 0.001
		g.answer(g.q.Choice)
		early = "refused"
		if g.q.answered {
			early = "TAKEN"
		}
		tr.now = tr.zero
	}
	fmt.Fprintf(&b, "unlock at=%s early=%q\n", tr.at(g.q.unlockAt), early)
	b.WriteString(tr.sounds())
	return b.String()
}

// think lets two and a half seconds go after the last tone, and gives
// the choice to answer with: the right one, or the one after it.
func (tr *tracer) think(right bool) (choice int) {
	g := tr.g
	// by the tones themselves, not by when the game says they are heard
	last := tr.now
	for _, e := range g.Timeline.Events {
		last = max(last, e.At)
	}
	tr.wait(last + 2.5)
	if right {
		return g.q.Choice
	}
	return (g.q.Choice + 1) % len(g.q.lesson.Choices)
}

// wait lets the clock run from the question until the time given, and
// writes down what is heard besides its tones. The tones are played,
// muted.
func (tr *tracer) wait(until float64) {
	for ; tr.now < until; tr.now += traceStep {
		tr.listen()
	}
	tr.now = until
	tr.g.soundSchedule()
	tr.out.WriteString(tr.takeHeard())
}

// answer answers the question right or wrong, and writes down what
// follows.
func (tr *tracer) answer(right bool) {
	choice := tr.think(right)
	tr.answered(fmt.Sprintf("%s: %q", rightOrWrong(right),
		tr.g.buttons[choice].Label),
		func(g *Game) { g.answer(choice) })
}

func rightOrWrong(right bool) string {
	if right {
		return "right"
	}
	return "wrong"
}

// answered writes down what follows when do ends the question.
func (tr *tracer) answered(how string, do func(g *Game)) {
	g := tr.g
	tr.seed()
	tr.zero = tr.now
	do(g)
	fmt.Fprintf(&tr.out, "\nanswered %s\n", how)
	if g.q.bonus.Open() {
		fmt.Fprintf(&tr.out, "bonus names=%q until=%s\n",
			g.q.bonus.Names, tr.at(g.q.bonus.Until))
	}
	next := "when asked for"
	if g.juice.advanceAt > 0 {
		next = tr.at(g.juice.advanceAt)
	}
	// what is said may bring tones with it (a new interval in Spel),
	// so the tones are written after it is all said
	said := tr.said()
	tr.out.WriteString(tr.sounds())
	for _, s := range g.comparison.parts {
		fmt.Fprintf(&tr.out, "compare at=%s text=%q\n", tr.at(s.At),
			partText(s))
	}
	if g.comparison.playing() {
		fmt.Fprintf(&tr.out, "compare at=%s text=(over)\n",
			tr.at(g.comparison.end))
	}
	tr.out.WriteString(said)
	fmt.Fprintf(&tr.out, "next at=%s\n%s", next, tr.record())
}

// sounds writes down the tones to be played.
func (tr *tracer) sounds() string {
	if tr.g.Timeline.Empty() {
		return "sound none\n"
	}
	var b strings.Builder
	for _, e := range tr.g.Timeline.Events {
		fmt.Fprintf(&b, "sound at=%s tone=%s shown=%t low=%t\n",
			tr.at(e.At), toneName(e.Midi), e.Show, e.Low)
	}
	return b.String()
}

// said lets the clock run till the voice has said all it has to say and
// the confetti has popped, and gives what was shown and heard.
func (tr *tracer) said() string {
	g := tr.g
	for i := 0; i < 6000 && (g.Voice.Busy(tr.now) ||
		len(g.Voice.Timed) > 0 || len(g.stage.Due) > 0); i++ {
		tr.listen()
		tr.now += traceStep
	}
	return tr.takeHeard()
}

// traceStep is how far the clock goes at a time, as from one frame to
// the next.
const traceStep = 0.01

// listen does what a frame does for the voice and the confetti's sounds.
// The words shown are written down here, and what is heard by hear.
func (tr *tracer) listen() {
	tr.g.Voice.Update(tr.now, func(text string, _ voice.Style,
		now, _ float64) {
		fmt.Fprintf(&tr.heard, "say at=%s text=%q\n", tr.at(now),
			text)
	})
	tr.g.stage.PlayDue(tr.now)
}

// hear writes down a clip as the game plays it (sound.Heard): the voice
// by its recording, so words spoken and not shown are here too.
func (tr *tracer) hear(c *sound.Clip) {
	at := tr.at(tr.now)
	if c.Path != "" {
		name := strings.TrimSuffix(filepath.Base(c.Path), ".mp3")
		fmt.Fprintf(&tr.heard, "voice at=%s file=%s\n", at, name)
		return
	}
	g, name := tr.g, "UNKNOWN"
	switch c {
	case g.Click:
		name = "knock"
	case g.Pop:
		name = "pop"
	case g.Twinkle:
		name = "twinkle"
	case thwockClip:
		name = "thwock"
	}
	fmt.Fprintf(&tr.heard, "clip at=%s name=%s\n", at, name)
}

// takeHeard gives what is written of the words shown and what was heard,
// and begins anew.
func (tr *tracer) takeHeard() string {
	defer tr.heard.Reset()
	return tr.heard.String()
}

// partText is a part of the comparison in words.
func partText(p quiz.Part) string {
	if p.Yours {
		return "du svara: " + p.Name
	}
	return "rett: " + p.Name
}

// record is the last line of the log of answers, as it was saved, with
// the names of what was asked and answered after it.
func (tr *tracer) record() string {
	data, err := os.ReadFile(tr.g.Cards.LogPath)
	if err != nil {
		return "record none\n"
	}
	lines := bytes.Split(bytes.TrimSpace(data), []byte("\n"))
	last := lines[len(lines)-1]
	var r drill.AnswerRecord
	if err := json.Unmarshal(last, &r); err != nil {
		return fmt.Sprintf("record UNREADABLE %s\n", last)
	}
	// the two builds share the golden file, and only this differs
	own := fmt.Sprintf(`"device":%q`, map[bool]string{
		false: "mac", true: "telefon"}[look.Touch])
	saved := strings.Replace(string(last), own,
		`"device":"(this build's)"`, 1)
	name := func(shape int) string {
		if shape == drill.NoAnswer {
			return "nothing"
		}
		if drill.Kind(r.Kind) == drill.KindDegree {
			// its own name is the note's in C, whatever the key
			return fmt.Sprintf("degree %d", shape+1)
		}
		return drill.Shapes[r.Kind][shape].Name
	}
	return fmt.Sprintf("record %s\n       asked=%q answered=%q\n", saved,
		name(r.Shape), name(r.Chosen))
}

// at writes a time, counted from zero.
func (tr *tracer) at(t float64) string {
	return fmt.Sprintf("%.3f", t-tr.zero)
}

// toneName is a tone's name and MIDI number: C4/60 is middle C.
func toneName(midi int) string {
	names := [...]string{"C", "C#", "D", "D#", "E", "F", "F#", "G",
		"G#", "A", "A#", "B"}
	return fmt.Sprintf("%s%d/%d", names[midi%12], midi/12-1, midi)
}

// traceDiff is how got differs from want, line by line: - for a line
// gone, + for a new one, each under the question it belongs to. It is ""
// when they are the same.
func traceDiff(want, got string) string {
	if want == got {
		return ""
	}
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	// same[i][j] is how many lines w[i:] and g[j:] have in common, in
	// the same order
	same := make([][]int, len(w)+1)
	for i := range same {
		same[i] = make([]int, len(g)+1)
	}
	for i := len(w) - 1; i >= 0; i-- {
		for j := len(g) - 1; j >= 0; j-- {
			if w[i] == g[j] {
				same[i][j] = same[i+1][j+1] + 1
			} else {
				same[i][j] = max(same[i+1][j], same[i][j+1])
			}
		}
	}
	var out strings.Builder
	var where [2]string // the question, and asked or answered
	differs := func(sign, line string) {
		for _, h := range where {
			if h != "" {
				out.WriteString("  " + h + "\n")
			}
		}
		where = [2]string{}
		out.WriteString(sign + " " + line + "\n")
	}
	for i, j := 0, 0; i < len(w) || j < len(g); {
		switch {
		case i < len(w) && j < len(g) && w[i] == g[j]:
			switch {
			case strings.HasPrefix(w[i], "===="):
				where = [2]string{w[i], ""}
			case strings.HasPrefix(w[i], "asked "),
				strings.HasPrefix(w[i], "answered "):
				where[1] = w[i]
			}
			i, j = i+1, j+1
		case j == len(g) || i < len(w) && same[i+1][j] >= same[i][j+1]:
			differs("-", w[i])
			i++
		default:
			differs("+", g[j])
			j++
		}
	}
	return out.String()
}
