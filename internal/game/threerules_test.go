package game

// The user's three rules for the question's screen (2026-12-30): "I don't
// want the staff to change sizes. But I also don't want the praise text
// overlapping with it. And I don't want the addition of answer buttons moving
// any of those things."
//
//  1. The staff has one size and one place, whatever is asked and answered.
//  2. The words that flash have one place too, and lie over nothing.
//  3. More answers move nothing: neither staff, words, score nor piano.
//
// steadystaff_test.go plays the rounds: every lesson, Spel through every
// level, free practice, gjentaking and a Vekeprøve. Here each frame of them
// is looked at, and compared with all the others in the same window. Then
// every line there is, in every language, is held against every note that is
// asked for. The titles and the words are as wide as in Union Gothic, which
// is licensed and not on GitHub: Ubuntu, which stands in for it, is half as
// wide, and hid that the words lay over the notes.
//
// Beside the circle of fifths the staff has another place, and there it is
// compared with itself. On a phone the rules do not all hold (phoneBreaks).

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"gehoer/internal/drill"
	"gehoer/internal/effects"
	"gehoer/internal/kit"
	"gehoer/internal/layout"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/notation"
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

// threeRules looks at the frames of one window.
type threeRules struct {
	g      *Game
	window string
	first  map[string]rl.Rectangle
	// places counts the frames each part stood in each of its places.
	places map[string]map[string]int
	told   map[string]bool
	found  []string
	words  int // the frames with words in them
}

func (r *threeRules) begin(window string) {
	if r.places != nil {
		r.sum()
	}
	r.window, r.first = window, map[string]rl.Rectangle{}
	r.places = map[string]map[string]int{}
}

// wrong tells of a fault once for a window.
func (r *threeRules) wrong(key, format string, args ...any) {
	key = r.window + ": " + key
	if r.told[key] {
		return
	}
	r.told[key] = true
	r.found = append(r.found, key+": "+fmt.Sprintf(format, args...))
}

// stands holds a part against where it first stood in the window.
func (r *threeRules) stands(part, when string, at rl.Rectangle) {
	if r.places[part] == nil {
		r.places[part] = map[string]int{}
	}
	r.places[part][fmt.Sprintf("%.0f", at)]++
	first, seen := r.first[part]
	if !seen {
		r.first[part] = at
		return
	}
	if !sameBox(at, first) {
		r.wrong(part+" moved", "%s: at %.1f, not %.1f", when, at, first)
	}
}

// frame looks at the frame now shown.
func (r *threeRules) frame(when string) {
	g, with := r.g, ""
	when = fmt.Sprintf("%s (%s, %d answers)", when, g.exerciseTitle(),
		len(g.q.lesson.Choices))
	if g.q.circle() {
		with = " beside the circle"
		r.stands("the circle", when, g.circleNow().Room)
	}
	r.stands("the staff"+with, when, g.staffBox())
	r.stands("the piano"+with, when, g.pianoRect())
	if g.q.mode == modeBlitz {
		p, _, _ := g.scorePlace(look.Seconds())
		r.stands("the score", when, p.Box)
	}
	for _, p := range g.stage.Popups {
		if !p.Slot {
			continue
		}
		r.words++
		r.stands("the words"+with, when, rl.NewRectangle(p.X,
			p.Y+g.CapHeight(g.TitleFont, p.Size), 0, 0))
		r.clear(when, p, append(g.aroundWords(), g.onStaff()...))
	}
}

// clear tells what the words p lie over, of things.
func (r *threeRules) clear(when string, p effects.Popup, things []placed) {
	inks := p.Inks(&r.g.Kit)
	all := look.Union(inks...)
	screen := rl.NewRectangle(0, 0, look.ScreenWidth, look.ScreenHeight)
	if !inside(all, screen) {
		r.wrong("the words are cut off", "%s: «%s»", when, p.Text)
	}
	for _, t := range things {
		if t.Width <= 0 || !over(all, t.Rectangle) {
			continue
		}
		if slices.ContainsFunc(inks, func(l rl.Rectangle) bool {
			return over(l, t.Rectangle)
		}) {
			r.wrong("the words over "+t.name, "%s: «%s» at %.1f, "+
				"it at %.1f", when, p.Text, all, t.Rectangle)
		}
	}
}

// onStaff is all that is on the staff and round it, with the room of the band
// over every note that can come.
func (g *Game) onStaff() []placed {
	lines, band := g.staffLines(), g.band.Canvas
	out := []placed{{name: "the staff's lines", Rectangle: lines},
		{name: "the band", Rectangle: band}}
	if !look.Touch {
		tall := notation.BandRect(0, 1, 0)
		out = append(out, placed{name: "the band's room",
			Rectangle: rl.NewRectangle(lines.X, lines.Y+
				lines.Height+tall.Y, lines.Width, tall.Height)})
	}
	for _, b := range g.staffNow().Boxes() {
		out = append(out, placed{name: "the notes, the clef or the star",
			Rectangle: b})
	}
	return out
}

// aroundWords is what stands round the words and not on the staff: the
// title, the counters, the back button, the points, the piano with its frame,
// and the answers.
func (g *Game) aroundWords() []placed {
	things := g.thingsNow()
	for _, r := range g.titleInks() {
		things = append(things, placed{name: "the title", Rectangle: r})
	}
	if g.q.mode == modeBlitz {
		things = append(things, placed{name: "the points' room",
			Rectangle: g.pointsRoom()})
	}
	return things
}

// makeWordsClear holds every line that flashes, in the language now chosen,
// against every note asked for in Spel, in both clefs, answered right and
// wrong, and against the titles of all the lessons.
func (r *threeRules) makeWordsClear(tongue *localization.Language) {
	g := r.g
	in := tongue.Name + ", "
	PreviewCombo(g, 5)
	g.q.blitz.Level = len(run.BlitzLadder)
	g.setBlitzLevel()
	g.largeNumbers()
	FitScreen()
	g.beforeFrame()
	g.Tick()
	lines := g.everyWords()
	// the header and the points hang on no note
	around := g.aroundWords()
	for _, p := range lines {
		r.clear(in+"in Spel", p, around)
	}
	if look.Touch {
		// there the words find another place for each note
		some := []string{"Der satt den,", "Rekorden er rett framfor deg,"}
		r.everyNote(in, func(when string) {
			for _, text := range some {
				g.flashWords(g.Tr(text), voice.Style{Size: 52,
					Color: look.Right}, look.Seconds()-2)
				p := g.stage.Popups[len(g.stage.Popups)-1]
				r.clear(in+when, p, g.onStaff())
				g.stage.Popups = nil
			}
		})
		return
	}
	// every line at once: only one that a note comes near is looked at
	boxes := make([]rl.Rectangle, len(lines))
	for i, p := range lines {
		boxes[i] = look.Union(p.Inks(&g.Kit)...)
	}
	strip := look.Union(boxes...)
	r.everyNote(in, func(when string) {
		things := g.onStaff()
		for _, t := range things {
			if over(strip, t.Rectangle) {
				for _, p := range lines {
					r.clear(when, p, things)
				}
				return
			}
		}
	})
}

// everyNote asks each answer of the lesson now open on every root it is asked
// on, in both clefs, answered right, with the bonus round, and wrong.
func (r *threeRules) everyNote(in string, look func(when string)) {
	g := r.g
	for _, bass := range []bool{false, true} {
		g.q.blitz.Bass = bass
		for choice := range g.q.lesson.Choices {
			seen := map[string]bool{}
			for range 40 {
				g.spell(choice, -1)
				key := fmt.Sprint(g.q.Tones)
				if seen[key] {
					continue
				}
				seen[key] = true
				asked := g.q.Question
				for _, right := range []bool{true, false} {
					g.answerFor(asked, right)
					look(fmt.Sprintf("%sbass %v, answer "+
						"%d, right %v, %v", in, bass,
						choice, right, asked.Tones[0]))
				}
			}
		}
	}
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
	g.Voice.Hush()
	g.stage.Clear()
	g.band.Jump()
	g.Tick()
}

// everyWords is each line there is, in the language chosen, as it flashes on
// the screen now shown: the praise at its largest, and dancing.
func (g *Game) everyWords() (out []effects.Popup) {
	for _, text := range voice.Texts(g.Tongue, praise.RankNames,
		run.BlitzLadder) {
		st := voice.Style{Size: 56, Color: look.Ink}
		if strings.HasPrefix(text, "komma ") ||
			strings.HasPrefix(text, "rim ") {
			st.Size, st.Level = 66, 4
		}
		for _, way := range voice.Written(g.Tongue, text,
			praise.RankNames) {
			for _, part := range voice.Parts(way,
				func(part string) bool {
					return g.partFits(way, part, st)
				}) {
				g.stage.Popups = nil
				g.flashWords(part, st, look.Seconds())
				out = append(out, g.stage.Popups...)
			}
		}
	}
	g.stage.Popups = nil
	return out
}

// makeWordsByTitles holds the lines against the title and the counters of
// every lesson, the longest line of each language and one with an accent on
// its first letter among them.
func (r *threeRules) makeWordsByTitles(tongue *localization.Language) {
	g := r.g
	for p, program := range g.Programs {
		if program.Step || program.KeySigs || program.ScaleSteps ||
			program.Kind == drill.KindRhythm || g.rhythmAt(p) {
			continue
		}
		for n, lesson := range program.Lessons {
			g.startLesson(p, n)
			g.largeNumbers()
			g.beforeFrame()
			g.Tick()
			around := g.aroundWords()
			for _, text := range []string{
				"Rekorden er rett framfor deg,",
				"Der satt den,", "ÅÉg"} {
				g.stage.Popups = nil
				g.flashWords(g.Tr(text), voice.Style{Size: 66,
					Level: 4, Color: look.Star},
					look.Seconds())
				for _, w := range g.stage.Popups {
					r.clear(tongue.Name+", "+lesson.Title, w,
						around)
				}
			}
			g.stage.Popups = nil
		}
	}
}

// makeWordsOnPages flashes the longest words on the pages with a staff of
// their own, over their highest notes.
func (r *threeRules) makeWordsOnPages(tongue *localization.Language) {
	g := r.g
	for name, open := range map[string]func(){
		"the ladder": func() { PreviewStep(g, 0) },
		"the signature": func() {
			PreviewKeySig(g, 3, true, false)
		},
		"neste steg": func() { PreviewScaleSteps(g, 1, 5, true, false) },
	} {
		open()
		g.Tick()
		page, _ := g.staffPageNow()
		lines := page.StaffLines()
		for _, text := range []string{"Objectif du jour atteint,",
			"Dagens mål er nådd,"} {
			g.stage.Popups = nil
			g.flashWords(g.Tr(text), voice.Style{Size: 40,
				Color: look.Right}, look.Seconds())
			things := []placed{{name: "the staff's lines",
				Rectangle: lines},
				{name: "the back button", Rectangle: g.Esc}}
			for _, b := range page.StaffBoxes() {
				things = append(things, placed{name: "the notes",
					Rectangle: b})
			}
			for _, w := range g.stage.Popups {
				r.clear(tongue.Name+", "+name, w, things)
				if !look.Touch && name != "the signature" {
					r.stands("the words", name,
						rl.NewRectangle(w.X, w.Y+g.CapHeight(
							g.TitleFont, w.Size), 0, 0))
				}
			}
		}
		if !look.Touch && name != "the signature" {
			r.stands("the staff", name, lines)
		}
	}
	g.stage.Popups = nil
	PreviewHome(g)
}

// threeRulesMade is what TestMain found against the rules, and threeRulesSeen
// in how many places each part stood in each window, and how many frames had
// words in them.
var threeRulesMade, threeRulesSeen []string

// tell hands what was found to TestThreeRules.
func (r *threeRules) tell() {
	r.sum()
	threeRulesMade = append(threeRulesMade, r.found...)
}

// sum writes down the places of the window that is done.
func (r *threeRules) sum() {
	parts := slices.Sorted(maps.Keys(r.places))
	for _, part := range parts {
		frames, most := 0, ""
		for at, n := range r.places[part] {
			if frames += n; n > r.places[part][most] {
				most = at
			}
		}
		threeRulesSeen = append(threeRulesSeen, fmt.Sprintf(
			"%s: %s: %d places in %d frames, most at %s",
			r.window, part, len(r.places[part]), frames, most))
	}
	r.places = nil
}

// makeThreeRules holds the words against all else, in every window and
// language. The rounds themselves are played by makeSteadyStaff.
func makeThreeRules() {
	tr, done, fault := openTracer()
	defer done()
	if fault != "" {
		threeRulesMade = append(threeRulesMade, fault)
		return
	}
	tr.home = "" // nothing is saved
	g := tr.g
	g.TitleFont = widened(g.TitleFont, unionWidth)
	drawLittle()
	windows := rulesWindows()
	now := windows[0]
	p := new(fakePlatform).Platform()
	p.WindowSize = func() (float32, float32) { return now.w, now.h }
	p.DrawScale = func() float32 { return 1 }
	p.Cutout = func() [4]float32 { return now.hole }
	applyPlatform(p)
	r := &threeRules{g: g, told: map[string]bool{}}
	if !look.Touch {
		r.staffHoldsAll()
	}
	defer func() { r.tell() }()
	for _, now = range windows {
		r.begin(now.name)
		FitScreen()
		r.everyLevel()
		for _, tongue := range localization.Languages {
			g.Tongue, g.Progress.Lang = tongue, tongue.Name
			kit.ForgetLines()
			FitScreen()
			tr.now += 100
			r.makeWordsClear(tongue)
			r.makeWordsByTitles(tongue)
			r.makeWordsOnPages(tongue)
		}
	}
}

// everyLevel asks at every level of Spel, and in every lesson, one question
// right and one wrong: from two answers to twelve.
func (r *threeRules) everyLevel() {
	g := r.g
	both := func(when string) {
		for _, right := range []bool{true, false} {
			g.newQuestion()
			g.syncChoiceButtons()
			g.Tick()
			r.frame(when + ", asked")
			g.answerFor(g.q.Question, right)
			r.frame(when + ", answered " + rightOrWrong(right))
		}
	}
	PreviewGame(g)
	for level := range run.BlitzLadder {
		g.q.blitz.Level = level + 1
		g.setBlitzLevel()
		both(fmt.Sprint("level ", level+1))
	}
	for p, program := range g.Programs {
		if program.Step || program.KeySigs || program.ScaleSteps ||
			g.rhythmAt(p) {
			continue
		}
		for n := range program.Lessons {
			g.startLesson(p, n)
			both(fmt.Sprint(program.ID, " ", n+1))
		}
	}
}

// rulesWindows are small, as it opens, as the user has it, and as large as a
// screen; and on a phone each way it is held.
func rulesWindows() []windowShape {
	if look.Touch {
		var all []windowShape
		for _, w := range tableWindows() {
			all = append(all, w.windowShape)
		}
		return all
	}
	return steadyWindows()
}

// phoneBreaks reports whether a fault is one of a phone's narrow screen, that
// the rules do not hold for. The user wants the phone as it is (2026-12-27).
func phoneBreaks(fault string) bool { return look.Touch }

// staffHoldsAll: the Mac's staff is as long as any question of any lesson
// or of free practice needs, whatever is answered.
func (r *threeRules) staffHoldsAll() {
	g := r.g
	for _, kind := range []drill.Kind{drill.KindInterval, drill.KindChord,
		drill.KindScale} {
		all := make([]int, len(drill.Shapes[kind]))
		for i := range all {
			all[i] = i
		}
		for _, inverted := range []bool{false, true} {
			if inverted && kind == drill.KindScale {
				continue // no scale is turned
			}
			need, _ := g.longestStaff(kind, all, inverted)
			if need > layout.MacStaffW {
				r.wrong("the staff is too short", "%v needs %.1f",
					kind, need)
			}
		}
	}
}

// TestThreeRules tells what broke the user's three rules.
func TestThreeRules(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the rules need a window: " + windowSkip)
	}
	for _, s := range threeRulesSeen {
		t.Log(s)
	}
	for _, f := range threeRulesMade {
		if phoneBreaks(f) {
			t.Log(f)
			continue
		}
		t.Error(f)
	}
}
