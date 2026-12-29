package game

// The notes, for the check that no text lies over another thing
// (overlaps_test.go): every head, accidental, ledger line and stem is
// caught as it is drawn, and the lessons are asked with the highest and the
// lowest notes they have.

import (
	"strings"

	"gehoer/internal/commons"
	"gehoer/internal/kit"
	"gehoer/internal/look"
	"gehoer/internal/notation"
	"gehoer/internal/praise"
	"gehoer/internal/quiz"
	"gehoer/internal/run"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// noteWatch draws as the renderer it holds, and tells where each part of
// the notes stands on the canvas.
type noteWatch struct {
	notation.Renderer
	parts []placed
}

func (w *noteWatch) add(name string, r rl.Rectangle, c rl.Color) {
	if c.A < 10 || r.Width <= 0 || r.Height <= 0 {
		return
	}
	// the staff may be drawn with a camera of its own (BeginStaff)
	m := rl.GetMatrixModelview()
	canvas := func(x, y float32) rl.Vector2 {
		p := rl.Vector2Transform(rl.NewVector2(x, y), m)
		return rl.GetScreenToWorld2D(p, look.ViewCamera())
	}
	a, b := canvas(r.X, r.Y), canvas(r.X+r.Width, r.Y+r.Height)
	w.parts = append(w.parts, placed{name: name,
		Rectangle: rl.NewRectangle(a.X, a.Y, b.X-a.X, b.Y-a.Y)})
}

func (w *noteWatch) DrawLine(a, b rl.Vector2, thick float32, c rl.Color) {
	w.Renderer.DrawLine(a, b, thick, c)
	name := "a ledger line"
	switch {
	case a.X == b.X:
		name = "a stem or barline"
	case b.X-a.X > notation.StaffSpacesToPixels(6):
		return // the staff's own (thingsNow)
	}
	w.add(name, rl.NewRectangle(min(a.X, b.X)-thick/2,
		min(a.Y, b.Y)-thick/2, max(a.X-b.X, b.X-a.X)+thick,
		max(a.Y-b.Y, b.Y-a.Y)+thick), c)
}

func (w *noteWatch) DrawGlyph(f rl.Font, glyph rune, at rl.Vector2,
	size float32, c rl.Color) {
	w.Renderer.DrawGlyph(f, glyph, at, size, c)
	name := "a note"
	switch {
	case glyph >= 0xE050 && glyph < 0xE080: // SMuFL's clefs
		name = "the clef"
	case glyph >= 0xE260 && glyph < 0xE270:
		name = "an accidental"
	}
	ink := kit.Written{Font: f, Text: string(glyph), X: at.X, Y: at.Y,
		Size: size, Colour: c}.Ink()
	w.add(name, ink, c)
}

// farNotes asks every kind of question with its highest notes and its
// lowest, answered right and wrong, while the longest words flash.
func (g *Game) farNotes(draw func(at string)) {
	for p, program := range g.Programs {
		if program.Step || program.KeySigs ||
			strings.HasPrefix(program.ID, "rytme") {
			continue // without notes, or on pages of their own
		}
		// the last lesson has all that the others have
		g.startLesson(p, len(program.Lessons)-1)
		g.askedFar("in "+program.ID, draw)
	}
	PreviewCombo(g, 5)
	g.askedFar("in Spel", draw)
	g.q.blitz.Level = 9
	g.setBlitzLevel()
	g.askedFar("at a high level", draw)
}

// askedFar asks the question now open with its highest and lowest notes.
func (g *Game) askedFar(where string, draw func(at string)) {
	if g.Screen != commons.ScreenExercise {
		return
	}
	for _, name := range []string{"high notes ", "low notes "} {
		for _, right := range []bool{true, false} {
			g.newQuestion()
			high, low := g.farthest() // in this one's clef
			if g.q.Question = high; name[0] == 'l' {
				g.q.Question = low
			}
			if g.q.traits.NoteNames {
				g.nameButtons()
			}
			g.q.unlockAt = 0
			lives := g.q.blitz.Lives
			at := name + where
			if right {
				g.answer(g.q.Choice)
			} else {
				at += ", wrong"
				g.answer((g.q.Choice + 1) %
					len(g.q.lesson.Choices))
			}
			g.q.blitz.Lives = lives
			g.largeNumbers()
			FitScreen()
			for _, said := range []string{"No fekk du ein 5-ar!",
				"Strålande!"} {
				g.stage.Popups = nil
				// written to its end
				g.flashWords(g.Tr(said), voice.Style{Size: 66,
					Color: look.Star, Level: 4},
					look.Seconds()-0.8)
				g.beforeFrame()
				draw(at)
			}
			g.stage.Clear()
		}
	}
}

// farthest is the question with the highest note and the one with the
// lowest, of many drawn.
func (g *Game) farthest() (high, low quiz.Question) {
	for n := range 60 {
		g.spell(n%len(g.q.lesson.Choices), -1)
		q := g.q.Question
		if n == 0 {
			high, low = q, q
		}
		top := func(q quiz.Question) int {
			return q.Tones[len(q.Tones)-1].Diatonic
		}
		if top(q) > top(high) {
			high = q
		}
		if q.Tones[0].Diatonic < low.Tones[0].Diatonic {
			low = q
		}
	}
	return high, low
}

// everyLine flashes each line there is, in each of its ways, over an answer
// in Spel, with the star to win there and then a wrong one: which way is
// said in the scenes is left to chance. With leads it is only what goes
// before a name.
func (g *Game) everyLine(leads bool, draw func(at string)) {
	texts := voice.Texts(g.Tongue, praise.RankNames, run.BlitzLadder)
	for _, wrong := range []bool{false, true} {
		PreviewCombo(g, 5)
		if wrong {
			PreviewGameWrong(g)
		} else {
			PreviewGameRight(g)
		}
		g.largeNumbers()
		FitScreen()
		for _, text := range texts {
			lead := strings.HasPrefix(text, "komma ") ||
				strings.HasPrefix(text, "rim ")
			if leads && !lead || wrong && lead {
				continue
			}
			st := voice.Style{Size: 40, Color: look.Ink}
			if lead {
				st.Size, st.Level = 56, 4 // as a new record
			}
			for _, way := range voice.Written(g.Tongue, text,
				praise.RankNames) {
				g.flashParts(way, st, draw)
			}
		}
		g.stage.Clear()
	}
}

// flashParts flashes text part by part, each written to its end.
func (g *Game) flashParts(text string, st voice.Style, draw func(at string)) {
	for _, part := range voice.Parts(text, func(part string) bool {
		return g.partFits(text, part, st)
	}) {
		g.Voice.Hush()
		g.stage.Popups = nil
		g.flashWords(part, st, look.Seconds()-5)
		g.stage.Hold(20)
		draw("the line " + part)
	}
}
