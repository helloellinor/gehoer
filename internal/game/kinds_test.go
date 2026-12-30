package game

// What each kind of question does, in one table: how far apart its tones
// come, on which roots it may stand, what is shown and what is hidden.
//
// The game asks some twenty kinds of question on one screen, and tells
// them apart in many places («if g.kind == drill.KindDegree …»). Those
// places are to become one list of traits for each kind. This table is
// that list as the game has it today, measured from the outside: each
// row starts a question as the player does, and looks at what comes. A
// row that changes while code is moved is a mistake in the move.
//
// It needs a window and the sound, so TestMain makes it (kindsMade).

import (
	"fmt"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/rhythm"
	"gehoer/internal/run"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// kindFacts is what one kind of question does.
type kindFacts struct {
	Bass   bool // written in the F clef
	Circle bool // answered on the circle of fifths
	Signs  bool // of the circle: a key signature is read, not heard
	Silent bool // the notes are read, not heard
	Shown  bool // the notes stand on the staff before the answer
	Quiet  bool // nothing sounds before the answer

	Gap    float64 // seconds between two tones, one by one
	Length float64 // seconds from the first tone to the last
	Roots  int     // how many roots the same question may stand on

	FirstX  float32 // from the staff's end to the first note
	Spacing float32 // from one note to the next; 0 in one column
	Width   float32 // the staff's length

	// a piano of two octaves begins an octave under middle c, for the
	// bass of the cadence
	LowBass bool

	WordTone bool   // the name is said a word to a tone
	Whole    bool   // room is made for the name said whole
	Keys     string // the keys on the answer buttons, "-" for none

	// answered right:
	Bonus    bool // the bonus round asks for a tone's name
	KeyNames bool // and the piano's keys show theirs in it, to type
	After    int  // tones that sound after it; -1: it is not told
	WayHome  bool // the tones home are written on the staff

	Compared bool // answered wrong: the difference is played
}

// Buttons' keys that several kinds share.
const (
	keysIntervals = "V 2 2 V 3 3 4 T 5 V 6 6 V 7 7 8"
	keysEleven    = "1 2 3 4 5 6 7 8 9 0 -"
	keysSeven     = "1 2 3 4 5 6 7"
)

// apart is how far apart two tones stand, and columnX where tones struck at
// once do. On a phone, and by the circle, the words that flash stand under
// the staff, and both give way for them; on the Mac they stand at its left
// (layout's words.go).
var apart, columnX = func() (float32, float32) {
	if look.Touch {
		return 148, 366
	}
	return 130, 250
}()

// The base of each kind; a row says what is different in it.
var (
	anInterval = kindFacts{Gap: 0.55, Length: 0.55, Roots: 7,
		FirstX: 170, Spacing: apart, Width: 440, WordTone: true,
		Keys: keysIntervals, Bonus: true, KeyNames: !look.Touch,
		After: 2, Compared: true}
	aChord = kindFacts{Gap: 0.36, Length: 0.72, Roots: 6,
		FirstX: 170, Spacing: 92, Width: 446, Whole: true,
		Keys: "1 2", KeyNames: !look.Touch, Compared: true}
	aScale = kindFacts{Gap: 0.3, Length: 2.1, Roots: 5,
		FirstX: 170, Spacing: 64, Width: 682, Whole: true,
		Keys: "1 2 3 4", KeyNames: !look.Touch, Compared: true}
	aDegree = kindFacts{Gap: 0.55, Length: 3.4, Roots: 6,
		FirstX: 170, Spacing: apart, Width: 440, Whole: true,
		Keys: keysSeven, After: 4, WayHome: true, Compared: true,
		LowBass: true}
	aCircle = kindFacts{Circle: true, Gap: 0.55, Length: 6.25, Roots: 6,
		FirstX: 170, Spacing: 148, Width: 440, Whole: true,
		// the discs have no room for a key's name (placeCircle)
		Keys: "- - - - - -", After: 4, Compared: true, LowBass: true}
)

// but is f with something changed.
func (f kindFacts) but(change func(*kindFacts)) kindFacts {
	change(&f)
	return f
}

// together is f with its tones in one column, struck at once.
func together(f *kindFacts) {
	f.Gap, f.Length, f.FirstX, f.Spacing = 0, 0, columnX, 0
	f.Width, f.WordTone, f.Whole = 440, false, true
}

// chordTogether is together for a chord.
func chordTogether(f *kindFacts) {
	together(f)
	if !look.Touch {
		// in the middle of a staff as long as the longest, broken
		f.FirstX, f.Width = columnX+3, 446
	}
}

// long gives the notes' distance and the staff's length on the Mac, where
// the staff is as long as the lesson's longest question needs, answered
// wrong (stafflength.go). On a phone it has the question's own.
func long(spacing, width float32) func(f *kindFacts) {
	return func(f *kindFacts) {
		if !look.Touch {
			f.Spacing, f.Width = spacing, width
		}
	}
}

// kindRow is a way to be asked, and what is to come of it.
type kindRow struct {
	name string
	// start brings the game to the question
	start func(tr *tracer)
	// choice is the answer asked for then, -1 for the one that came
	choice int
	want   kindFacts
}

// lesson starts lesson n of the program id.
func lesson(id string, n int) func(tr *tracer) {
	return func(tr *tracer) { tr.g.startLesson(tr.program(id), n) }
}

// free starts free practice on the first page of its kind.
func free(k drill.Kind, circle bool) func(tr *tracer) {
	return func(tr *tracer) {
		g := tr.g
		for i, gr := range g.Groups {
			if gr.Kind == k && gr.Circle == circle {
				g.Group = i
				g.startLesson(-1, 0)
				return
			}
		}
		panic(fmt.Sprint("no page of kind ", k))
	}
}

// review starts gjentaking with one card due and the others known.
func review(due drill.Card, others ...int) func(tr *tracer) {
	return func(tr *tracer) {
		// this week's Vekeprøve is taken: the cards come at once
		tr.g.Progress.WeeklyTests = []drill.WeeklyTest{
			{Day: drill.Today()}}
		for _, s := range others {
			c := due
			c.Shape = s
			tr.know(c)
		}
		tr.g.Cards.Introduce(due)
		tr.g.startReview()
	}
}

// spel starts Spel at a level, counted from 0.
func spel(level int) func(tr *tracer) {
	return func(tr *tracer) {
		g := tr.g
		g.Progress.BestLevel = level + 1
		g.startBlitz()
		g.q.blitz.Level, g.asked = level, 0
		g.setBlitzLevel()
		g.newQuestion()
	}
}

// vekeprove starts the week's test of three intervals.
func vekeprove(tr *tracer) {
	for _, s := range []int{drill.Maj3, drill.Perf5, drill.Octave} {
		tr.know(drill.Card{Kind: drill.KindInterval, Shape: s})
	}
	tr.g.startReview()
}

// kindRows are all the ways. The answer asked for is the fifth, dur, or
// the fifth degree, where the lesson has it: they stand on every root.
func kindRows() []kindRow {
	const fifth = 6 // rein kvint among all twelve
	return []kindRow{
		{"interval, up", lesson("intervall", 12), fifth, anInterval},
		{"interval, down", lesson("intervall", 13), fifth, anInterval},
		{"interval, together", lesson("intervall", 14), fifth,
			anInterval.but(together)},
		// augmented and diminished sound as others do: their notes are
		// shown, so no tone is left to name, nor a difference to hear
		{"interval, written", lesson("intervall", 15), 1,
			anInterval.but(func(f *kindFacts) {
				f.Shown, f.Keys = true, "2 V 3 - -"
				f.Bonus, f.Compared = false, false
			})},
		{"interval, F clef", lesson("bass", 5), fifth,
			anInterval.but(func(f *kindFacts) { f.Bass = true })},
		{"interval, silent", lesson("intervall-stille", 3), fifth,
			anInterval.but(func(f *kindFacts) {
				f.Silent, f.Shown, f.Quiet = true, true, true
				f.Bonus = false
			})},
		{"interval, free", free(drill.KindInterval, false), fifth,
			anInterval},

		{"chord, broken", lesson("akkordar", 0), 0, aChord},
		{"chord, together", lesson("akkordar", 1), 0,
			aChord.but(chordTogether)},
		// its root is asked for: it is not the lowest tone
		{"chord, inverted", lesson("akkordar", 13), 0,
			aChord.but(chordTogether).but(func(f *kindFacts) {
				f.Bonus = true
			})},
		{"chord, dur or moll", lesson("tonekjonn-treklang", 1), 0,
			aChord},
		{"chord, free", free(drill.KindChord, false), 0,
			aChord.but(long(102.6, 580.4)).but(func(f *kindFacts) {
				f.Keys = keysEleven
			})},

		{"scale, up", lesson("skalaer", 3), 0,
			aScale.but(long(74.61, 766.88))},
		{"scale, down", lesson("skalaer", 9), 0,
			aScale.but(long(103.87, 1000.96)).but(
				func(f *kindFacts) { f.Keys = keysEleven })},
		{"scale, dur or moll", lesson("tonekjonn", 0), 0,
			aScale.but(long(74.61, 766.88)).but(
				func(f *kindFacts) { f.Keys = "1 2" })},
		{"scale, free", free(drill.KindScale, false), 0,
			aScale.but(long(103.87, 1000.96)).but(
				func(f *kindFacts) { f.Keys = keysEleven })},

		{"degree, in C", lesson("tonetrinn", 5), 4,
			aDegree.but(func(f *kindFacts) { f.Roots = 1 })},
		{"degree, the key moves", lesson("tonetrinn", 6), 4, aDegree},
		{"degree, free", free(drill.KindDegree, false), 4, aDegree},

		{"circle, heard", lesson("kvintsirkel", 8), 4, aCircle},
		{"circle, read", lesson("kvintsirkel", 7), 4,
			aCircle.but(func(f *kindFacts) {
				f.Signs, f.Quiet, f.Length = true, true, 0
			})},
		{"circle, free", free(drill.KindDegree, true), 4, aCircle},

		{"card, interval in the F clef", review(drill.Card{
			Kind: drill.KindInterval, Shape: drill.Perf5,
			Bass: true}, drill.Maj3, drill.Perf4, drill.Octave), 2,
			anInterval.but(func(f *kindFacts) {
				f.Bass, f.Keys = true, "3 4 5 8"
			})},
		{"card, chord together", review(drill.Card{
			Kind: drill.KindChord, Shape: 0,
			Style: drill.StyleTogether}, 1), 0,
			aChord.but(chordTogether)},
		{"card, degree", review(drill.Card{Kind: drill.KindDegree,
			Shape: 4}, 0, 2), 2,
			aDegree.but(func(f *kindFacts) { f.Keys = "1 3 5" })},
		// a card of the circle is heard, also one met by reading
		{"card, circle", review(drill.Card{Kind: drill.KindDegree,
			Shape: 4, Circle: true}, 3), 1,
			aCircle.but(func(f *kindFacts) { f.Keys = "- -" })},

		{"Spel, level 1", spel(0), 0,
			anInterval.but(func(f *kindFacts) { f.Keys = "5 8" })},
		// from level 2 a root may lie anywhere from two ledger lines
		// under the staff to two over it: more of them
		{"Spel, level 2", spel(1), 1,
			anInterval.but(func(f *kindFacts) {
				f.Keys, f.Roots = "3 5 8", 13
			})},
		// nothing is told before the end
		{"Vekeprøve", vekeprove, -1,
			anInterval.but(func(f *kindFacts) {
				f.Keys = "3 5 8"
				f.Bonus, f.Compared, f.After = false, false, -1
			})},
	}
}

// ask starts the row's question anew, with nothing saved.
func (r kindRow) ask(tr *tracer) {
	tr.name = r.name
	tr.fresh()
	r.start(tr)
	tr.g.syncChoiceButtons() // as each frame does (Run)
	if r.choice >= 0 {
		tr.g.ask(r.choice)
	}
}

// facts measures what the row's question does.
func (r kindRow) facts(tr *tracer) kindFacts {
	g := tr.g
	r.ask(tr)
	f := kindFacts{Bass: g.q.bass(), Circle: g.q.circle(),
		Signs: g.q.signatureRead(), Silent: g.q.silent(),
		Shown:  g.q.shown(),
		Quiet:  len(g.Timeline.Events) == 0,
		Length: round3(g.q.duration(g.q.Tones)),
		Width:  g.staffWidth()}

	notes := g.staffNow().Notes(0)
	f.FirstX, f.Spacing = notes[0].X, notes[1].X-notes[0].X
	// a length worked out from glyphs is never quite even
	f.Spacing, f.Width = round2(f.Spacing), round2(f.Width)

	f.LowBass = r.want.LowBass // a piano of one octave has no room
	if keys := g.pianoRange(); keys.Hi-keys.Lo > 12 {
		f.LowBass = keys.Lo == 48
	}

	var keys []string
	for _, b := range g.buttons {
		if b.Key == "" {
			b.Key = "-"
		}
		keys = append(keys, b.Key)
	}
	f.Keys = strings.Join(keys, " ")

	// two words on tones one by one: the name shown, and each word said
	const name = "rein kvint"
	g.Voice.CancelTimed()
	g.nameAsPlayed(name, g.q.Tones, tr.now+1, look.Ink, false)
	f.WordTone = len(g.Voice.Timed) == 3
	g.Voice.CancelTimed()
	f.Whole = g.sayLength(name) > 0

	f.Gap = g.q.traits.ToneGap // as the staff lights a degree's two
	if !g.q.traits.NoteNames { // and as the tones of a shape sound
		g.Timeline.Clear()
		g.q.queue(g.host(), tr.now)
		e := g.Timeline.Events
		f.Gap = round3(e[1].At - e[0].At)
	}

	roots := map[int]bool{}
	for range 400 { // enough to meet every one of thirteen
		g.ask(g.q.Choice)
		roots[g.q.Root] = true
	}
	f.Roots = len(roots)

	r.ask(tr)
	g.q.unlockAt = 0
	g.q.Way = nil      // a degree's own, from a row before
	g.Timeline.Clear() // the question has sounded
	g.answer(g.q.Choice)
	f.After = -1
	if g.q.answered {
		f.After = len(g.Timeline.Events)
	}
	f.Bonus = g.q.bonus.Open()
	f.WayHome = len(g.q.Way) > 0
	// as if the bonus round had begun, for the kinds that have none
	g.q.answered, g.q.bonus.State = true, run.BonusOpen
	f.KeyNames = g.keyNamesShown()

	r.ask(tr)
	g.q.unlockAt = 0
	g.answer((g.q.Choice + 1) % len(g.q.lesson.Choices))
	f.Compared = g.comparison.playing()
	return f
}

// round3 rounds to a thousandth: sums of times are never quite even.
func round3(v float64) float64 { return math.Round(v*1000) / 1000 }

// round2 rounds to a hundredth of a unit on the canvas.
func round2(v float32) float32 {
	return float32(math.Round(float64(v)*100) / 100)
}

// openTracer opens the game in a hidden window for a check that TestMain
// runs: the clock, the date and the luck are the check's own. Call done
// when it is over, also when there is a fault.
func openTracer() (tr *tracer, done func(), fault string) {
	g, closeGame, fault := hiddenGame(new(fakePlatform).Platform())
	if fault != "" {
		return nil, closeGame, fault
	}
	home, err := os.MkdirTemp("", "tracer")
	if err != nil {
		return nil, closeGame, err.Error()
	}
	FitScreen()
	tr = &tracer{g: g, home: home}
	seconds, today, draw := look.Seconds, drill.Now, luckDraw
	look.Seconds = func() float64 { return tr.now }
	noon := time.Date(2026, time.January, 5, 12, 0, 0, 0, time.UTC)
	drill.Now = func() time.Time { return noon }
	luckDraw = func() float64 { return 0.5 } // no luck
	return tr, func() {
		look.Seconds, drill.Now, luckDraw = seconds, today, draw
		os.RemoveAll(home)
		closeGame()
	}, ""
}

// kindsMade is what TestMain found wrong with the table, a line each.
var kindsMade []string

// makeKinds measures every row, and gives what differs from it. It needs
// a window, so TestMain runs it.
func makeKinds() (wrong []string) {
	tr, done, fault := openTracer()
	defer done()
	if fault != "" {
		return []string{fault}
	}
	for _, r := range kindRows() {
		got, want := reflect.ValueOf(r.facts(tr)),
			reflect.ValueOf(r.want)
		for i := range got.NumField() {
			a, b := got.Field(i).Interface(),
				want.Field(i).Interface()
			if a != b {
				wrong = append(wrong, fmt.Sprintf(
					"%s: %s is %v, want %v", r.name,
					got.Type().Field(i).Name, a, b))
			}
		}
	}
	wrong = append(wrong, replays(tr)...)
	wrong = append(wrong, rhythmAfterCircle(tr)...)
	wrong = append(wrong, rhythmCardCounted(tr)...)
	wrong = append(wrong, rhythmCounts(tr)...)
	return append(wrong, pencilPutOut(tr)...)
}

// oneRhythmCard leaves one card due, a rhythm: this week's Vekeprøve is
// taken, and no other card is there.
func oneRhythmCard(g *Game) {
	bar := []int{drill.CellTa, drill.CellTaka, drill.CellTaa}
	g.Progress.WeeklyTests = []drill.WeeklyTest{{Day: drill.Today()}}
	clear(g.Cards.Cards)
	g.Cards.IntroduceID(drill.RhythmCardID(drill.RhythmCard{
		Task: drill.TaskEcho, Bars: [2][]int{bar}}))
}

// rhythmCardCounted checks that a rhythm card is one of the answers the
// board at the end of gjentaking tells of: one card, right, is 1/1.
func rhythmCardCounted(tr *tracer) (wrong []string) {
	g := tr.g
	tr.name = "a rhythm card in gjentaking"
	tr.fresh()
	oneRhythmCard(g)
	g.startReview()
	g.rhythmCardDone(true)
	r := g.board.Result
	if g.Screen != commons.ScreenReviewDone || !g.board.Played() ||
		r.Right != 1 || r.Total != 1 {
		wrong = append(wrong, fmt.Sprintf(
			"%s: screen %v, a board %v, %d/%d right; want 1/1",
			tr.name, g.Screen, g.board.Played(), r.Right, r.Total))
	}
	return wrong
}

// heldKeys is what the rhythm page asks of the game round it, with a key
// that the test hits.
type heldKeys struct {
	rhythm.Frame
	key int32
}

func (f *heldKeys) KeyHit(k int32) bool { return k == f.key }

// rhythmCounts checks that rhythm counts towards the day: a card in
// gjentaking counts once, and a day of nothing but rhythm reaches the goal,
// is told so, and keeps the streak.
func rhythmCounts(tr *tracer) (wrong []string) {
	g := tr.g
	wrongf := func(format string, args ...any) {
		wrong = append(wrong,
			tr.name+": "+fmt.Sprintf(format, args...))
	}
	keys := &heldKeys{Frame: g.rhythmPage.Frame}
	g.rhythmPage.Frame = keys
	// the clock is the test's own, and no mixer keeps to it
	track := g.rhythmPage.Track
	g.rhythmPage.Track = nil
	defer func() {
		g.rhythmPage.Frame, g.rhythmPage.Track = keys.Frame, track
	}()
	hit := func(key int32) {
		keys.key = key
		g.updateRhythm()
		keys.key = 0
	}
	card := drill.RhythmCard{Task: drill.TaskRead, Bars: [2][]int{
		{drill.CellTa, drill.CellTaka, drill.CellTa, drill.CellTa}}}
	id := drill.RhythmCardID(card)
	beat := 60 / drill.RhythmStages[0].Bpm
	// ask has start ask the card, and reads and strikes it in time: its
	// bar begins when the click, begun 0.4 seconds after it was asked,
	// has counted one in
	ask := func(start func()) {
		// nothing is left of what was said and shown before
		g.Voice.Hush()
		g.stage.Clear()
		tr.now += 10
		g.Screen = commons.ScreenHome
		start()
		begins := tr.now + 0.4 + drill.RhythmBeats*beat
		tr.now = begins - 0.1
		hit(0)
		for _, onset := range drill.BarOnsets(card.Bars[0]) {
			tr.now = begins + onset*beat
			hit(rl.KeySpace)
		}
		tr.now = begins + 6*beat
		hit(0) // judged
	}

	tr.name = "a rhythm card counts"
	tr.fresh()
	g.Progress.WeeklyTests = []drill.WeeklyTest{{Day: drill.Today()}}
	clear(g.Cards.Cards)
	g.Cards.IntroduceID(id)
	ask(g.startReview)
	hit(rl.KeyEnter)
	if g.Screen != commons.ScreenReviewDone || g.right != 1 {
		wrongf("screen %v, %d right; want the board, and 1", g.Screen,
			g.right)
	}
	if got := g.Progress.GoalDone - drill.HeadStart; got != 1 {
		wrongf("counted %d times, want once", got)
	}

	tr.name = "a day of rhythm"
	tr.fresh()
	p := g.Progress
	p.StreakDays = 4
	p.StreakLast = drill.Now().AddDate(0, 0, -1).Format(time.DateOnly)
	g.Cards.IntroduceID(id)
	for range dailyGoal - drill.HeadStart {
		ask(func() { g.askRhythmCard(id, card) })
	}
	if p.GoalDone != dailyGoal || p.StreakDays != 5 ||
		p.StreakLast != drill.Today() {
		wrongf("%d of %d done, %d days, last on %s; want the goal, "+
			"and 5 days with today", p.GoalDone, dailyGoal,
			p.StreakDays, p.StreakLast)
	}
	said := spokenLines(g, tr.now)
	if len(said) != 1 || !shownOf(g, "Dagens mål!")[said[0].key] {
		wrongf("said %v, want that the day's goal is reached", said)
	}
	g.Voice.Hush()
	return wrong
}

// pencilPutOut checks that the pencil lit in free practice, where a press
// on an answer switches it on or off, is out in whatever is begun next.
// Left lit, no press there would answer anything.
func pencilPutOut(tr *tracer) (wrong []string) {
	g := tr.g
	for _, r := range []struct {
		name string
		open func()
	}{
		{"Spel", g.startBlitz},
		{"gjentaking", func() {
			oneRhythmCard(g)
			g.startReview()
		}},
		{"a lesson", func() { lesson("kvintsirkel", 0)(tr) }},
	} {
		tr.name = r.name + " after the pencil"
		tr.fresh()
		g.startLesson(-1, 0)
		g.editing = true
		r.open()
		if g.editing {
			wrong = append(wrong, tr.name+
				": still lit, so no press answers")
		}
	}
	return wrong
}

// rhythmAfterCircle checks that rhythm opened after a lesson on the
// circle of fifths leaves the circle behind: as a lesson, and as the
// first card of gjentaking. Otherwise circle() would go on answering for
// the question before, on a screen that has no circle.
func rhythmAfterCircle(tr *tracer) (wrong []string) {
	g := tr.g
	openLesson := func() {
		for p := range g.Programs {
			if g.rhythmAt(p) {
				g.startLesson(p, 0)
				return
			}
		}
	}
	openCard := func() {
		oneRhythmCard(g)
		g.startReview()
	}
	for _, r := range []struct {
		name string
		open func()
	}{
		{"rhythm lesson after the circle", openLesson},
		{"rhythm card after the circle", openCard},
	} {
		tr.name = r.name
		tr.fresh()
		lesson("kvintsirkel", 8)(tr)
		if !g.q.circle() {
			wrong = append(wrong, r.name+": the circle never came")
		}
		r.open()
		if g.Screen != commons.ScreenRhythm || g.q.circle() {
			wrong = append(wrong, fmt.Sprintf(
				"%s: screen %v, circle %v", r.name, g.Screen,
				g.q.circle()))
		}
	}
	return wrong
}

// replays checks when «Spel om att» is open, and that it counts. What is
// read has not sounded before the answer: there is nothing to play again,
// and asking for it is no replay, for a replay makes a right answer Hard.
// After the answer it sounds as often as asked, and never counts.
func replays(tr *tracer) (wrong []string) {
	wrongf := func(format string, args ...any) {
		wrong = append(wrong, tr.name+", replayed: "+
			fmt.Sprintf(format, args...))
	}
	for _, r := range []struct {
		name  string
		start func(tr *tracer)
		want  int // how often it counts before the answer, asked once
	}{
		{"interval, heard", lesson("intervall", 12), 1},
		{"circle, heard", lesson("kvintsirkel", 8), 1},
		{"interval, silent", lesson("intervall-stille", 3), 0},
		{"circle, read", lesson("kvintsirkel", 7), 0},
	} {
		kindRow{r.name, r.start, -1, kindFacts{}}.ask(tr)
		g := tr.g
		open := g.q.mayReplay()
		g.replayQuestion()
		if open != (r.want == 1) || g.q.replays != r.want {
			wrongf("open %v, counts %d, want %d", open, g.q.replays,
				r.want)
		}
		g.q.unlockAt = 0
		g.answer(g.q.Choice)
		g.Timeline.Clear()
		g.replayQuestion()
		if len(g.Timeline.Events) == 0 || g.q.replays != r.want {
			wrongf("once answered, it plays %d tones, counts %d",
				len(g.Timeline.Events), g.q.replays)
		}
	}
	return wrong
}

// Every kind of question does as the table says.
func TestKinds(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the kinds need a window: " + windowSkip)
	}
	for _, w := range kindsMade {
		t.Error(w)
	}
}
