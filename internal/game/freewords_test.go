package game

// The words that flash by a question have a room of their own, and nothing
// else comes into it (the user, 2026-12-30: "I'm asking you to create a new
// spot for it"). Here that room is held against all that is on the screen, in
// every lesson and at every level of Spel, asked, answered right with the
// bonus round, and answered wrong, whether words stand in it or not. It has
// one place on a screen, whatever is asked, but beside the circle of fifths,
// and under a staff too long to have it at its left: on the Mac and in a
// browser there an interval, a chord and Spel always have it there, and the
// staff then begins in one place too.
//
// Then every line there is, in every language, is held against the room
// itself. The words are as wide as in Union Gothic, which is licensed and not
// on GitHub: Ubuntu, which stands in for it, is half as wide, and hid that
// they lay over the notes.
//
// It needs a window, and TestMain makes it.

import (
	"fmt"
	"maps"
	"slices"
	"testing"
	"unsafe"

	"gehoer/internal/drill"
	"gehoer/internal/kit"
	"gehoer/internal/layout"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/praise"
	"gehoer/internal/quiz"
	"gehoer/internal/run"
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

// freeWords watches the room for words in one window.
type freeWords struct {
	g      *Game
	window string
	// first is where the room first was: beside the circle by the title of
	// each lesson, else by which side of the staff it is on
	first map[string]layout.PraiseRoom
	// staffX is where the staff first began with the words at its left; 0
	// before there was one
	staffX float32
	told   map[string]freeFault
	// looks is how many times it looked, and beside how many of them the
	// room was at the left of the staff
	looks, beside int
}

// freeFault is the worst of one fault in a window.
type freeFault struct {
	by   float32
	text string
}

// wrong keeps the worst of each fault in a window: by is how bad it is.
func (f *freeWords) wrong(by float32, key, format string, args ...any) {
	key = f.window + ": " + key
	if worst, told := f.told[key]; !told || by > worst.by {
		f.told[key] = freeFault{by, fmt.Sprintf(format, args...)}
	}
}

// overBy is how far a and b lie over each other, the shortest way.
func overBy(a, b rl.Rectangle) float32 {
	return min(a.X+a.Width-b.X, b.X+b.Width-a.X, a.Y+a.Height-b.Y,
		b.Y+b.Height-a.Y)
}

// outsideBy is how far a reaches out of b.
func outsideBy(a, b rl.Rectangle) float32 {
	return max(b.X-a.X, b.Y-a.Y, a.X+a.Width-b.X-b.Width,
		a.Y+a.Height-b.Y-b.Height)
}

// look holds the room as it is now against all else on the screen.
func (f *freeWords) look(when string) {
	g := f.g
	f.looks++
	when += " (" + g.exerciseTitle() + ")"
	room, kind := g.wordsPlace(), ""
	switch {
	case g.q.circle():
		kind = g.exerciseTitle()
	case !look.Touch:
		kind = f.besideStaff(when, room)
	}
	first, seen := f.first[kind]
	if !seen {
		f.first[kind] = room
	} else if room != first {
		f.wrong(1, "the room moved", "%s: at %.1f, not %.1f", when,
			room.Room, first.Room)
	}
	if !inside(room.Room, rl.NewRectangle(0, 0, look.ScreenWidth,
		look.ScreenHeight)) {
		f.wrong(1, "the room is cut off", "%s: %.1f", when, room.Room)
	}
	for _, t := range g.roundWords() {
		if t.Width > 0 && over(room.Room, t.Rectangle) {
			f.wrong(overBy(room.Room, t.Rectangle),
				t.name+" in the room", "%s: at %.1f, in %.1f",
				when, t.Rectangle, room.Room)
		}
	}
	for _, p := range g.stage.Popups {
		if !p.Slot {
			continue
		}
		if ink := look.Union(p.Inks(&g.Kit)...); !inside(ink,
			room.Room) {
			f.wrong(outsideBy(ink, room.Room),
				"words out of the room", "%s: %q at %.1f, "+
					"not in %.1f", when, p.Text, ink,
				room.Room)
		}
	}
}

// besideStaff tells on which side of the Mac's staff the room is, and holds
// what is to be so at its left: the staff begins where it first did, inside
// the margins, and the words are large.
func (f *freeWords) besideStaff(when string, room layout.PraiseRoom) string {
	const large = 29 // the smallest the words were when they were in the way
	g := f.g
	if !g.macLayoutNow().WordsBeside {
		if k := g.q.kind; k == drill.KindInterval ||
			k == drill.KindChord {
			f.wrong(1, "the words under a short staff", "%s", when)
		}
		return "under the staff"
	}
	f.beside++
	box := g.staffBox()
	if f.staffX == 0 {
		f.staffX = box.X
	}
	if d := max(box.X-f.staffX, f.staffX-box.X); d > slack {
		f.wrong(d, "the staff began elsewhere", "%s: at %.1f, not %.1f",
			when, box.X, f.staffX)
	}
	if by := box.X + box.Width - (look.ScreenWidth -
		look.Margin); by > slack {
		f.wrong(by, "the staff reaches past the margin", "%s: %.1f",
			when, box)
	}
	if room.Room.X < look.Margin-slack {
		f.wrong(look.Margin-room.Room.X,
			"the room reaches past the margin", "%s: %.1f", when,
			room.Room)
	}
	for _, p := range g.stage.Popups {
		if p.Slot && p.Size < large {
			f.wrong(large-p.Size, "small words", "%s: %q at %.0f",
				when, p.Text, p.Size)
		}
	}
	return "beside the staff"
}

// roundWords is all on the question's screen that may not come into the room
// for words: the header, the staff with all that is on it and its column, the
// circle, the piano with its frame, and the buttons.
func (g *Game) roundWords() []placed {
	things := g.thingsNow()
	for _, r := range g.titleInks() {
		things = append(things, placed{name: "the title", Rectangle: r})
	}
	for _, b := range g.staffNow().Boxes() {
		things = append(things, placed{
			name: "the notes, the clef or the star", Rectangle: b})
	}
	if g.q.circle() {
		things = append(things, placed{name: "the circle",
			Rectangle: g.circleNow().Room})
	}
	return things
}

// answerFor asks a question anew and answers it.
func (g *Game) answerFor(q quiz.Question, right bool) {
	g.stage.Clear()
	g.Voice.Hush()
	g.q.answered, g.q.bonus = false, bonus{}
	g.q.Question, g.q.unlockAt = q, 0
	g.q.blitz.Lives = run.MaxLives
	choice := q.Choice
	if !right {
		choice = (choice + 1) % len(g.q.lesson.Choices)
	}
	g.answer(choice)
	g.syncChoiceButtons()
	g.band.Jump()
	g.Tick()
}

// answered looks at the question now asked, before and after it is answered,
// with the words there and without.
func (f *freeWords) answered(when string) {
	g := f.g
	asked := g.q.Question
	for _, right := range []bool{true, false} {
		g.answerFor(asked, right)
		at := when + ", answered " + rightOrWrong(right)
		for _, part := range voice.Parts(g.Tr("Der satt den,"),
			g.wordsFit) {
			g.stage.Popups = nil
			g.flashWords(part, voice.Style{Size: 66, Level: 4,
				Color: look.Right}, look.Seconds())
			f.look(at)
		}
		g.stage.Clear()
		f.look(at + ", no words")
	}
}

// everyLesson asks at every level of Spel and in every lesson.
func (f *freeWords) everyLesson() {
	g := f.g
	ask := func(when string) {
		for range 2 {
			g.newQuestion()
			g.syncChoiceButtons()
			g.band.Jump()
			g.Tick()
			f.look(when + ", asked")
			f.answered(when)
		}
	}
	PreviewGame(g)
	for level := range run.BlitzLadder {
		g.q.blitz.Level = level + 1
		g.setBlitzLevel()
		g.largeNumbers()
		ask(fmt.Sprint("level ", level+1))
	}
	f.lessons(func(p, n int) {
		ask(fmt.Sprint(g.Programs[p].ID, " ", n+1))
	})
}

// lessons opens every lesson of the question's screen.
func (f *freeWords) lessons(do func(p, n int)) {
	g := f.g
	for p, program := range g.Programs {
		if program.Step || program.KeySigs || program.ScaleSteps ||
			program.Kind == drill.KindRhythm || g.rhythmAt(p) {
			continue
		}
		for n := range program.Lessons {
			g.startLesson(p, n)
			g.largeNumbers()
			g.beforeFrame()
			g.Tick()
			do(p, n)
		}
	}
}

// everyNote asks each answer of Spel's last level on every root it is asked
// on, in both clefs, and each of the last lesson in the F clef, whose roots
// go higher and lower.
func (f *freeWords) everyNote() {
	g := f.g
	PreviewGame(g)
	g.q.blitz.Level = len(run.BlitzLadder)
	g.setBlitzLevel()
	for _, bass := range []bool{false, true} {
		g.q.blitz.Bass = bass
		f.everyRoot(fmt.Sprintf("bass %v", bass))
	}
	g.q.blitz.Bass = false
	last, lesson := -1, 0
	f.lessons(func(p, n int) {
		if g.Programs[p].ID == "bass" {
			last, lesson = p, n
		}
	})
	g.startLesson(last, lesson)
	f.everyRoot("the last lesson in the F clef")
}

// everyRoot asks each answer there is now on every root it is asked on.
func (f *freeWords) everyRoot(when string) {
	g := f.g
	for choice := range g.q.lesson.Choices {
		seen := map[string]bool{}
		for range 40 {
			g.spell(choice, -1)
			key := fmt.Sprint(g.q.Tones)
			if seen[key] {
				continue
			}
			seen[key] = true
			f.answered(fmt.Sprintf("%s, %v", when, g.q.Tones))
		}
	}
}

// everyRoom does something in Spel, and by the longest staff there is, where
// the words have another room.
func (f *freeWords) everyRoom(do func()) {
	g := f.g
	PreviewGame(g)
	g.largeNumbers()
	g.Tick()
	do()
	if look.Touch {
		return
	}
	program, lesson, longest := -1, 0, float32(0)
	f.lessons(func(p, n int) {
		if w := g.staffWidth(); w > longest && !g.q.circle() {
			program, lesson, longest = p, n, w
		}
	})
	g.startLesson(program, lesson)
	g.largeNumbers()
	g.beforeFrame()
	g.Tick()
	do()
}

// everyWords flashes each line there is in the language now chosen, at its
// largest, and dancing.
func (f *freeWords) everyWords() {
	g := f.g
	st := voice.Style{Size: 66, Level: 4, Color: look.Star}
	texts := voice.Texts(g.Tongue, praise.RankNames, run.BlitzLadder)
	for _, text := range append(texts, g.Tr("Kjapp deg!"),
		g.Tr("Grunntonen?")) {
		for _, way := range voice.Written(g.Tongue, text,
			praise.RankNames) {
			for _, part := range voice.Parts(way,
				func(part string) bool {
					return g.partFits(way, part, st)
				}) {
				g.stage.Popups = nil
				g.flashWords(part, st, look.Seconds())
				f.look(g.Tongue.Name)
			}
		}
	}
	g.stage.Popups = nil
}

// everyName: each interval's name in the language now chosen stands on one
// line of the room.
func (f *freeWords) everyName() {
	g := f.g
	room := g.wordsPlace()
	for s := drill.Min2; s <= drill.Octave; s++ {
		name := g.Tr(drill.Shapes[drill.KindInterval][s].Name) + "."
		if n := len(g.wordLines(name, room)); n > 1 {
			f.wrong(1, "a name broken", "«%s» on %d lines", name, n)
		}
	}
}

// freeWordsMade is what TestMain found in the room for words, and
// freeWordsSeen how many times it looked, freeWordsBeside of them with the
// room at the left of the staff.
var (
	freeWordsMade                  []string
	freeWordsSeen, freeWordsBeside int
)

// makeFreeWords looks at the room in every window and language.
func makeFreeWords() []string {
	tr, done, fault := openTracer()
	defer done()
	if fault != "" {
		return []string{fault}
	}
	tr.home = "" // nothing is saved
	g := tr.g
	g.TitleFont = widened(g.TitleFont, unionWidth)
	drawLittle()
	windows := freeWindows()
	now := windows[0]
	p := new(fakePlatform).Platform()
	p.WindowSize = func() (float32, float32) { return now.w, now.h }
	p.DrawScale = func() float32 { return 1 }
	p.Cutout = func() [4]float32 { return now.hole }
	applyPlatform(p)
	defer kit.ForgetLines()
	f := &freeWords{g: g, told: map[string]freeFault{}}
	for i, w := range windows {
		now = w
		f.window, f.first = w.name, map[string]layout.PraiseRoom{}
		f.staffX = 0
		for j, tongue := range localization.Languages {
			g.Tongue, g.Progress.Lang = tongue, tongue.Name
			kit.ForgetLines()
			FitScreen()
			tr.now += 100
			if j == i%len(localization.Languages) {
				f.everyLesson()
				f.everyNote()
			} else { // the titles are of other lengths
				f.lessons(func(int, int) { f.look(tongue.Name) })
			}
			f.everyRoom(func() {
				f.everyWords()
				f.everyName()
			})
		}
	}
	freeWordsSeen, freeWordsBeside = f.looks, f.beside
	var found []string
	for _, key := range slices.Sorted(maps.Keys(f.told)) {
		found = append(found, key+": "+f.told[key].text)
	}
	return found
}

// freeWindows are all the windows the tests have.
func freeWindows() (all []windowShape) {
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

// TestFreeWords tells what makeFreeWords found.
func TestFreeWords(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the words need a window: " + windowSkip)
	}
	if freeWordsSeen < 1000 {
		t.Errorf("the room was looked at %d times", freeWordsSeen)
	}
	if !look.Touch && freeWordsBeside < 1000 {
		t.Errorf("the room was beside the staff %d times",
			freeWordsBeside)
	}
	t.Logf("looked %d times, %d beside the staff", freeWordsSeen,
		freeWordsBeside)
	for _, f := range freeWordsMade {
		t.Error(f)
	}
}
