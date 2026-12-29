package game

// The golden table: where every part of a screen stands.
//
// The table is a list of numbers, x, y, width and height of each part, for
// a row of windows and phones, and for every screen on each. It is kept in
// testdata, one file for the Mac's layout and one for the phone's. This
// test works the numbers out again and compares. As with the golden trace
// (trace_test.go) it does not know what is right, only what has moved.
//
// It is here so the code that places things can be taken apart and moved
// (the package layout): however that code looks, the numbers stay. A
// difference then is a mistake in the move, so find out where it comes
// from. Write the table again only when a part was meant to stand
// elsewhere, and commit it with the change that moved it:
//
//	go test ./internal/game -run TestLayoutTable -update
//	go test -tags touch ./internal/game -run TestLayoutTable -update
//
// The table needs the fonts, to know how wide the words are, and so a
// window: TestMain makes it, as it does the trace.

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/notation"
	"gehoer/internal/scoreboard"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// tableHead opens the file, for whoever reads it first there.
const tableHead = `Where every part of each screen stands.
Written by layouttable_test.go, which tells how and when to write it again.

==== a window or a phone ====
-- a screen on it --
part  x y width height   (or the numbers the name says)

A part that stands where it stood on the screen before is left out.
`

// tableMade is the table TestMain made, and tableFault why it could not.
var tableMade, tableFault string

// tableFile is where the table of this build is kept.
func tableFile() string {
	if look.Touch {
		return "testdata/layout-touch.golden"
	}
	return "testdata/layout-mac.golden"
}

// TestLayoutTable compares the table with the golden file.
func TestLayoutTable(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the table needs a window: " + windowSkip)
	}
	if tableFault != "" {
		t.Fatal(tableFault)
	}
	if *updateGolden {
		err := os.WriteFile(tableFile(), []byte(tableMade), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(tableFile())
	if err != nil {
		t.Fatal(err)
	}
	if d := tableDiff(string(want), tableMade); d != "" {
		keepMade(t, tableFile(), tableMade)
		t.Errorf("parts stand elsewhere than %s says "+
			"(- the file, + now):\n%s", tableFile(), d)
	}
}

// tableDiff lists the lines that differ, each under the window and the
// screen it belongs to; at most twenty, as one part moved moves others.
func tableDiff(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	var out strings.Builder
	window, screen, n := "", "", 0
	for i := range max(len(w), len(g)) {
		var a, b string
		if i < len(w) {
			a = w[i]
		}
		if i < len(g) {
			b = g[i]
		}
		if strings.HasPrefix(a, "====") {
			window = a
		} else if strings.HasPrefix(a, "--") {
			screen = a
		}
		if sameLine(a, b) {
			continue
		}
		if n++; n > 20 {
			out.WriteString("and more\n")
			break
		}
		fmt.Fprintf(&out, "  %s %s\n- %s\n+ %s\n", window, screen, a, b)
	}
	return out.String()
}

// sameLine reports whether two lines of the table say the same. The last
// decimal may be one off: another processor rounds the last bit of a
// number otherwise, and that can tip it over.
func sameLine(a, b string) bool {
	if a == b {
		return true
	}
	x, y := strings.Fields(a), strings.Fields(b)
	if len(x) != len(y) {
		return false
	}
	for i := range x {
		if x[i] == y[i] {
			continue
		}
		p, e1 := strconv.ParseFloat(x[i], 64)
		q, e2 := strconv.ParseFloat(y[i], 64)
		if e1 != nil || e2 != nil || math.Abs(p-q) > 0.011 {
			return false
		}
	}
	return true
}

func TestSameLine(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"staff  1.00 2.00", "staff  1.00 2.00", true},
		{"staff  1.00 2.00", "staff  1.01 2.00", true},
		{"staff  1.00 2.00", "staff  1.02 2.00", false},
		{"staff  1.00 2.00", "piano  1.00 2.00", false},
		{"staff  1.00 2.00", "staff  1.00", false},
		{"staff  1.00", "", false},
	} {
		if got := sameLine(c.a, c.b); got != c.want {
			t.Errorf("%q and %q: %v", c.a, c.b, got)
		}
	}
}

// tableWindow is a window or a phone the table is made for: its size in
// pixels, the camera hole, and the radius of the screen's corners.
type tableWindow struct {
	windowShape
	corner float32
}

// tableWindows are the windows: on the Mac as it opens, a little wider,
// narrower than the canvas may be, and as wide as they come; and phones
// small and tall, held each way, and a tablet.
func tableWindows() []tableWindow {
	none := [4]float32{}
	if !look.Touch {
		return []tableWindow{
			{windowShape{"1200 x 800", 1200, 800, none}, 0},
			{windowShape{"1440 x 900", 1440, 900, none}, 0},
			{windowShape{"900 x 800", 900, 800, none}, 0},
			{windowShape{"2400 x 800", 2400, 800, none}, 0},
		}
	}
	return []tableWindow{
		{windowShape{"iPhone 8, upright", 750, 1334, none}, 0},
		{windowShape{"iPhone 8, lying", 1334, 750, none}, 0},
		{windowShape{"a tall phone, upright", 1080, 2392,
			[4]float32{519, 47, 562, 90}}, 100},
		{windowShape{"a tall phone, upside down", 1080, 2392,
			[4]float32{519, 2302, 562, 2345}}, 100},
		{windowShape{"a tall phone, lying, hole left", 2392, 1080,
			[4]float32{47, 519, 90, 562}}, 100},
		{windowShape{"a tall phone, lying, hole right", 2392, 1080,
			[4]float32{2302, 519, 2345, 562}}, 100},
		{windowShape{"a low browser", 375, 559, none}, 0},
		{windowShape{"a tablet, lying", 2048, 1536, none}, 0},
	}
}

// table writes the parts down.
type table struct {
	g    *Game
	out  strings.Builder
	last map[string]string // each part's line on the screen before
}

// rect writes down where a part stands.
func (tb *table) rect(part string, r rl.Rectangle) {
	tb.nums(part, r.X, r.Y, r.Width, r.Height)
}

// nums writes down a part's numbers.
func (tb *table) nums(part string, vs ...float32) {
	line := part + " "
	for _, v := range vs {
		line += fmt.Sprintf(" %.2f", v+0) // + 0: never -0.00
	}
	line = strings.ReplaceAll(line, " -0.00", " 0.00")
	if tb.last[part] != line {
		tb.last[part] = line
		tb.out.WriteString(line + "\n")
	}
}

// buttons writes down where a row of buttons stand, and their text size.
func (tb *table) buttons(part string, bs []control.Button) {
	for i, b := range bs {
		tb.rect(fmt.Sprintf("%s %d", part, i+1), b.Rect)
	}
	if len(bs) > 0 && bs[0].Size > 0 {
		tb.nums(part+", text size", bs[0].Size)
	}
}

// screen sets a screen up as set says and lets a frame go by, and writes
// down what every screen has and then what parts writes.
func (tb *table) screen(name string, set func(g *Game),
	parts func(tb *table)) {
	fmt.Fprintf(&tb.out, "-- %s --\n", name)
	g := tb.g
	rand.Seed(1) //nolint:staticcheck // as in trace_test.go
	g.Tongue = localization.Nynorsk
	g.Progress.Stars = 137
	// no lines made ready: choosing them takes throws of the same dice,
	// and the question would be another
	g.Progress.VoiceOff = true
	set(g)
	g.juice.Score, g.juice.shown = 1240, 1240
	g.band.Jump() // in its place at once
	if g.Screen == commons.ScreenExercise {
		g.syncChoiceButtons()
	}
	g.Tick()
	tb.header()
	parts(tb)
}

// makeTable makes the whole table. It needs a window, so TestMain runs it.
func makeTable() (made, fault string) {
	windows := tableWindows()
	now := windows[0]
	p := new(fakePlatform).Platform()
	p.WindowSize = func() (float32, float32) { return now.w, now.h }
	p.DrawScale = func() float32 { return 1 }
	p.Cutout = func() [4]float32 { return now.hole }
	p.ScreenCorner = func() float32 { return now.corner }
	g, done, fault := hiddenGame(p)
	defer done()
	if fault != "" {
		return "", fault
	}
	// Three of the fonts are licensed and not in the repository, so CI
	// has only those the game falls back on. The table is made with
	// them everywhere, or it would say one thing here and another there.
	g.TitleFont, g.DigitFont = g.TextFont, g.TextFont
	g.LogoFont = g.ButtonFont
	// a dial keeps the default it was first read with, and some are
	// worked out from the fonts
	clear(look.Dials)
	seconds, frame, today := look.Seconds, look.FrameSeconds, drill.Now
	defer func() {
		look.Seconds, look.FrameSeconds = seconds, frame
		drill.Now = today
	}()
	look.Seconds = func() float64 { return 100 }
	look.FrameSeconds = func() float32 { return 1.0 / 60 }
	noon := time.Date(2026, time.January, 5, 12, 0, 0, 0, time.UTC)
	drill.Now = func() time.Time { return noon }

	tb := &table{g: g}
	tb.out.WriteString(tableHead)
	for _, now = range windows {
		fmt.Fprintf(&tb.out, "\n==== %s ====\n", now.name)
		tb.last = map[string]string{}
		FitScreen()
		tb.newPlayer()
		tb.nums("canvas", look.ScreenWidth, look.ScreenHeight)
		tb.menus()
		tb.choices()
		tb.modes()
		tb.ownScreens()
		tb.boards()
		tb.statusRow()
	}
	return tb.out.String(), ""
}

// newPlayer gives the game to someone who has never played, so no window's
// part of the table hangs on what was played in the one before.
func (tb *table) newPlayer() {
	// a folder in the game's own, and so removed with it
	home, err := os.MkdirTemp(os.Getenv("HOME"), "player")
	if err != nil {
		panic(err)
	}
	os.Setenv("HOME", home)
	g := tb.g
	g.Progress, g.Cards = drill.LoadProgress(), drill.LoadCards()
	g.readAnswers()
}

// menus are home, the groups' homes, and the pages behind them.
func (tb *table) menus() {
	cards := func(tb *table) {
		tb.buttons("card", tb.g.homePage.Buttons())
		tb.rect("gear", tb.g.homePage.GearButton().Rect)
	}
	tb.screen("home", PreviewHome, cards)
	for i, group := range tb.g.Groups {
		tb.screen("home of "+group.Title, func(g *Game) {
			PreviewHome(g)
			g.HomeGroup = i
		}, cards)
	}
	tb.screen("home of Yting", func(g *Game) {
		PreviewHome(g)
		g.AtPerformance = true
	}, cards)
	tb.screen("lessons", PreviewProgram, func(tb *table) {
		tb.buttons("row", tb.g.lessonListPage.Buttons(tb.g.program))
	})
	none := func(*table) {}
	tb.screen("settings", PreviewSettings, none)
	tb.screen("rhythm",
		func(g *Game) { PreviewRhythm(g, 0, 0, false) }, none)
}

// kindNames are the kinds of question asked on the exercise screen.
var kindNames = map[drill.Kind]string{
	drill.KindInterval: "intervals",
	drill.KindChord:    "chords",
	drill.KindScale:    "scales",
	drill.KindDegree:   "degrees",
}

// choices are lessons with from two to twelve answers, of every kind, and
// the most of each in English too, as the words are of other lengths.
func (tb *table) choices() {
	for _, k := range []drill.Kind{drill.KindInterval, drill.KindChord,
		drill.KindScale, drill.KindDegree} {
		most := min(12, len(drill.FreePractice(k, false).Choices))
		for n := 2; n <= most; n++ {
			name := fmt.Sprintf("%d %s", n, kindNames[k])
			tb.screen(name, func(g *Game) {
				g.askAmong(k, n)
			}, (*table).exercise)
		}
		tb.screen(fmt.Sprintf("%d %s, English", most, kindNames[k]),
			func(g *Game) {
				g.Tongue = localization.English
				g.askAmong(k, most)
			}, (*table).exercise)
	}
}

// askAmong opens a lesson of kind k with its first n answers, and asks for
// the first of them from middle C.
func (g *Game) askAmong(k drill.Kind, n int) {
	for p, program := range g.Programs {
		if program.Kind != k || program.Circle || program.KeySigs ||
			program.ScaleSteps ||
			g.rhythmAt(p) || g.stepAt(p) {
			continue
		}
		g.startLesson(p, 0)
		break
	}
	g.q.lesson = drill.FreePractice(k, false)
	g.q.lesson.Questions = 10
	g.q.lesson.Choices = g.q.lesson.Choices[:n]
	g.q.enabled = make([]bool, n)
	for i := range g.q.enabled {
		g.q.enabled[i] = true
	}
	g.buttons = g.choiceButtons()
	g.askOn(0, gamut.MiddleC)
}

// modes are the exercise screen as it is in each way of playing.
func (tb *table) modes() {
	style := func(s drill.Style) func(g *Game) {
		return func(g *Game) {
			g.askAmong(drill.KindChord, 6)
			g.q.style = s
			g.askOn(3, gamut.MiddleC)
		}
	}
	for _, s := range []struct {
		name string
		set  func(g *Game)
	}{
		{"chords, downward", style(drill.StyleDown)},
		{"chords, together", style(drill.StyleTogether)},
		{"free practice", func(g *Game) { g.startLesson(-1, 0) }},
		{"listening", PreviewListen},
		{"answered right", PreviewLesson},
		{"answered wrong", PreviewFallingWrong},
		{"the game", PreviewGame},
		{"the game, answered wrong", PreviewGameWrong},
		{"review", func(g *Game) {
			PreviewRecord(g) // cards that are due
			PreviewReview(g)
		}},
		{"circle", func(g *Game) { PreviewCircle(g, false) }},
		{"circle, answered wrong",
			func(g *Game) { PreviewCircle(g, true) }},
		{"circle, read", PreviewCircleSigns},
	} {
		tb.screen(s.name, s.set, (*table).exercise)
	}
}

// exercise writes down the parts of the exercise screen.
func (tb *table) exercise() {
	g := tb.g
	if g.Screen != commons.ScreenExercise {
		panic("the scene is not on the exercise screen")
	}
	width, area := g.staffRoom()
	tb.nums("staff's length", width)
	staff := notation.PlaceStaff(width, g.staffIn(area))
	block := rl.NewRectangle(staff.X, notation.BlockTop, width,
		notation.BlockBottom-notation.BlockTop)
	tb.rect("staff's block", staff.ToCanvas(block))
	tb.nums("bottom line, clef", staff.Y, staff.ClefX)
	tb.rect("band", g.band.Canvas)
	tb.rect("piano", g.pianoRect())
	tb.buttons("answer", g.choiceButtons())
	replay, next, mode := g.controlButtons()
	tb.rect("replay", replay.Rect)
	tb.rect("next", next.Rect)
	tb.rect("mode", mode.Rect)
	x, y, w := g.flashSpot()
	tb.nums("flash", x, y, w)
	x, y = g.feedbackSpot()
	tb.nums("feedback", x, y)
	x, y = g.staffCentre()
	tb.nums("staff's middle", x, y)
	x, y = g.starCentre()
	tb.nums("star", x, y)
	at := g.titleMid()
	tb.nums("title's middle", at.X, at.Y)
	tb.rect("pencil", g.editButton().Rect)
	if g.q.circle() {
		tb.rect("circle", g.circleNow().Room)
	}
	tb.exerciseOwn()
}

// ownScreens are the exercises with a screen of their own.
func (tb *table) ownScreens() {
	tb.screen("tone ladder", func(g *Game) { PreviewStep(g, 0) },
		func(tb *table) {
			l := tb.g.ladderPage.Layout()
			tb.rect("half", l.Half.Rect)
			tb.rect("whole", l.Whole.Rect)
			tb.rect("replay", l.Replay.Rect)
			tb.rect("next", l.Next.Rect)
			tb.rect("answers' panel", l.Answers)
			tb.nums("dock's height", l.DockH)
			tb.nums("ladder, from and to", l.Top, l.Bottom)
		})
	tb.screen("signature",
		func(g *Game) { PreviewKeySig(g, 3, true, false) },
		func(tb *table) {
			l := tb.g.signaturePage.Layout()
			tb.rect("staff", l.Staff)
			tb.rect("circle", l.Circle.Room)
			_, y, _ := l.Circle.Middle()
			tb.nums("prompt", y)
			tb.rect("replay", l.Replay.Rect)
			tb.rect("next", l.Next.Rect)
			tb.nums("dock's height", l.DockH)
			tb.buttons("place", tb.g.signaturePage.Discs())
		})
	tb.screen("scale steps",
		func(g *Game) { PreviewScaleSteps(g, 1, 5, true, false) },
		func(tb *table) {
			l := tb.g.nextstepPage.Layout()
			tb.rect("staff", l.Staff)
			tb.rect("piano", l.PianoView)
			tb.rect("dock", l.Dock)
			tb.rect("replay", l.Replay.Rect)
			tb.rect("next", l.Next.Rect)
		})
}

// boards are what ends a run, and the Vekeprøve's answers.
func (tb *table) boards() {
	board := func(tb *table) {
		l := tb.g.board.Layout()
		tb.rect("board", l.Panel)
		tb.nums("score, numbers, balls, flash", l.ScoreY, l.StatsY,
			l.BallsY, l.FlashY)
		again, next, home := tb.g.board.LessonButtons()
		tb.rect("again", again.Rect)
		tb.rect("next lesson", next.Rect)
		tb.rect("home", home.Rect)
		big, small := scoreboard.EndButtons()
		tb.rect("large button", big.Rect)
		tb.rect("small button", small.Rect)
	}
	tb.screen("a lesson's end", PreviewResult, board)
	tb.screen("the game's end", func(g *Game) {
		PreviewGame(g)
		PreviewGameOver(g)
	}, func(tb *table) {
		board(tb)
		again, home := tb.g.board.GameButtons()
		tb.rect("the game's again", again.Rect)
		tb.rect("the game's home", home.Rect)
	})
	tb.screen("weekly test's end", PreviewWeeklyTestBoard,
		func(tb *table) {
			board(tb)
			tb.buttons("ball", tb.g.board.BallButtons())
		})
	tb.screen("weekly test's answers", PreviewWeeklyTestAnswers,
		func(tb *table) {
			tb.buttons("row", tb.g.board.AnswerRows())
		})
}
