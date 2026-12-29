package game

// The score stands still. It is followed frame by frame as points come, as
// digits are added and at the end of a run: neither its box, its note, its
// digits nor what stands beside it may move or change size. It needs a
// window, and TestMain makes it.
//
// SCORETRACE=<file> writes down every part in every frame.

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"gehoer/internal/chips"
	"gehoer/internal/kit"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// steadyScoreMade is what TestMain found wrong.
var steadyScoreMade []string

// scoreRise is points that come while the score is watched.
type scoreRise struct {
	from   int
	points []int // one answer after another
	every  int   // so many frames apart
	combo  int
	stars  int
}

var scoreRises = []scoreRise{
	{940, []int{50, 50}, 40, 1, 7},
	{9970, []int{100}, 40, 2, 48},
	{99900, []int{250}, 60, 5, 312},
	{103480, []int{200, 250, 2500}, 6, 4, 312}, // fast answers
}

// frameParts are where the parts of a frame stand, by name: x, y, width
// and height, or for a digit its middle, its top and its size.
type frameParts map[string][4]float32

// scoreFollower compares each frame with the first of its kind.
type scoreFollower struct {
	what  string // the window and the rise
	first frameParts
	moved map[string]string // the first move of each part
	trace strings.Builder
}

func (s *scoreFollower) begin(what string) {
	s.what, s.first = what, frameParts{}
}

func (s *scoreFollower) frame(n int, now frameParts) {
	for name, at := range now {
		fmt.Fprintf(&s.trace, "%s\t%d\t%s\t%.2f\n", s.what, n, name, at)
		was, seen := s.first[name]
		if !seen {
			s.first[name] = at
			continue
		}
		most := float32(0)
		for i := range at {
			most = max(most, at[i]-was[i], was[i]-at[i])
		}
		key := s.what + ": " + name
		if most > 0.01 && s.moved[key] == "" {
			s.moved[key] = fmt.Sprintf("frame %d, %.1f to %.1f", n,
				was, at)
		}
	}
}

// watchScore follows the score in each window, and lists what moved.
func watchScore() (found []string) {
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
	drawLittle()
	now := 10.0
	seconds, frame := look.Seconds, look.FrameSeconds
	defer func() {
		look.Seconds, look.FrameSeconds = seconds, frame
		kit.OnWritten(nil)
		wantsBack = false // as before a game was played
	}()
	look.Seconds = func() float64 { return now }
	look.FrameSeconds = func() float32 { return 1.0 / 60 }

	s := scoreFollower{moved: map[string]string{}}
	kit.OnWritten(nil)
	for _, window = range tableWindows() {
		FitScreen()
		for _, r := range scoreRises {
			PreviewGame(g)
			g.streak = [...]int{0, 0, 3, 6, 10, 15}[r.combo]
			j := &g.juice
			j.Score, j.shown = r.from, float32(r.from)
			j.Best, g.Progress.Stars = r.from, r.stars
			s.begin(window.name + ", from " + strconv.Itoa(r.from))
			for n := range r.every*len(r.points) + 60 {
				i := n / r.every
				if n%r.every == 0 && i < len(r.points) {
					j.Score += r.points[i]
				}
				now += 1.0 / 60
				g.beforeFrame()
				g.Tick()
				s.frame(n, g.scoreParts())
			}
		}
		// the boards that end a run count up
		over := func(g *Game) { PreviewGame(g); PreviewGameOver(g) }
		counted := func(w kit.Written) bool {
			return w.Font.Texture.ID == g.BigFont.Texture.ID
		}
		for name, end := range map[string]func(*Game){
			"the game's end": over, "a lesson's end": PreviewResult,
		} {
			end(g)
			g.board.Result.Run.Score = overlapScore
			g.board.Show(g.board.Result, now)
			s.begin(window.name + ", " + name)
			for n := range 60 {
				now += 1.0 / 60
				s.frame(n, digitsDrawn(g.Draw, counted))
			}
		}
	}
	if f := os.Getenv("SCORETRACE"); f != "" {
		os.WriteFile(f, []byte(s.trace.String()), 0o644)
	}
	for part, how := range s.moved {
		found = append(found, part+": "+how)
	}
	slices.Sort(found)
	return found
}

// digitsDrawn is where each digit of a number stands as draw draws it,
// counted from the right, by its middle: a 1 may be narrower than a 0. Only
// what is asked for counts, and of a number written many times, for its
// outline, the last.
func digitsDrawn(draw func(), counts func(kit.Written) bool) frameParts {
	var at [][4]float32
	kit.OnWritten(func(w kit.Written) {
		if _, err := strconv.Atoi(w.Text); err != nil || !counts(w) {
			return
		}
		x := w.X
		for _, r := range w.Text {
			wide := kit.Measure(w.Font, string(r), w.Size)
			at = append(at, [4]float32{x + wide/2, w.Y, 0, w.Size})
			x += wide
		}
	})
	draw()
	kit.OnWritten(nil)
	f := frameParts{}
	for n := 1; n <= len(at); n++ {
		d := at[len(at)-n]
		if n > 1 && d[0] >= at[len(at)-n+1][0] {
			break // the end of the number written before
		}
		f["digit "+strconv.Itoa(n)] = d
	}
	return f
}

// ofRect is r as a frame's part.
func ofRect(r rl.Rectangle) [4]float32 {
	return [4]float32{r.X, r.Y, r.Width, r.Height}
}

// scoreShown notes where the score stands, and its digits as draw draws them.
func (g *Game) scoreShown(f frameParts, p chips.ScorePlace, draw func()) {
	f["the box"] = ofRect(p.Box)
	f["the note"] = [4]float32{p.Note.X, p.Note.Y}
	maps.Copy(f, digitsDrawn(draw, func(w kit.Written) bool {
		return inside(w.Ink(), p.Box)
	}))
}

// TestSteadyScore tells what watchScore found.
func TestSteadyScore(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the score needs a window: " + windowSkip)
	}
	for _, f := range steadyScoreMade {
		t.Error(f)
	}
}
