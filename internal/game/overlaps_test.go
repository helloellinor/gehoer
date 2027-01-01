package game

// No text lies over another, over a counter, a button's edge, the staff's
// lines or the piano, and none is cut off by the screen's edge. Every text
// is caught as it is written (kit.OnWritten) and its ink measured, on every
// screen, in every language, with the longest titles and a large score.
//
// The tests go through every window in French, which is the longest, and in
// one of the other languages; the rhythm stages in all four. All of it in
// every language, with a picture of each fault in a folder:
//
//	OVERLAPS=<folder> go test ./internal/game
//	OVERLAPS=<folder> go test -tags touch ./internal/game
//
// OVERLAPS_WINDOW=<n> takes window n alone, so they can run side by side.
// A window is needed: TestMain makes it.

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/effects"
	"gehoer/internal/kit"
	"gehoer/internal/layout"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/notation"
	"gehoer/internal/piano"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// overlapsMade is what TestMain found wrong.
var overlapsMade []string

// placed is something with a place on the canvas: a text, or a thing no
// text may lie over.
type placed struct {
	name string
	rl.Rectangle
	popup bool // a text that flashes or rises
	// holds: a text may stand inside it, but not across its edge
	holds bool
	// letters are each letter's own ink, of a text written by letters
	letters []rl.Rectangle
	// wood is the front of the piano, for a text burnt into it
	wood rl.Rectangle
}

// underWood are the things that have the wood with the words in them.
var underWood = []string{"the piano", "the gold frame"}

// touches reports whether a's ink lies over b: by its letters, if it has
// them, for a «p» may hang down beside a note.
func (a placed) touches(b placed) bool {
	if len(a.letters) == 0 || b.holds {
		return over(a.Rectangle, b.Rectangle)
	}
	return slices.ContainsFunc(a.letters, func(l rl.Rectangle) bool {
		return over(l, b.Rectangle)
	})
}

// overlapWatch gathers the texts of a frame.
type overlapWatch struct {
	texts []placed
	// popup is what flashes, while it is drawn, and begun whether any
	// of it is
	popup string
	begun bool
}

func (w *overlapWatch) caught(t kit.Written) {
	ink := t.Ink()
	if ink.Width <= 0 || t.Colour.A < 10 {
		return
	}
	if w.popup != "" {
		// its letters are one text
		if w.begun {
			last := &w.texts[len(w.texts)-1]
			last.Rectangle = look.Union(last.Rectangle, ink)
			last.letters = append(last.letters, lettersIn(t)...)
			return
		}
		w.texts = append(w.texts, placed{name: w.popup, Rectangle: ink,
			popup: true, letters: lettersIn(t)})
		w.begun = true
		return
	}
	near := func(a, b float32) bool {
		return max(a-b, b-a) < max(4, t.Size/12)
	}
	for i, o := range w.texts {
		// an outline is the same word written many times
		if o.name == t.Text && near(o.X, ink.X) && near(o.Y, ink.Y) {
			w.texts[i].Rectangle = look.Union(o.Rectangle, ink)
			return
		}
	}
	w.texts = append(w.texts, placed{name: t.Text, Rectangle: ink})
}

// lettersIn is the ink of each letter of t.
func lettersIn(t kit.Written) (inks []rl.Rectangle) {
	for _, r := range t.Text {
		one := t
		one.Text = string(r)
		if ink := one.Ink(); ink.Width > 0 {
			inks = append(inks, ink)
		}
		t.X += kit.Measure(t.Font, one.Text, t.Size)
	}
	return inks
}

// slack is how far two inks may reach into each other: a rounding.
const slack = 0.5

// over reports whether a and b lie over each other.
func over(a, b rl.Rectangle) bool {
	return a.X+slack < b.X+b.Width && b.X+slack < a.X+a.Width &&
		a.Y+slack < b.Y+b.Height && b.Y+slack < a.Y+a.Height
}

// inside reports whether a lies in b.
func inside(a, b rl.Rectangle) bool {
	return a.X+slack >= b.X && a.Y+slack >= b.Y &&
		a.X+a.Width <= b.X+b.Width+slack &&
		a.Y+a.Height <= b.Y+b.Height+slack
}

// faults lists what lies over what.
func (w *overlapWatch) faults(things []placed) (found []string) {
	W, H := look.ScreenWidth, look.ScreenHeight
	screen := rl.NewRectangle(0, 0, W, H)
	say := func(a placed, what, b string) {
		found = append(found, fmt.Sprintf("«%s» %s «%s»", a.name, what,
			b))
	}
	for i, t := range w.texts {
		if !over(t.Rectangle, screen) {
			continue // scrolled away
		}
		if t.X < -slack || t.X+t.Width > W+slack ||
			t.popup && !inside(t.Rectangle, screen) {
			say(t, "is cut off by", "the screen")
		}
		for _, o := range w.texts[i+1:] {
			if over(t.Rectangle, o.Rectangle) {
				say(o, "lies over", t.name)
			}
		}
		burnt := t.wood.Height > 0
		if burnt && !inside(t.Rectangle, t.wood) {
			say(t, "is cut off by", "the wood's edge")
		}
		for _, o := range things {
			if burnt && slices.Contains(underWood, o.name) {
				continue
			}
			// points stand in the score's box, under its digits
			holds := o.holds && (!t.popup || o.name == "the score")
			fits := holds && inside(t.Rectangle, o.Rectangle)
			if t.touches(o) && !fits {
				say(t, "lies over", o.name)
			}
		}
	}
	for i, a := range things {
		for _, b := range things[i+1:] {
			both := a.holds && b.holds
			if both && over(a.Rectangle, b.Rectangle) {
				say(a, "stands over", b.name)
			}
		}
	}
	return found
}

// numbered takes the numbers out of a fault, so one that comes again with
// other points is told once.
func numbered(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '#'
		}
		return r
	}, s)
}

// overlapScore is as large as the player's own (2026-12-28).
const overlapScore = 103480

// flashNow is a moment of Spel where text flashes at its largest.
func flashNow(text string) scene {
	return scene{"flashing " + text, func(g *Game) {
		PreviewCombo(g, 5)
		PreviewGameRight(g)
		g.Voice.Hush()
		g.stage.Popups = nil
		g.flashWords(g.Tr(text), voice.Style{Color: look.Star, Size: 66,
			Level: 4}, look.Seconds())
	}, 1}
}

// overlapMoments are moments beside the scenes: the words that flash, and
// the boards with a record and one just missed.
var overlapMoments = []scene{
	flashNow("Strålande!"),
	flashNow("Du er elektrisk!"),
	flashNow("No fekk du ein 5-ar!"),
	{"a record in Spel", func(g *Game) {
		PreviewGame(g)
		g.juice.Best, g.juice.Score = overlapScore, overlapScore-5
		PreviewGameRight(g)
	}, 3},
	{"a star in Spel", func(g *Game) {
		PreviewGame(g)
		PreviewGameRight(g)
		if g.q.bonus.Open() {
			g.pianoTap(g.q.hiddenTone().Midi%12, look.Seconds())
		}
	}, 2},
	{"wrong at ×5", func(g *Game) {
		PreviewCombo(g, 5)
		PreviewGameWrong(g)
	}, 5},
	{"words on the ladder", func(g *Game) {
		PreviewStep(g, 0)
		g.longWords()
	}, 1},
	{"words by the signature", func(g *Game) {
		PreviewKeySig(g, 3, true, false)
		g.longWords()
	}, 1},
	{"words by the scale", func(g *Game) {
		PreviewScaleSteps(g, 1, 5, true, false)
		g.longWords()
	}, 1},
	{"words by the scale's top, wrong", func(g *Game) {
		PreviewScaleSteps(g, 0, 6, true, false)
		g.longWords()
	}, 1},
	{"the scale, every key open", func(g *Game) {
		PreviewScaleSteps(g, 1, 0, false, true)
		g.longWords()
	}, 1},
	{"words in Rytme", func(g *Game) {
		PreviewRhythm(g, 0, 2, true)
		g.longWords()
	}, 1},
	{"words in Rytme, two hands", func(g *Game) {
		PreviewRhythm(g, 6, 1, true)
		g.longWords()
	}, 1},
	{"weekly test", PreviewWeeklyTest, 0.3},
	{"a lesson's end, a record", func(g *Game) {
		PreviewResult(g)
		g.board.Result.Run.Best = overlapScore - 900
		g.board.Result.Run.Record = true
	}, 4},
	{"a lesson's end, near", func(g *Game) {
		PreviewResult(g)
		g.board.Result.Run.Best = overlapScore + 40
		g.board.Result.Run.Record = false
	}, 4},
	{"the game's end, a record", func(g *Game) {
		PreviewGame(g)
		PreviewGameOver(g)
		g.board.Result.Run.Best = overlapScore - 900
		g.board.Result.Run.Record = true
	}, 4},
}

// longWords flashes the longest that is said on the pages with staffs of
// their own: the day's goal.
func (g *Game) longWords() {
	g.flashWords("Objectif du jour atteint,", voice.Style{Color: look.Right,
		Size: 40}, look.Seconds())
}

// makeOverlaps plays the scenes in each window and language, a frame every
// step seconds, and every line that flashes, or only the leads (everyLine).
// It pictures the faults into a folder, if one is named.
func makeOverlaps(windows []tableWindow,
	tongues func(window int) []*localization.Language,
	every bool, step float64, pictures string) (found []string) {
	window := windows[0]
	p := new(fakePlatform).Platform()
	p.WindowSize = func() (float32, float32) { return window.w, window.h }
	p.DrawScale = func() float32 { return 1 }
	p.Cutout = func() [4]float32 { return window.hole }
	p.ScreenCorner = func() float32 { return window.corner }

	var g *Game
	watch := new(overlapWatch)
	var popups []effects.Popup // taken away while the rest is drawn
	check := func() {}         // the frame drawn, before it is shown
	p.AfterDraw = func() {
		if g == nil {
			return
		}
		// the words that flash, one by one, over the frame just drawn
		look.BeginView()
		for i := range popups {
			watch.begun = false
			watch.popup = strings.ReplaceAll(popups[i].Text, "\n",
				" ")
			g.stage.Popups = popups[i : i+1]
			g.stage.Draw(&g.Kit, look.Seconds())
			if p := popups[i]; p.Wood.Height > 0 {
				// a picture drawn before, not written now
				inks := p.Inks(&g.Kit)
				watch.texts = append(watch.texts, placed{
					name: watch.popup, popup: true,
					Rectangle: look.Union(inks...),
					letters:   inks, wood: p.Wood})
			}
		}
		rl.EndMode2D()
		g.stage.Popups, watch.popup = popups, ""
		check()
	}
	g, done, fault := hiddenGame(p)
	defer done()
	if fault != "" {
		return []string{fault}
	}
	if pictures == "" {
		drawLittle()
	}
	notes := &noteWatch{Renderer: g.Renderer}
	g.Renderer = notes
	now := 10.0
	seconds, frame, pointer := look.Seconds, look.FrameSeconds, look.Pointer
	today := drill.Now
	defer func() {
		look.Seconds, look.FrameSeconds = seconds, frame
		look.Pointer, drill.Now = pointer, today
		kit.OnWritten(nil)
		kit.ForgetLines()
		wantsBack = false // as before a game was played
	}()
	look.Seconds = func() float64 { return now }
	look.FrameSeconds = func() float32 { return float32(step) }
	look.Pointer = func() rl.Vector2 { return rl.NewVector2(-1, -1) }
	noon := time.Date(2026, time.January, 5, 12, 0, 0, 0, time.UTC)
	drill.Now = func() time.Time { return noon }
	kit.OnWritten(watch.caught)

	told := map[string]bool{}
	where := ""
	check = func() {
		things := append(g.thingsNow(), notes.parts...)
		for _, f := range watch.faults(things) {
			key := where + ": " + numbered(f)
			if told[key] {
				continue
			}
			told[key] = true
			found = append(found, where+": "+f)
			if pictures == "" {
				continue
			}
			// one picture of the same fault, whatever the language
			_, kind, _ := strings.Cut(f, "»")
			key = window.name + numbered(kind)
			if told[key] {
				continue
			}
			told[key] = true
			rl.DrawRenderBatchActive() // else not all is there yet
			img := rl.LoadImageFromScreen()
			rl.ExportImage(*img, filepath.Join(pictures,
				fmt.Sprintf("%s-%03d.png",
					os.Getenv("OVERLAPS_WINDOW"),
					len(found))))
			rl.UnloadImage(img)
		}
	}
	draw := func(at string) {
		where = at
		watch.texts, notes.parts = watch.texts[:0], notes.parts[:0]
		popups, g.stage.Popups = g.stage.Popups, nil
		g.Draw()
	}
	for i := range windows {
		window = windows[i]
		if pictures != "" {
			dots := rl.GetWindowScaleDPI() // for each unit
			rl.SetWindowSize(int(window.w/dots.X),
				int(window.h/dots.Y))
		}
		for _, tongue := range localization.Languages {
			g.Tongue, g.Progress.Lang = tongue, tongue.Name
			kit.ForgetLines()
			in := window.name + ", " + tongue.Name + ", "
			g.everyRhythm(func(at string) { draw(in + at) })
			if !slices.Contains(tongues(i), tongue) {
				continue
			}
			for _, s := range append(slices.Clone(scenes),
				overlapMoments...) {
				// no player goes from one scene to the next
				g.Voice.Hush()
				g.stage.Clear()
				s.set(g)
				g.largeNumbers()
				end := now + s.plays
				for ; now < end; now += step {
					FitScreen()
					if g.Screen == commons.ScreenExercise {
						g.beforeFrame()
					}
					g.Update()
					draw(in + s.name)
				}
			}
			g.everyTitle(func(title string) {
				draw(in + "the lesson " + title)
			})
			g.farNotes(func(at string) { draw(in + at) })
			g.everyLine(!every, func(at string) { draw(in + at) })
		}
	}
	return found
}

// overlapWindows are the windows of the layout table, and those with less
// room: a narrow tablet each way, and a small phone lying down.
func overlapWindows() []tableWindow {
	all := tableWindows()
	if !look.Touch {
		return all
	}
	none := [4]float32{}
	return append(all,
		tableWindow{windowShape{"a tablet, upright", 1536, 2048, none},
			0},
		tableWindow{windowShape{"a small browser, lying", 1136, 640,
			none}, 0})
}

// allOverlaps goes through every window and language, or the window
// OVERLAPS_WINDOW alone, with pictures into folder.
func allOverlaps(folder string) []string {
	windows := overlapWindows()
	if n, err := strconv.Atoi(os.Getenv("OVERLAPS_WINDOW")); err == nil {
		if n >= len(windows) {
			return nil
		}
		windows = windows[n : n+1]
	}
	folder, _ = filepath.Abs(folder)
	every := func(int) []*localization.Language {
		return localization.Languages
	}
	return makeOverlaps(windows, every, true, 0.1, folder)
}

// someOverlaps is what the tests have time for.
func someOverlaps() []string {
	others := []*localization.Language{localization.Nynorsk,
		localization.Bokmal, localization.English}
	return makeOverlaps(overlapWindows(),
		func(window int) []*localization.Language {
			return []*localization.Language{localization.French,
				others[window%len(others)]}
		}, false, 0.2, "")
}

// largeNumbers gives the screen now shown the numbers of one who has played
// long.
func (g *Game) largeNumbers() {
	g.Progress.Stars = 1284
	switch {
	case g.Screen == commons.ScreenExercise:
		g.juice.Score = max(g.juice.Score, overlapScore)
		g.juice.shown = float32(g.juice.Score)
	case g.onBoard():
		g.Progress.XP = 10 * overlapScore
		r := &g.board.Result
		r.Run.Score, r.BestCombo = overlapScore, 134
		r.XPStart = g.Progress.XP - overlapScore
	}
}

// everyTitle draws every lesson of the question's screen.
func (g *Game) everyTitle(draw func(title string)) {
	for p, program := range g.Programs {
		if program.Step || program.KeySigs {
			continue // one title for all their lessons
		}
		for n, lesson := range program.Lessons {
			g.startLesson(p, n)
			g.stage.Popups = nil
			g.largeNumbers()
			FitScreen()
			if g.Screen == commons.ScreenExercise {
				g.beforeFrame()
			}
			g.Tick()
			draw(lesson.Title)
		}
	}
}

// everyRhythm draws every rhythm stage as each beat counts the player in,
// and at each of its steps, asked and answered, and then with the longest
// words that flash there.
func (g *Game) everyRhythm(draw func(at string)) {
	for st, stage := range drill.RhythmStages {
		for beat := range drill.RhythmBeats {
			g.Voice.Hush()
			g.stage.Clear()
			PreviewRhythmCount(g, st, beat)
			FitScreen()
			g.stage.Popups = nil
			draw(fmt.Sprintf("the rhythm %s, counted in, beat %d",
				stage.ID, beat+1))
		}
		for step := drill.StepHear; step <= drill.StepCorrect; step++ {
			at := fmt.Sprintf("the rhythm %s, step %d", stage.ID,
				step+1)
			for _, answered := range []bool{false, true} {
				g.Voice.Hush()
				g.stage.Clear()
				PreviewRhythm(g, st, step, answered)
				FitScreen()
				g.stage.Popups = nil
				if answered {
					at += ", answered"
				}
				draw(at)
			}
			words := voice.Style{Color: look.Right, Size: 40}
			g.flashWords("Objectif du jour atteint,", words,
				look.Seconds()-0.8)
			draw(at + ", with words")
			g.stage.Clear()
		}
	}
}

// thingsNow are what no text may lie over on the screen now shown.
func (g *Game) thingsNow() (things []placed) {
	add := func(name string, r rl.Rectangle, holds bool) {
		if r.Width > 0 {
			things = append(things, placed{name: name, Rectangle: r,
				holds: holds})
		}
	}
	if g.Screen == commons.ScreenScaleSteps ||
		g.Screen == commons.ScreenRhythm {
		back := g.Esc
		if look.Touch {
			hd := layout.LayMenuHeader(g.Canvas(),
				layout.MenuPageHeader)
			back = hd.Back.Rect
		}
		add("the back button", back, true)
	}
	switch g.Screen {
	case commons.ScreenRhythm:
		for i, r := range g.rhythmPage.FootButtons() {
			add("the foot's button "+strconv.Itoa(i+1), r, true)
		}
		for i, r := range g.rhythmPage.NotesRooms() {
			add("the notes of line "+strconv.Itoa(i+1), r, false)
		}
		for i, r := range g.rhythmPage.CellRooms() {
			add("the cell's button "+strconv.Itoa(i+1), r, true)
		}
		return things
	case commons.ScreenResult:
		again, next, home := g.board.LessonButtons()
		add("the button again", again.Rect, true)
		add("the button next", next.Rect, true)
		add("the button home", home.Rect, true)
		return things
	case commons.ScreenGameOver:
		again, home := g.board.GameButtons()
		add("the button again", again.Rect, true)
		add("the button home", home.Rect, true)
		return things
	case commons.ScreenScaleSteps:
		l := g.nextstepPage.Layout()
		add("the button replay", l.Replay.Rect, true)
		add("the button next", l.Next.Rect, true)
		add("the piano", g.nextstepPage.PianoDrawn(), false)
		add("the staff's lines", g.nextstepPage.StaffLines(), false)
		return things
	case commons.ScreenExercise:
	default:
		return nil
	}
	for i, b := range g.buttons {
		// the circle's names may stand beside their discs
		if !g.q.circle() {
			add("answer "+strconv.Itoa(i+1), b.Rect, true)
		}
	}
	replay, next, mode := g.controlButtons()
	add("the button replay", replay.Rect, true)
	add("the button next", next.Rect, true)
	if g.q.mode == modeFree {
		add("the button mode", mode.Rect, true)
	}
	add("the piano", piano.Drawn(g.pianoRect()), false)
	if r, shown := g.bonusFrame(); shown {
		const line = layout.BonusFrameThick
		add("the gold frame", rl.NewRectangle(r.X-line, r.Y-line,
			r.Width+2*line, r.Height+2*line), false)
	}
	v := g.staffNow()
	at := notation.PlaceStaff(v.Length, v.Room)
	high := notation.StaffSpacesToPixels(4)
	add("the staff's lines", at.ToCanvas(rl.NewRectangle(at.X, at.Y-high,
		v.Length, high)), false)
	if v.Naming {
		star, _ := v.NamingBoxes()
		add("the star to win", star, false)
	}
	if g.q.mode != modeListen {
		g.addCounters(add)
	}
	return things
}

// TestOverlaps tells what makeOverlaps found.
func TestOverlaps(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the screens need a window: " + windowSkip)
	}
	for _, f := range overlapsMade {
		t.Error(f)
	}
}
