package game

// The words that flash are burnt into the piano's wood, and into nothing
// else (the user, 2026-12-31): they stand on it whole and large enough to
// read, whatever is asked, in every language and every window, and the wood
// is clear of the staff, its column and all else. Nothing that moves moves
// them: a key pressed, or the window turned while they are written.
//
// The words are as wide here as in Union Gothic, which is licensed and not on
// GitHub: Ubuntu, which stands in for it, is half as wide.
//
// It needs a window, and TestMain makes it.

import (
	"fmt"
	"maps"
	"slices"
	"testing"
	"unicode/utf8"
	"unsafe"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/kit"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/piano"
	"gehoer/internal/praise"
	"gehoer/internal/run"
	"gehoer/internal/staff"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// unionWidth is how much wider Union Gothic is than Ubuntu, over the lines
// that are said.
const unionWidth = 1.96

// widened is f drawn by times as wide.
func widened(f rl.Font, by float32) rl.Font {
	img := rl.LoadImageFromTexture(f.Texture)
	defer rl.UnloadImage(img)
	rl.ImageResize(img, int32(float32(img.Width)*by), img.Height)
	f.Texture = rl.LoadTextureFromImage(img)
	recs := slices.Clone(unsafe.Slice(f.Recs, f.CharsCount))
	chars := slices.Clone(unsafe.Slice(f.Chars, f.CharsCount))
	for i := range recs {
		recs[i].X *= by
		recs[i].Width *= by
		chars[i].OffsetX = int32(float32(chars[i].OffsetX) * by)
		chars[i].AdvanceX = int32(float32(chars[i].AdvanceX) * by)
	}
	f.Recs, f.Chars = &recs[0], &chars[0]
	return f
}

// woodWords watches the words and the wood in one window.
type woodWords struct {
	g      *Game
	window string
	told   map[string]woodFault
	looks  int
	turns  int // how many times the window turned with words in it
}

// woodFault is the worst of one fault in a window.
type woodFault struct {
	by   float32
	text string
}

// wrong keeps the worst of each fault in a window: by is how bad it is.
func (w *woodWords) wrong(by float32, key, format string, args ...any) {
	key = w.window + ": " + key
	if worst, told := w.told[key]; !told || by > worst.by {
		w.told[key] = woodFault{by, fmt.Sprintf(format, args...)}
	}
}

// outsideBy is how far a reaches out of b.
func outsideBy(a, b rl.Rectangle) float32 {
	return max(b.X-a.X, b.Y-a.Y, a.X+a.Width-b.X-b.Width,
		a.Y+a.Height-b.Y-b.Height)
}

// clear holds the wood as it is now against all that stands round it.
func (w *woodWords) clear(when string) {
	g := w.g
	w.looks++
	wood, ok := g.woodNow()
	if !ok || wood.Width <= 0 || wood.Height <= 0 {
		w.wrong(1, "no wood", "%s: %.1f", when, wood)
		return
	}
	things := g.thingsNow()
	if g.Screen == commons.ScreenExercise {
		for _, b := range g.staffNow().Boxes() {
			things = append(things, placed{name: "the notes",
				Rectangle: b})
		}
		var band staff.Band
		band.Jump()
		band.Slide(g.staffNow(), 1)
		things = append(things, placed{name: "the column",
			Rectangle: band.Canvas})
	}
	for _, t := range things {
		if t.name != "the piano" && t.name != "the gold frame" &&
			t.Width > 0 && over(wood, t.Rectangle) {
			w.wrong(1, t.name+" over the wood", "%s: %.1f and %.1f",
				when, t.Rectangle, wood)
		}
	}
	w.onWood(when)
}

// onWood holds the words now shown against the wood.
func (w *woodWords) onWood(when string) {
	g := w.g
	wood, _ := g.woodNow()
	for i := range g.stage.Popups {
		p := &g.stage.Popups[i]
		if !p.Big {
			continue // the points, by the score
		}
		if p.Wood != wood {
			w.wrong(1, "words elsewhere", "%s: %q on %.1f, not %.1f",
				when, p.Text, p.Wood, wood)
			continue
		}
		if ink := look.Union(p.Inks(&g.Kit)...); !inside(ink, wood) {
			w.wrong(outsideBy(ink, wood), "words out of the wood",
				"%s: %q at %.1f, not in %.1f", when, p.Text, ink,
				wood)
		}
		if !g.fitsWood(p.Text, wood) {
			w.wrong(1, "words too small", "%s: %q, size %.1f", when,
				p.Text, p.Size)
		}
	}
}

// says flashes text in the parts it comes in, and looks at each.
func (w *woodWords) says(when, text string) {
	g := w.g
	st := voice.Style{Size: 66, Level: 4, Color: look.Star}
	parts := voice.Parts(text, func(part string) bool {
		return g.partFits(text, part, st)
	})
	for _, part := range parts {
		n := utf8.RuneCountInString(part)
		if len(parts) > 1 && n < 8 {
			w.wrong(float32(8-n), "a part too short", "%s: %q", when,
				parts)
		}
		g.stage.Popups = nil
		g.flashWords(part, st, look.Seconds())
		w.looks++
		w.onWood(when)
	}
	g.stage.Clear()
}

// settle has all on the screen in its place at once.
func (w *woodWords) settle() {
	w.g.largeNumbers()
	w.g.syncChoiceButtons()
	w.g.band.Jump()
	w.g.Tick()
}

// asked looks at the question now asked, and answers it, right and wrong.
func (w *woodWords) asked(when string) {
	g := w.g
	when += " (" + g.exerciseTitle() + ")"
	w.settle()
	w.clear(when + ", asked")
	question := g.q.Question
	for _, right := range []bool{true, false} {
		g.stage.Clear()
		g.Voice.Hush()
		g.q.answered, g.q.bonus = false, bonus{}
		g.q.Question, g.q.unlockAt = question, 0
		g.q.blitz.Lives = run.MaxLives
		choice := question.Choice
		if !right {
			choice = (choice + 1) % len(g.q.lesson.Choices)
		}
		g.answer(choice)
		w.settle()
		w.says(when, g.Tr("Der satt den,"))
		w.clear(when + ", answered " + rightOrWrong(right))
	}
}

// everyLesson asks at every level of Spel, in every lesson of the question's
// screen and of Neste steg, and in free practice.
func (w *woodWords) everyLesson() {
	g := w.g
	PreviewGame(g)
	for level := range run.BlitzLadder {
		g.q.blitz.Level = level + 1
		g.setBlitzLevel()
		g.newQuestion()
		w.asked(fmt.Sprint("level ", level+1))
	}
	for p, program := range g.Programs {
		if program.Step || program.KeySigs || g.rhythmAt(p) {
			continue // no piano
		}
		for n := range program.Lessons {
			at := fmt.Sprint(program.ID, " ", n+1)
			g.startLesson(p, n)
			if g.Screen != commons.ScreenExercise {
				g.stage.Clear()
				g.Tick()
				w.says(at, g.Tr("Der satt den,"))
				w.clear(at)
				continue
			}
			w.asked(at)
			if program.Listens() {
				g.startListen(p, n)
				w.settle()
				w.clear(at + ", listening")
			}
		}
	}
	for i, group := range g.Groups {
		if group.Kind == drill.KindRhythm {
			continue
		}
		g.Group = i
		g.startLesson(-1, 0)
		w.asked("free practice, " + group.Title)
	}
}

// everyWords flashes each line there is in the language now chosen, on both
// pages with a piano.
func (w *woodWords) everyWords() {
	g := w.g
	texts := append(voice.Texts(g.Tongue, praise.RankNames,
		run.BlitzLadder), "Kjapp deg!", "Grunntonen?")
	for _, page := range []func(){
		func() { PreviewGame(g) },
		func() { PreviewScaleSteps(g, 1, 5, true, false) },
	} {
		page()
		g.Voice.Hush()
		g.stage.Clear()
		g.Tick()
		for _, text := range texts {
			for _, way := range voice.Written(g.Tongue, text,
				praise.RankNames) {
				w.says(g.Tongue.Name, way)
			}
		}
		w.says(g.Tongue.Name, g.Tr("vesle ..."))
	}
}

// pressed strikes every key while words stand in the wood.
func (w *woodWords) pressed(tr *tracer) {
	g := w.g
	PreviewGame(g)
	g.Voice.Hush()
	g.stage.Clear()
	g.Tick()
	g.flashWords("Knallbra!", voice.Style{Size: 60, Level: 4}, tr.now)
	before, was := g.stage.Popups[0], g.pianoRect()
	for key := range piano.KeysShown(was) {
		g.piano.surface.Strike(key)
		for range 3 {
			tr.now += 1. / 60
			g.beforeFrame()
			g.Tick()
		}
		now := g.stage.Popups[0]
		if now.X != before.X || now.Y != before.Y ||
			now.Wood != before.Wood || now.Size != before.Size {
			w.wrong(1, "a key moves the words", "key %d", key)
		}
	}
	g.stage.Clear()
}

// turned gives the window each shape in turn while words flash, in the middle
// of their writing: they go on in the wood where it is now, also those that
// then come in parts, and are not begun anew.
func (w *woodWords) turned(tr *tracer, windows []windowShape,
	reshape func(windowShape)) {
	g := w.g
	texts := voice.Texts(g.Tongue, praise.RankNames, run.BlitzLadder)
	st := voice.Style{Size: 66, Level: 4, Color: look.Star}
	for i, from := range windows {
		to := windows[(i+1)%len(windows)]
		w.window = from.name + " made " + to.name
		for _, text := range texts {
			reshape(from)
			FitScreen()
			PreviewGame(g)
			g.Voice.Hush()
			g.stage.Clear()
			g.Tick()
			way := voice.Written(g.Tongue, text,
				praise.RankNames)[0]
			g.flashSaid(way, st, tr.now, 2)
			was := g.stage.Popups[0].At
			tr.now += 0.3
			reshape(to)
			FitScreen()
			g.beforeFrame()
			g.Tick()
			w.onWood("turned")
			w.turns++
			if len(g.stage.Popups) == 0 ||
				g.stage.Popups[0].At != was {
				w.wrong(1, "the words began anew", "%q", way)
			}
			for range 8 { // the parts still to come
				tr.now += 0.3
				g.updateVoice(tr.now)
				w.onWood("later")
				g.stage.Tick(tr.now)
			}
		}
	}
	g.Voice.Hush()
	g.stage.Clear()
}

// woodWordsMade is what TestMain found wrong, woodWordsSeen how many times it
// looked, and woodWordsTurned how many times the window turned while words
// flashed.
var (
	woodWordsMade                  []string
	woodWordsSeen, woodWordsTurned int
)

// makeWoodWords looks at the wood in every window and language.
func makeWoodWords() []string {
	tr, done, fault := openTracer()
	defer done()
	if fault != "" {
		return []string{fault}
	}
	tr.home = "" // nothing is saved
	g := tr.g
	g.TitleFont = widened(g.TitleFont, unionWidth)
	drawLittle()
	windows := woodWindows()
	now := windows[0]
	p := new(fakePlatform).Platform()
	p.WindowSize = func() (float32, float32) { return now.w, now.h }
	p.DrawScale = func() float32 { return 1 }
	p.Cutout = func() [4]float32 { return now.hole }
	applyPlatform(p)
	defer kit.ForgetLines()
	w := &woodWords{g: g, told: map[string]woodFault{}}
	for i, shape := range windows {
		now = shape
		w.window = shape.name
		for j, tongue := range localization.Languages {
			g.Tongue, g.Progress.Lang = tongue, tongue.Name
			kit.ForgetLines()
			FitScreen()
			tr.now += 100
			if j == i%len(localization.Languages) {
				w.everyLesson()
				w.pressed(tr)
			}
			w.everyWords()
		}
	}
	for i := range windows {
		// a language for each way to turn
		tongue := localization.Languages[i%len(localization.Languages)]
		g.Tongue, g.Progress.Lang = tongue, tongue.Name
		kit.ForgetLines()
		two := []windowShape{windows[i], windows[(i+1)%len(windows)]}
		w.turned(tr, two, func(s windowShape) { now = s })
	}
	woodWordsSeen, woodWordsTurned = w.looks, w.turns
	var found []string
	for _, key := range slices.Sorted(maps.Keys(w.told)) {
		found = append(found, key+": "+w.told[key].text)
	}
	return found
}

// woodWindows are all the windows the tests have.
func woodWindows() (all []windowShape) {
	if !look.Touch {
		none := [4]float32{}
		return append(steadyWindows(),
			windowShape{"1585 x 1044", 1585, 1044, none},
			windowShape{"2380 x 1546, a full screen", 2380, 1546,
				none})
	}
	for _, w := range overlapWindows() {
		all = append(all, w.windowShape)
	}
	return all
}

// TestWoodWords tells what makeWoodWords found.
func TestWoodWords(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the words need a window: " + windowSkip)
	}
	if woodWordsSeen < 1000 {
		t.Errorf("the wood was looked at %d times", woodWordsSeen)
	}
	if woodWordsTurned < 100 {
		t.Errorf("the window turned %d times", woodWordsTurned)
	}
	t.Logf("looked %d times, turned %d", woodWordsSeen, woodWordsTurned)
	for _, f := range woodWordsMade {
		t.Error(f)
	}
}
