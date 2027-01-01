package game

// A measuring run of Blits (Sak 199, 200): every frame's time, and
// the slow ones named with what stood on the screen. Run with
// go test -run TestBlitzFrames -v ./game

import (
	"fmt"
	"gehoer/internal/commons"
	"gehoer/internal/look"
	"os"
	"runtime"
	"runtime/pprof"
	"testing"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// raylib wants the main thread: the run is made in TestMain
func init() { runtime.LockOSThread() }

type logger struct{}

func (logger) Logf(f string, a ...any) { fmt.Printf(f+"\n", a...) }

func TestMain(m *testing.M) {
	// the tests keep their saved files under a HOME of their own; on
	// Linux the files follow XDG_CONFIG_HOME first, where it is set,
	// and the tests would share the player's own (CI sets it)
	os.Unsetenv("XDG_CONFIG_HOME")
	// New needs the submodules' files; without them it panics
	missing := missingSubmodule("../..")
	if missing != "" {
		missing += " is missing; run git submodule update --init"
	}
	if os.Getenv("CI") == "" && look.DisplayAsleep() {
		fmt.Println("FAIL:", look.ErrDisplayAsleep)
		os.Exit(1)
	}
	if os.Getenv("BLITZ_FRAMES") != "" {
		if missing != "" {
			fmt.Println("FAIL blitzFrames:", missing)
			os.Exit(1)
		}
		os.Chdir("../..") // the assets lie at the project's root
		blitzFrames(logger{})
		return
	}
	if folder := os.Getenv("OVERLAPS"); folder != "" && missing == "" {
		// every window and language, with pictures (overlaps_test.go)
		for _, f := range allOverlaps(folder) {
			fmt.Println(f)
		}
		return
	}
	if os.Getenv("SCORETRACE") != "" && missing == "" {
		for _, f := range watchScore() {
			fmt.Println(f)
		}
		return
	}
	// the checks that need a window, on the main thread; not where CI
	// is set, which has no screen. A step of its own there empties CI
	// and runs them on a virtual one (.github/workflows/go.yml).
	switch {
	case os.Getenv("CI") != "":
		windowSkip = "CI is set; there the step «Test with a " +
			"window» runs this on a virtual screen"
	case missing != "":
		windowSkip = missing
	default:
		// first: a shape once made is kept for the checks after it
		if e := shapesMadeEarly(); e != "" {
			fmt.Println("FAIL shapesMadeEarly:", e)
			os.Exit(1)
		}
		// early too: a picture once painted is kept
		homeAheadFault = homeAhead() // for TestHomePaintedAhead
		if e := countedOffTheQuestion(); e != "" {
			fmt.Println("FAIL countedOffTheQuestion:", e)
			os.Exit(1)
		}
		if e := lastLifeTaught(); e != "" {
			fmt.Println("FAIL lastLifeTaught:", e)
			os.Exit(1)
		}
		if e := weeklyTestTaken(); e != "" {
			fmt.Println("FAIL weeklyTestTaken:", e)
			os.Exit(1)
		}
		if e := comesBackInOrder(); e != "" {
			fmt.Println("FAIL comesBackInOrder:", e)
			os.Exit(1)
		}
		if e := drawingOnlyDraws(); e != "" {
			fmt.Println("FAIL drawingOnlyDraws:", e)
			os.Exit(1)
		}
		if e := layoutFollowsWindow(); e != "" {
			fmt.Println("FAIL layoutFollowsWindow:", e)
			os.Exit(1)
		}
		if e := quickTapsAnswer(); e != "" {
			fmt.Println("FAIL quickTapsAnswer:", e)
			os.Exit(1)
		}
		if e := heldKeyStaysSilent(); e != "" {
			fmt.Println("FAIL heldKeyStaysSilent:", e)
			os.Exit(1)
		}
		if e := layoutToolMovesParts(); e != "" {
			fmt.Println("FAIL layoutToolMovesParts:", e)
			os.Exit(1)
		}
		playsWithoutServerOrExit()
		tableMade, tableFault = makeTable() // for TestLayoutTable
		// for TestTrace and TestLinesAreReady
		listenUnready("trace", func() {
			traceMade, traceFault = makeTrace()
		})
		kindsMade = makeKinds()       // for TestKinds
		ownPagesMade = makeOwnPages() // for TestOwnPages
		// for TestRulesInGame and TestLinesAreReady
		listenUnready("rules", func() { rulesMade = makeRules() })
		keyNamesMade = makeKeyNames() // for TestKeyNames
		frenchScreensMade = makeFrenchScreens()
		kindPinsMade = makeKindPins()       // for TestKindPins
		compareGlowMade = makeCompareGlow() // for TestCompareGlow
		takeTurnsMade = makeTakeTurns()     // for TestTakeTurns
		answerNamesMade = makeAnswerNames() // for TestAnswerNames
		// for TestQuestions
		questionsMade, questionsFault = makeQuestions()
		pagePairsMade = makePagePairs()   // for TestPagePairs
		lessonWaysMade = makeLessonWays() // for TestLessonWays
		// for TestLessonsReached
		lessonsReachedMade = makeLessonsReached()
		wordStylesMade = makeWordStyles()   // for TestWordStyles
		burntPixelsMade = makeBurntPixels() // for TestBurntPixels
		woodWordsMade = makeWoodWords()     // for TestWoodWords
		steadyStaffMade = makeSteadyStaff() // for TestSteadyStaff
		steadyScoreMade = watchScore()      // for TestSteadyScore
		overlapsMade = someOverlaps()       // for TestOverlaps
	}
	os.Exit(m.Run())
}

func blitzFrames(t logger) {
	home, _ := os.MkdirTemp("", "blitzmaal")
	defer os.RemoveAll(home)
	os.Setenv("HOME", home)
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(1200, 800, "blitzmaal")
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)
	FitScreen()
	g := New(new(fakePlatform).Platform())
	// silent: after New, which opens the sound (a volume set before
	// is lost); if it did not take, stop before a tone sounds
	rl.SetMasterVolume(0)
	if rl.GetMasterVolume() != 0 {
		fmt.Println("FAIL blitzFrames: the sound is not muted")
		os.Exit(1)
	}
	g.startBlitz()
	answered := 0
	for f := 0; f < 1800; f++ { // some 30 seconds
		t0 := time.Now()
		FitScreen()
		var tb, tp time.Duration
		if g.Screen == commons.ScreenExercise {
			a := time.Now()
			g.buttons = g.choiceButtons()
			tb = time.Since(a)
			a = time.Now()
			g.renderPiano()
			tp = time.Since(a)
		}
		if tb+tp > 40*time.Millisecond {
			t.Logf("  buttons %v, piano %v", tb, tp)
		}
		if p := os.Getenv("BLITZPROF"); p != "" && f == 20 {
			pf, _ := os.Create(p)
			pprof.StartCPUProfile(pf)
		}
		if os.Getenv("BLITZPROF") != "" && f == 80 {
			pprof.StopCPUProfile()
		}
		t1 := time.Now()
		g.Update()
		t2 := time.Now()
		g.Draw()
		ms := time.Since(t0).Milliseconds()
		if ms > 40 {
			lay := t1.Sub(t0).Milliseconds()
			upd := t2.Sub(t1).Milliseconds()
			drw := time.Since(t2).Milliseconds()
			t.Logf("frame %d: %d ms (lay %d, update %d, draw %d),"+
				" answered %v, sched %d", f, ms, lay, upd, drw,
				g.q.answered, len(g.Timeline.Events))
		}
		// answer right once the question is open, then go on
		now := rl.GetTime()
		open := g.q.unlockAt > 0 && now > g.q.unlockAt+0.3
		if g.Screen == commons.ScreenExercise && !g.q.answered && open {
			g.answer(g.q.Choice)
			answered++
		} else if g.q.answered && len(g.Timeline.Events) == 0 &&
			g.Voice.Until < now {
			g.next()
		}
	}
	t.Logf("answered %d, screen %d, asked %d", answered, g.Screen,
		g.asked)
}
