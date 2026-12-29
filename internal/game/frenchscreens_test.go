package game

// French is never turned word by word: a text nobody has written in it is
// shown in nynorsk. English and bokmål are, and a word their lists do not
// have is shown in nynorsk. So every page of the game is played here in the
// three languages, and each text and word that was left is told of. It needs
// a window: TestMain makes it.

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"gehoer/internal/commons"
	"gehoer/internal/kit"
	"gehoer/internal/localization"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// frenchScreensMade is what TestMain found wrong.
var frenchScreensMade []string

// emptyPages are pages as a new player meets them. They come first, before
// a scene has filled them.
var emptyPages = []scene{
	{"home, new", PreviewHome, 0.2},
	{"statistics, new", func(g *Game) {
		g.Screen = commons.ScreenStats
	}, 0.2},
	{"collection, new", func(g *Game) {
		g.Screen = commons.ScreenCollection
	}, 0.2},
}

// otherPages are those the scenes leave out.
var otherPages = []scene{
	{"the circle's lessons", PreviewCircleList, 0.2},
	{"weekly test", PreviewWeeklyTest, 0.3},
	{"degree, the way home", PreviewDegreeWay, 0.5},
	{"circle, compared", func(g *Game) { PreviewCircleCompare(g, 1) }, 0.5},
	{"the game, the last life", PreviewGameLastWrong, 0.5},
	{"the game's end, a record near", PreviewGameOverShort, 1},
}

// makeFrenchScreens plays the scenes in one window.
func makeFrenchScreens() (found []string) {
	window := tableWindows()[0]
	p := new(fakePlatform).Platform()
	p.WindowSize = func() (float32, float32) { return window.w, window.h }
	p.DrawScale = func() float32 { return 1 }
	p.Cutout = func() [4]float32 { return window.hole }
	p.ScreenCorner = func() float32 { return window.corner }
	g, done, fault := hiddenGame(p)
	defer done()
	if fault != "" {
		return []string{fault}
	}
	const step = 0.05
	now := 10.0
	seconds, frame, pointer := look.Seconds, look.FrameSeconds, look.Pointer
	defer func() {
		look.Seconds, look.FrameSeconds = seconds, frame
		look.Pointer = pointer
		wantsBack = false // as before a game was played
		kit.ForgetLines()
	}()
	look.Seconds = func() float64 { return now }
	look.FrameSeconds = func() float32 { return step }
	look.Pointer = func() rl.Vector2 { return rl.NewVector2(-1, -1) }

	if !lineAsBroken(g) {
		found = append(found, "a broken line is looked up once more")
	}
	in := ""
	localization.OnMissedFrench(func(s string) {
		found = append(found, in+": no French for "+s)
	})
	defer localization.OnMissedFrench(nil)
	localization.OnMissedWords(func(l *localization.Language, text,
		word string) {
		found = append(found, fmt.Sprintf(
			"%s: «%s» in «%s» is not %s", in, word, text, l.Label))
	})
	defer localization.OnMissedWords(nil)
	// French last: its titles are measured after
	for _, tongue := range []*localization.Language{localization.Bokmal,
		localization.English, localization.French} {
		// nothing said in the language before is left to flash
		g.Voice.Hush()
		g.stage.Clear()
		g.Tongue, g.Progress.Lang = tongue, tongue.Name
		kit.ForgetLines()
		for _, s := range append(slices.Clone(emptyPages),
			append(slices.Clone(scenes), otherPages...)...) {
			in = s.name
			s.set(g)
			end := now + min(s.plays, 1.5)
			for ; now < end; now += step {
				FitScreen()
				if g.Screen == commons.ScreenExercise {
					g.syncChoiceButtons()
					g.renderPiano()
				}
				g.Update()
				g.Draw()
			}
			if g.Tongue != tongue {
				return append(found, in+" is not played in "+
					tongue.Label)
			}
		}
	}
	for _, window = range tableWindows() {
		if window.name == "a tablet, lying" {
			continue // too narrow for the titles of every language
		}
		for _, title := range frenchTitles(g) {
			found = append(found, window.name+": "+title)
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}

// lineAsBroken reports whether an English text broken into lines is drawn
// as it was: the word «no» alone on a line is nynorsk for «now» too.
func lineAsBroken(g *Game) bool {
	was := g.Tongue
	defer func() { g.Tongue = was; kit.ForgetLines() }()
	g.Tongue = localization.English
	kit.ForgetLines()
	const size, first, second = 20, "yes", "no"
	drawn := func(draw func()) []byte {
		t := rl.LoadRenderTexture(200, 100)
		defer rl.UnloadRenderTexture(t)
		rl.BeginTextureMode(t)
		rl.ClearBackground(rl.White)
		draw()
		rl.EndTextureMode()
		img := rl.LoadImageFromTexture(t.Texture)
		defer rl.UnloadImage(img)
		return bytes.Clone(unsafe.Slice((*byte)(img.Data), 200*100*4))
	}
	// too narrow for two words
	broken := drawn(func() {
		g.Wrapped(first+" "+second, 5, 5, size, 1, rl.Black)
	})
	want := drawn(func() {
		kit.DrawLetters(g.TextFont, first, 5, 5, size, rl.Black)
		kit.DrawLetters(g.TextFont, second, 5,
			5+size*1.3*look.TextScale(), size, rl.Black)
	})
	return bytes.Equal(broken, want)
}

// frenchTitles lists the lessons whose French title does not end short of
// what stands to its right, however small it is written.
func frenchTitles(g *Game) (found []string) {
	PreviewLesson(g)
	FitScreen()
	g.Update()
	g.Draw() // where the status stands
	for p, program := range g.Programs {
		if program.Step || program.KeySigs ||
			strings.HasPrefix(program.ID, "rytme") {
			continue // pages of their own, with no status
		}
		for n, lesson := range program.Lessons {
			g.program, g.lessonNo, g.q.lesson = p, n, lesson
			title := g.lessonTitle()
			if over := titleOver(g, title); over > 0 {
				found = append(found, fmt.Sprintf(
					"%.0f too wide: %s", over, g.Tr(title)))
			}

		}
	}
	return found
}

// TestFrenchScreens tells what makeFrenchScreens found.
func TestFrenchScreens(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the screens need a window: " + windowSkip)
	}
	for _, f := range frenchScreensMade {
		t.Error(f)
	}
}
