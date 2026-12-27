package game

// French is never turned word by word: a text nobody has written in it is
// shown in nynorsk. So every scene of the game is played in French here,
// and each text that had none is told of. It needs a window: TestMain
// makes it.

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"gehoer/internal/commons"
	"gehoer/internal/kit"
	"gehoer/internal/localization"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// frenchScreensMade is what TestMain found wrong.
var frenchScreensMade []string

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

	in := ""
	localization.OnMissedFrench(func(s string) {
		found = append(found, in+": no French for "+s)
	})
	defer localization.OnMissedFrench(nil)
	g.Tongue, g.Progress.Lang = localization.French, "français"
	kit.ForgetLines()
	for _, s := range scenes {
		in = s.name
		s.set(g)
		for end := now + min(s.plays, 1.5); now < end; now += step {
			FitScreen()
			if g.Screen == commons.ScreenExercise {
				g.syncChoiceButtons()
				g.renderPiano()
			}
			g.Update()
			g.Draw()
		}
		if g.Tongue != localization.French {
			return append(found, in+" is not played in French")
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

// A player who has chosen a language keeps it, whatever the phone says; one
// who has not gets the phone's, and a French one French.
func TestLanguageAtStart(t *testing.T) {
	yes := func() bool { return true }
	for _, c := range []struct {
		chosen string
		want   *localization.Language
	}{
		{"", localization.French},
		{"nynorsk", localization.Nynorsk},
		{"english", localization.English},
		{"français", localization.French},
	} {
		got := tongueAtStart(c.chosen, Platform{SystemFrench: yes})
		if got != c.want {
			t.Errorf("chosen %q on a French phone: %s, want %s",
				c.chosen, got.Name, c.want.Name)
		}
	}
	got := tongueAtStart("français", Platform{SystemEnglish: yes})
	if got != localization.French {
		t.Errorf("French chosen on an English phone: %s", got.Name)
	}
}
