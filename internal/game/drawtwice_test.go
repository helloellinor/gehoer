package game

// Drawing only draws.
//
// A frame is Update, which changes the game, then Draw, which shows it.
// Drawn twice, the same frame must leave the game as it was: else how
// often the screen is drawn decides how fast a number rolls, or how
// many times the voice speaks.
//
// The check takes a print of the game before Draw and one after, and
// compares them. A print is a table with a line for each field of Game,
// down to printDepth structs, and beside it one number made from all
// that lies in and under the field. Two prints are alike when every
// number is; where one is not, the line tells which field was changed.
//
// It is reflection that reads the fields: a test can afford it, the
// game itself cannot (TinyGo).

import (
	"fmt"
	"math"
	"os"
	"reflect"
	"slices"
	"sort"
	"strings"
	"time"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/effects"
	"gehoer/internal/look"
	"gehoer/internal/menus"
	"gehoer/internal/praise"
	"gehoer/internal/run"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// drawMay is what Draw may still change, each with the reason.
var drawMay = map[string]string{
	// the drawing's own tools and stores: nothing else reads them
	"Buffer":        "the staff's drawing commands, emptied and filled",
	"piano.names":   "the keys' names, drawn once and kept",
	"logoCache":     "the name's picture, drawn once and kept",
	"homePage.snap": "the home cards' layout, kept while it is right",
	"Cards":         "how many cards are due, counted once and kept",
}

// scene is a stretch of the game to be watched: how it is set up, and
// for how many seconds it is played.
type scene struct {
	name  string
	set   func(g *Game)
	plays float64
}

// scenes are all the screens, and the moments when something moves.
var scenes = []scene{
	{"home", PreviewRecord, 0.2},
	{"settings", PreviewSettings, 0.2},
	{"settings, signed out",
		accountRow(menus.AccountState{SignedOut: true}), 0.2},
	{"settings, signed in", accountRow(menus.AccountState{
		Synced: time.Date(2025, time.December, 28, 12, 0, 0, 0,
			time.UTC)}), 0.2},
	{"settings, signing out",
		accountRow(menus.AccountState{Leaving: true}), 0.2},
	{"settings, refused",
		accountRow(menus.AccountState{Refused: true}), 0.2},
	{"statistics", PreviewStats, 0.2},
	{"collection", PreviewCollection, 0.2},
	{"lessons", PreviewProgram, 0.2},
	{"a group's home", func(g *Game) { PreviewGroup(g, 0) }, 0.2},

	{"lesson, right", PreviewLesson, 3},
	{"interval, wrong", PreviewFallingWrong, 3},
	{"bonus", PreviewBonus, 1},
	{"bonus, wrong key", PreviewWrongKey, 2},
	{"inversion", PreviewInversion, 1},
	{"free practice", PreviewFreeEdit, 0.5},
	{"listening", PreviewListen, 2},
	{"degree", func(g *Game) { PreviewDegree(g, true) }, 2},
	{"circle", func(g *Game) { PreviewCircle(g, false) }, 0.5},
	{"circle, wrong", func(g *Game) { PreviewCircle(g, true) }, 2},
	{"circle, read", PreviewCircleSigns, 0.5},
	{"tone ladder", func(g *Game) { PreviewStep(g, 0) }, 0.5},
	{"signature", func(g *Game) { PreviewKeySig(g, 3, true, false) }, 0.5},
	{"signature, answered",
		func(g *Game) { PreviewKeySig(g, 3, false, true) }, 0.5},
	{"scale steps", func(g *Game) {
		PreviewScaleSteps(g, 1, 7, false, false)
	}, 2},
	{"scale steps, missed", func(g *Game) {
		PreviewScaleSteps(g, 1, 5, true, false)
	}, 2},
	{"rhythm", func(g *Game) { PreviewRhythm(g, 0, 0, false) }, 1},
	{"rhythm, answered",
		func(g *Game) { PreviewRhythm(g, 0, 2, true) }, 0.5},
	{"two hands", func(g *Game) { PreviewRhythm(g, 6, 1, true) }, 0.5},

	{"review", PreviewReview, 0.5},
	{"review's end", PreviewReviewDone, 4},
	{"weekly test's end", PreviewWeeklyTestBoard, 4},
	{"weekly test's answers", PreviewWeeklyTestAnswers, 0.5},

	{"the game", PreviewGame, 1},
	{"the game, right", func(g *Game) {
		PreviewGame(g)
		PreviewGameRight(g)
	}, 3},
	{"the game, a quick answer praised", func(g *Game) {
		PreviewGame(g)
		g.q.blitz.Pips = 2
		g.q.blitz.PraisedAt = look.Seconds()
	}, 1},
	{"the game, wrong", func(g *Game) {
		PreviewCombo(g, 3) // a combo to break
		PreviewGameWrong(g)
	}, 2},
	{"the game, a new level", func(g *Game) {
		PreviewGame(g)
		g.q.blitz.Pips = run.PipsPerLevel - 1
		PreviewGameRight(g)
	}, 4},
	{"the game, the best combo",
		func(g *Game) { PreviewCombo(g, 5) }, 0.5},
	{"the game's end", PreviewGameOver, 4},
	{"the game's end, a new rank", newRank, 5},
	{"a lesson's end", PreviewResult, 4},
}

// accountRow opens the settings with the row of an account, «Konto».
func accountRow(state menus.AccountState) func(g *Game) {
	return func(g *Game) {
		PreviewSettings(g)
		g.settingsPage.Account = func() (menus.AccountState, bool) {
			return state, true
		}
	}
}

// newRank ends a run of the game that took the player up a rank.
func newRank(g *Game) {
	PreviewGame(g)
	g.juice.xpStart, g.Progress.XP = 0, 5000
	g.juice.Record = false // its own sparks would mix with the rank's
	g.q.blitz.Lives = 0
	g.blitzNext()
}

// drawingOnlyDraws plays every scene and lists what Draw changed. It
// needs a window, so TestMain runs it; it returns what went wrong, or
// "".
func drawingOnlyDraws() string {
	home, _ := os.MkdirTemp("", "drawtwice")
	defer os.RemoveAll(home)
	oldHome := os.Getenv("HOME")
	wd, _ := os.Getwd()
	os.Setenv("HOME", home) // a progress of its own
	defer os.Setenv("HOME", oldHome)
	os.Chdir("../..") // the assets lie at the project's root
	defer os.Chdir(wd)
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(1200, 800, "drawtwice")
	defer rl.CloseWindow()
	FitScreen()
	phone := new(fakePlatform)
	g := New(phone.Platform())
	// never heard: the user may be playing on this Mac (Sak 269)
	if rl.SetMasterVolume(0); rl.GetMasterVolume() != 0 {
		return "the sound would be heard"
	}

	// a clock that moves only between the frames
	const step = 0.05
	now := 10.0
	seconds, frame := look.Seconds, look.FrameSeconds
	pointer, today := look.Pointer, drill.Now
	defer func() {
		look.Seconds, look.FrameSeconds = seconds, frame
		look.Pointer, drill.Now = pointer, today
		wantsBack = false // as before a game was played
	}()
	look.Seconds = func() float64 { return now }
	look.FrameSeconds = func() float32 { return step }
	look.Pointer = func() rl.Vector2 { return rl.NewVector2(-1, -1) }
	noon := time.Date(2026, time.January, 5, 12, 0, 0, 0, time.UTC)
	drill.Now = func() time.Time { return noon }

	changed := map[string][]string{} // the scenes, by what was changed
	note := func(what, scene string) {
		in := changed[what]
		if drawMay[what] == "" && !slices.Contains(in, scene) {
			changed[what] = append(in, scene)
		}
	}
	fields := printOf(g)
	for what := range drawMay {
		if _, ok := fields[what]; !ok {
			return "drawMay names " + what + ", which Game has not"
		}
	}
	for _, s := range scenes {
		s.set(g)
		for end := now + s.plays; now < end; now += step {
			FitScreen()
			if g.Screen == commons.ScreenExercise {
				g.syncChoiceButtons()
			}
			RenderPiano(g)
			g.Update()
			before, buzzes := printOf(g), len(phone.haptics)
			g.Draw()
			for _, what := range before.changed(printOf(g)) {
				note(what, s.name)
			}
			if len(phone.haptics) != buzzes {
				note("a buzz", s.name)
			}
		}
	}
	if len(changed) == 0 {
		tick := func() { now += step }
		if e := popsOnTheirFrame(g, tick); e != "" {
			return e
		}
		return rankCheeredOnce(g, phone, tick)
	}
	var out strings.Builder
	out.WriteString("Draw changed the game (what: in which scenes)")
	var whats []string
	for what := range changed {
		whats = append(whats, what)
	}
	sort.Strings(whats)
	for _, what := range whats {
		fmt.Fprintf(&out, "\n  %s: %s", what,
			strings.Join(changed[what], "; "))
	}
	return out.String()
}

// rankCheeredOnce ends a run with a new rank and draws every frame of the
// board three times: still the voice names the rank once, with one buzz
// and one spray of sparks. tick moves the clock a frame.
func rankCheeredOnce(g *Game, phone *fakePlatform, tick func()) string {
	newRank(g)
	was := len(phone.haptics)
	named, sparks, stands := 0, 0, false
	rank, _, _ := praise.RankOf(g.Progress.XP)
	// the voice has several ways to say it, all with the name in them
	name := strings.ToLower(g.Tr(praise.RankName(rank)))
	isName := func(p effects.Popup) bool {
		return strings.Contains(strings.ToLower(p.Text), name)
	}
	for range 120 { // six seconds
		FitScreen()
		g.Update()
		for range 3 {
			g.Draw()
		}
		sparks = max(sparks, len(g.stage.Sparks))
		// its flash: new when it did not stand a frame ago
		stood := stands
		stands = slices.ContainsFunc(g.stage.Popups, isName)
		if stands && !stood {
			named++
		}
		tick()
	}
	buzzes := len(phone.haptics) - was
	if named != 1 || buzzes != 1 || sparks != 30 {
		return fmt.Sprintf("a new rank, %q: named %d times, "+
			"%d buzzes, %d sparks; want 1, 1 and 30",
			name, named, buzzes, sparks)
	}
	return ""
}

// gamePrint is a table of the game's fields, each with a number made
// from what is in it.
type gamePrint map[string]uint64

// changed are the fields two prints do not agree on.
func (p gamePrint) changed(q gamePrint) []string {
	var out []string
	for what, n := range p {
		if q[what] != n {
			out = append(out, what)
		}
	}
	return out
}

// printDepth is how many structs down a print has a line for each field.
const printDepth = 2

// printOf takes the print of the game now.
func printOf(g *Game) gamePrint {
	v := reflect.ValueOf(g)
	r := printer{print: gamePrint{}, seen: map[uintptr]bool{
		// the pages point back at the game: not round again
		v.Pointer(): true}}
	r.fields("", v.Elem(), printDepth)
	return r.print
}

// printer goes through the game's fields.
type printer struct {
	print gamePrint
	seen  map[uintptr]bool // the pointers it has followed
}

// fields gives each field of the struct v a line, its name after prefix;
// a struct in it has its own fields down to depth. An embedded struct is
// no name of its own, as in g.streak.
func (r *printer) fields(prefix string, v reflect.Value, depth int) {
	for i := range v.NumField() {
		t, f := v.Type().Field(i), v.Field(i)
		ours := f.Kind() == reflect.Struct &&
			strings.HasPrefix(t.Type.PkgPath(), "gehoer/")
		switch {
		case ours && t.Anonymous:
			r.fields(prefix, f, depth)
		case ours && depth > 1:
			r.fields(prefix+t.Name+".", f, depth-1)
		default:
			r.print[prefix+t.Name] = r.sum(f)
		}
	}
}

// sum makes one number of all that lies in and under v (FNV-1a, a hash
// that takes in one number after the other).
func (r *printer) sum(v reflect.Value) uint64 {
	const start, prime = 14695981039346656037, 1099511628211
	h := uint64(start)
	add := func(n uint64) { h = (h ^ n) * prime }
	switch v.Kind() {
	case reflect.Bool:
		if v.Bool() {
			add(1)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32,
		reflect.Int64:
		add(uint64(v.Int()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32,
		reflect.Uint64, reflect.Uintptr:
		add(v.Uint())
	case reflect.Float32, reflect.Float64:
		add(math.Float64bits(v.Float()))
	case reflect.String:
		for _, b := range []byte(v.String()) {
			add(uint64(b))
		}
	case reflect.Struct:
		for i := range v.NumField() {
			add(r.sum(v.Field(i)))
		}
	case reflect.Slice, reflect.Array:
		add(uint64(v.Len()))
		for i := range v.Len() {
			add(r.sum(v.Index(i)))
		}
	case reflect.Map:
		// a map has no order: the pairs are added together
		add(uint64(v.Len()))
		all := uint64(0)
		for it := v.MapRange(); it.Next(); {
			all += r.sum(it.Key())*prime ^ r.sum(it.Value())
		}
		add(all)
	case reflect.Interface:
		if !v.IsNil() {
			add(r.sum(v.Elem()))
		}
	case reflect.Func, reflect.Chan, reflect.UnsafePointer:
		add(uint64(v.Pointer()))
	case reflect.Pointer:
		add(uint64(v.Pointer()))
		// only into our own memory: not raylib's, which is C's, nor the
		// sound's, which its own thread changes
		pkg := v.Type().Elem().PkgPath()
		if v.IsNil() || r.seen[v.Pointer()] ||
			!strings.HasPrefix(pkg, "gehoer/") ||
			pkg == "gehoer/internal/sound" {
			break
		}
		r.seen[v.Pointer()] = true
		add(r.sum(v.Elem()))
	}
	return h
}
