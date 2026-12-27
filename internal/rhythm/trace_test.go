//go:debug randseednop=0

package rhythm

import (
	"cmp"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The golden trace of the rhythm page: it is played through on a clock of
// the test's own, a frame at a time, and all that sounds and changes is
// written down with its moment. The page may be written otherwise; it
// may not play otherwise. When it is meant to, make the file anew:
//
//	go test ./internal/rhythm -run TestTrace -update

const traceFile = "testdata/trace.golden"

var updateGolden = flag.Bool("update", false, "write the golden file anew")

// tracer plays the page: it is the frame round it, with the way back and
// the keys, and it has the finger and the clock.
type tracer struct {
	p    *Page
	out  strings.Builder
	now  float64
	zero float64 // when the scene began: the moments are told from it

	// what is pressed in the frame to come
	back bool
	keys []int32
	taps []control.Tap
	when float64 // when it was pressed; 0: at the frame
	step float64 // how long a frame is
	dev  *device // what the page sounds on
	felt int     // strokes felt and not heard

	was string // the page as last written down

	counted []bool  // the answers counted towards the day
	cheers  float64 // when what the game says and shows is over
}

func (tr *tracer) Counted(right bool) {
	tr.counted = append(tr.counted, right)
}

func (tr *tracer) Felt() { tr.felt++ }

func (tr *tracer) Ahead() float64 { return max(0, tr.cheers-tr.now) }

func (tr *tracer) BackPressed() bool { return tr.back }

func (tr *tracer) KeyHit(key int32) bool {
	return slices.Contains(tr.keys, key)
}

// note writes a line, with the moment, in milliseconds.
func (tr *tracer) note(format string, args ...any) {
	ms := math.Round((tr.now - tr.zero) * 1000)
	fmt.Fprintf(&tr.out, "%6.0f  %s\n", ms, fmt.Sprintf(format, args...))
}

// sounds writes down what has been heard since the frame before, each with
// its own moment.
func (tr *tracer) sounds() {
	slices.SortStableFunc(tr.dev.puts, func(a, b strike) int {
		return cmp.Compare(a.at, b.at)
	})
	now := tr.now
	for len(tr.dev.puts) > 0 {
		next := tr.dev.puts[0]
		tr.now = tr.dev.heardAt(next.at)
		if tr.now > now {
			break
		}
		tr.dev.puts = tr.dev.puts[1:]
		tr.heard(next.clip)
	}
	tr.now = now
}

// heard writes down a clip.
func (tr *tracer) heard(c *sound.Clip) {
	p := tr.p
	name := "?"
	switch c {
	case p.Beat:
		name = "click"
	case p.Downbeat:
		name = "heavy click"
	case p.Pop:
		name = "right"
	case p.Click:
		name = "wrong"
	case sound.Clap():
		name = "clap, right hand"
	case sound.Clave():
		name = "clave, left hand"
	}
	tr.note("%s", name)
}

// looks is what can be seen of the page, but for its clock.
func (tr *tracer) looks() string {
	p, r := tr.p, &tr.p.round
	if p.Screen != commons.ScreenRhythm {
		return fmt.Sprintf("left for screen %d", p.Screen)
	}
	state := [...]string{"plays", "waits", "done"}[r.state]
	s := fmt.Sprintf("%s: %.0f a minute, %d right of %d", state,
		60/r.beat, r.right, r.asked)
	if r.state == rhythmDone {
		s += fmt.Sprintf(", good %v, hit %v", r.good, r.hit)
	}
	if r.step == drill.StepCorrect {
		s += fmt.Sprintf(", changed %d, chosen %d", r.changed, r.chosen)
	}
	if r.replay {
		s += ", heard again"
	}
	if r.retried {
		s += ", asked for again"
	}
	return s
}

// frame lets a frame's time go, and the page run through it.
func (tr *tracer) frame() {
	tr.now += tr.step
	tr.sounds()
	for i := range tr.taps {
		tr.taps[i].When = tr.when
	}
	control.BeginFrame(func() []control.Tap { return tr.taps })
	next, right := tr.p.Update()
	if next {
		tr.note("asks for the next card, right %v", right)
	}
	if s := tr.looks(); s != tr.was {
		tr.note("%s", s)
		tr.was = s
	}
	tr.back, tr.keys, tr.taps, tr.when = false, nil, nil, 0
}

// until runs the page till ready, twenty seconds at most.
func (tr *tracer) until(ready func() bool) {
	for end := tr.now + 20; tr.now < end && !ready(); {
		tr.frame()
	}
	if !ready() {
		tr.note("waited in vain")
	}
}

// state runs the page till its question is in the state s.
func (tr *tracer) state(s int) {
	tr.until(func() bool { return tr.p.round.state == s })
}

// at runs the page till the moment t.
func (tr *tracer) at(t float64) {
	tr.until(func() bool { return tr.now >= t })
}

// tap puts a finger on the middle of b, and key hits a key; both for a
// frame.
func (tr *tracer) tap(b control.Button) {
	r := b.Rect
	tr.taps = append(tr.taps, control.Tap{
		At: rl.NewVector2(r.X+r.Width/2, r.Y+r.Height/2)})
	tr.frame()
}

func (tr *tracer) key(k int32) {
	tr.keys = append(tr.keys, k)
	tr.frame()
}

// strike strikes the bar in, each stroke late seconds after it is due by
// the click as it is heard, with the keys or with fingers on the pads. The
// page hears of a stroke in the frame after it. Strokes of both hands at
// one moment come in one frame. The last skip strokes are left out.
func (tr *tracer) strike(late float64, skip int, fingers bool) {
	p, r := tr.p, &tr.p.round
	tr.state(rhythmWaits)
	_, tap, _, _ := p.rhythmParts()
	pads, keys := p.rhythmPads(tap)
	var moments []float64
	for h := 0; h < r.hands(); h++ {
		moments = append(moments, r.onsets[h]...)
	}
	slices.Sort(moments)
	moments = slices.Compact(moments)
	for _, o := range moments[:len(moments)-skip] {
		moment := tr.dev.heardAt(r.starts+o*r.beat) + late
		tr.at(moment - tr.step)
		tr.when = moment
		for h := 0; h < r.hands(); h++ {
			if !slices.Contains(r.onsets[h], o) {
				continue
			}
			if !fingers {
				tr.keys = append(tr.keys, keys[h])
				continue
			}
			b := pads[h].Rect
			tr.taps = append(tr.taps, control.Tap{
				At: rl.NewVector2(b.X+b.Width/2,
					b.Y+b.Height/2)})
		}
		tr.frame()
	}
	tr.state(rhythmDone)
}

// begin opens a page for a scene, and writes its name.
func (tr *tracer) begin(name string) {
	fmt.Fprintf(&tr.out, "\n== %s\n", name)
	tr.now, tr.was = 100, ""
	tr.zero, tr.step = tr.now, 1.0/60
	// a Mac's speakers, more or less
	tr.dev = &device{piece: 0.01, delay: 0.03,
		now: func() float64 { return tr.now }}
	// the bars are drawn from the shared source, which the first line of
	// this file lets a test seed
	sound.Clap() // made once, with noise from the same source
	sound.Clave()
	rand.Seed(1) //nolint:staticcheck // see above
	p := &Page{State: &commons.State{}, Frame: tr,
		Beat: &sound.Clip{}, Downbeat: &sound.Clip{}}
	p.Track = tr.dev.track()
	p.Pop, p.Click = &sound.Clip{}, &sound.Clip{}
	p.Player = &sound.Player{}
	p.Tongue = localization.Nynorsk
	p.Progress = &drill.Progress{Best: map[string]int{}} // no path
	p.Cards = drill.LoadCards()
	p.Programs = drill.BuildPrograms()
	tr.p = p
}

// stage opens step of the rhythm stage called id, with two questions.
func (tr *tracer) stage(id string, step int, listen bool) {
	i := slices.IndexFunc(tr.p.Programs, func(q drill.Program) bool {
		return q.ID == "rhythm-"+id
	})
	tr.p.Start(i, step, listen)
	tr.p.round.total = 2
}

// parts are the buttons at the foot.
func (tr *tracer) parts() (again, next, slower, faster control.Button) {
	_, _, again, next = tr.p.rhythmParts()
	slower, faster, _ = tr.p.rhythmTempo()
	return again, next, slower, faster
}

// saved writes down what the scene left behind.
func (tr *tracer) saved() {
	fmt.Fprintf(&tr.out, "        best %v, tempi %v, %d cards\n",
		tr.p.Progress.Best, tr.p.Progress.RhythmBpm,
		len(tr.p.Cards.Cards))
}

// newTracer is a tracer whose clock is the page's, till t is over. No
// window is asked for.
func newTracer(t *testing.T) *tracer {
	t.Setenv("XDG_CONFIG_HOME", "")
	tr := &tracer{}
	seconds, button := look.Seconds, control.Click
	display := look.SetDisplay(look.Display{
		WindowSize: func() (float32, float32) {
			return look.ScreenWidth, look.ScreenHeight
		}})
	look.Seconds = func() float64 { return tr.now }
	control.Click = func() { tr.note("a button goes down") }
	control.DownAt = func(int32) float64 { return tr.when }
	t.Cleanup(func() {
		look.Seconds, control.Click = seconds, button
		control.DownAt = nil
		look.SetDisplay(display)
		control.BeginFrame(nil)
	})
	return tr
}

// TestTrace plays the scenes and compares them with the golden file.
func TestTrace(t *testing.T) {
	tr := newTracer(t)
	for _, play := range scenes {
		t.Setenv("HOME", t.TempDir()) // the cards' own file
		play(tr)
	}

	made := tr.out.String()
	if *updateGolden {
		err := os.MkdirAll(filepath.Dir(traceFile), 0o755)
		if err == nil {
			err = os.WriteFile(traceFile, []byte(made), 0o644)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(traceFile)
	if err != nil {
		t.Fatal(err)
	}
	was, now := strings.Split(string(want), "\n"), strings.Split(made, "\n")
	for i := range min(len(was), len(now)) {
		if was[i] != now[i] {
			t.Fatalf("line %d of %s was\n%s\nand is now\n%s", i+1,
				traceFile, was[i], now[i])
		}
	}
	if len(was) != len(now) {
		t.Errorf("%s has %d lines, and now there are %d",
			traceFile, len(was), len(now))
	}
}

// The three below play the page too. They stand after TestTrace, and so run
// after it: the claps are made when first heard, with luck drawn from the
// source that the trace's bars are drawn from.

// Each rhythm answered counts towards the day once, right or wrong. One
// heard again, one only listened to and one left unanswered do not.
func TestCounted(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the cards' own file
	tr := newTracer(t)
	check := func(what string, want ...bool) {
		t.Helper()
		if !slices.Equal(tr.counted, want) {
			t.Errorf("%s: counted %v, want %v", what, tr.counted,
				want)
		}
		tr.counted = nil
	}

	tr.begin("a lesson")
	tr.stage("halves", drill.StepHear, false)
	tr.strike(0.02, 0, false)
	check("a bar in time", true)
	again, _, _, _ := tr.parts()
	tr.tap(again)
	tr.state(rhythmDone)
	check("heard again")
	tr.key(rl.KeyEnter)
	tr.strike(0.02, 1, false)
	check("a stroke too few", false)

	tr.begin("listening")
	tr.stage("halves", drill.StepHear, true)
	tr.state(rhythmDone)
	tr.key(rl.KeyEnter)
	check("listened to")

	tr.begin("left unanswered")
	tr.stage("halves", drill.StepHear, false)
	tr.state(rhythmWaits)
	tr.at(tr.now + 5)
	tr.back = true
	tr.frame()
	check("left unanswered")

	tr.begin("a card")
	c := drill.RhythmCard{Task: drill.TaskEcho, Bars: [2][]int{
		{drill.CellTa, drill.CellTaka, drill.CellTa, drill.CellTa}}}
	tr.p.AskCard(drill.RhythmCardID(c), c)
	tr.strike(0.02, 0, false)
	check("a card", true)
	tr.key(rl.KeyEnter) // on to the next: the game counts its board
	check("the card, left behind")
}

// What the game says and shows of an answer, as that the day's goal is
// reached, is over before the next bar begins. The click goes on through
// it, and the bar begins on one of its beats.
func TestCheerFirst(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	tr := newTracer(t)
	tr.begin("the goal is reached")
	tr.stage("halves", drill.StepRead, false)
	tr.strike(0.02, 0, false)
	r := &tr.p.round
	was := r.origin
	tr.cheers = tr.now + 2
	tr.key(rl.KeyEnter)
	if r.at < tr.cheers || r.at > tr.cheers+r.beat {
		t.Errorf("the bar begins at %.2f, want the first beat from "+
			"%.2f", r.at, tr.cheers)
	}
	beats := (r.at - was) / r.beat
	if math.Abs(beats-math.Round(beats)) > 1e-6 {
		t.Errorf("the bar begins %.3f beats from the first click",
			beats)
	}
	// the clicks to come go on, one a beat, up to the bar
	n := 0
	for tr.p.now() < r.at {
		if len(tr.dev.puts) > 0 {
			n++
			tr.at(tr.dev.heardAt(tr.dev.puts[0].at))
		}
		tr.frame()
	}
	if want := (r.at - tr.cheers + 2) / r.beat; math.Abs(
		float64(n)-want) > 1.5 {
		t.Errorf("%d clicks before the bar, want %.1f", n, want)
	}
}

// Every rhythm lesson is reached: played through with every answer right,
// each opens the next. The other lessons are played in internal/game.
func TestLessonsReached(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the cards' own file
	tr := newTracer(t)
	tr.begin("every lesson")
	p := tr.p
	for i, program := range p.Programs {
		if program.Kind != drill.KindRhythm {
			continue
		}
		for n := range program.Lessons {
			if !p.LessonOpen(i, n) {
				t.Errorf("%s, lesson %d is locked, with the "+
					"one before it played", program.ID, n+1)
			}
			if n+1 == len(program.Lessons) {
				break // it opens none
			}
			p.Start(i, n, false)
			for range program.Lessons[n].Questions {
				tr.answerRight()
				tr.key(rl.KeyEnter)
			}
			if p.Screen != commons.ScreenProgram {
				t.Fatalf("%s, lesson %d has no end",
					program.ID, n+1)
			}
		}
	}
}

// answerRight answers the bar with every stroke on its time and held its
// length. No key can be held here, so the strokes are laid in the round.
func (tr *tracer) answerRight() {
	tr.state(rhythmWaits)
	r := &tr.p.round
	for h := range r.hands() {
		for i, on := range r.onsets[h] {
			at := r.at + on*r.beat
			r.taps[h] = append(r.taps[h], at)
			r.lifts[h] = append(r.lifts[h],
				at+r.durs[h][i]*r.beat)
		}
	}
	tr.p.judgeRhythm()
}

// scenes are the ways through the page: every step, one hand and two,
// keys and fingers, right and wrong, and every button at the foot.
var scenes = []func(tr *tracer){
	func(tr *tracer) {
		tr.begin("heard and struck back, a lesson through")
		tr.stage("halves", drill.StepHear, false)
		tr.strike(0.02, 0, false) // right
		tr.key(rl.KeyEnter)
		tr.strike(0.02, 1, false) // a stroke too few
		_, next, _, _ := tr.parts()
		tr.tap(next) // the end
		tr.saved()
	},
	func(tr *tracer) {
		tr.begin("read, two hands with fingers")
		tr.stage("together", drill.StepRead, false)
		tr.strike(0, 0, true)
		tr.key(rl.KeyKpEnter)
		tr.strike(0.3, 0, true) // late all through
		tr.back = true
		tr.frame()
		tr.saved()
	},
	func(tr *tracer) {
		tr.begin("two hands by turns, with keys")
		tr.stage("turns", drill.StepName, false)
		tr.strike(0, 0, false)
		tr.saved()
	},
	func(tr *tracer) {
		tr.begin("strokes too many")
		tr.stage("halves", drill.StepReadNamed, false)
		tr.state(rhythmWaits)
		for range 9 { // a bar has eight at most
			tr.key(rl.KeySpace)
		}
	},
	func(tr *tracer) {
		tr.begin("the wrong cell")
		tr.stage("halves", drill.StepCorrect, false)
		tr.state(rhythmWaits)
		tr.key(rl.KeyOne + int32(tr.p.round.changed)) // found
		tr.key(rl.KeyEnter)
		tr.state(rhythmWaits)
		cells := tr.p.cellButtons()
		other := (tr.p.round.changed + 1) % len(cells)
		tr.tap(cells[other])
		tr.saved()
	},
	func(tr *tracer) {
		tr.begin("tempo, and heard again")
		tr.stage("halves", drill.StepHear, false)
		again, next, slower, faster := tr.parts()
		tr.at(tr.now + 1)
		tr.tap(again)  // off while the bar sounds
		tr.tap(next)   // and so is this
		tr.tap(slower) // begins again
		tr.state(rhythmWaits)
		tr.tap(again) // asked for again
		tr.strike(0, 0, false)
		tr.tap(faster) // an answered bar stands
		tr.tap(again)  // heard again
		tr.state(rhythmDone)
		tr.key(rl.KeyEnter)
		tr.at(tr.now + 1)
		tr.saved()
	},
	func(tr *tracer) {
		tr.begin("only listened to")
		tr.stage("halves", drill.StepHear, true)
		tr.state(rhythmDone)
		tr.key(rl.KeyEnter)
		tr.state(rhythmDone)
		tr.back = true
		tr.frame()
		tr.saved()
	},
	func(tr *tracer) {
		tr.begin("free practice")
		tr.p.Start(-1, 0, false)
		tr.strike(0, 0, false)
		tr.key(rl.KeyEnter)
		tr.back = true
		tr.frame()
		tr.saved()
	},
	func(tr *tracer) {
		tr.begin("cards")
		card := drill.RhythmCard{Task: drill.TaskEcho,
			Bars: [2][]int{{drill.CellTa, drill.CellTaka,
				drill.CellTa, drill.CellTa}}}
		id := drill.RhythmCardID(card)
		for i, late := range []float64{0, 0.3} {
			kept := tr.p.AskCard(id, card)
			tr.note("card %d, the click goes on: %v", i+1, kept)
			tr.strike(late, 0, false)
			tr.key(rl.KeyEnter)
		}
		tr.saved()
	},
}
