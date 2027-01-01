package game

import (
	"slices"

	"gehoer/internal/commons"
	"gehoer/internal/effects"
	"gehoer/internal/kit"
	"gehoer/internal/look"
	"gehoer/internal/piano"
	"gehoer/internal/voice"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Where there is a piano, the words that flash are burnt into the wood in
// front of its keys (effects/burn.go), so they never come over the staff. All
// have one line and nearly one size there; a line too long for that comes in
// parts.

// The measures of the words in the wood, as shares of its height but for
// woodWide, which is of its width.
const (
	woodCaps = 0.64  // a capital's height
	woodMid  = 0.465 // the middle of the capitals: a «g» hangs under
	woodAir  = 0.02  // the least over an accent and under a tail
	woodWide = 0.94
	// A text may be made this much smaller to stand whole, as a share of
	// the size it has with room enough; and where the wood is high, as on
	// a phone held upright, till its capitals are woodReadable units
	// high. A longer one is parted.
	woodLeast    = 0.8
	woodReadable = 20
)

// woodNow is the front of the piano on the screen now open, and whether it
// has one.
func (g *Game) woodNow() (rl.Rectangle, bool) {
	switch g.Screen {
	case commons.ScreenExercise:
		return piano.Front(g.pianoRect()), true
	case commons.ScreenScaleSteps:
		return g.nextstepPage.Wood(), true
	}
	return rl.Rectangle{}, false
}

// woodSize is how large text stands in the wood, and whether it reads well
// there on its one line. Without a window nothing can be measured, and it
// does.
func (g *Game) woodSize(text string, wood rl.Rectangle) (size float32,
	reads bool) {
	f := g.TitleFont
	if f.Texture.ID == 0 || wood.Height <= 0 {
		return 1, true
	}
	full := wood.Height * woodCaps / g.CapHeight(f, 1)
	ink := g.inkOf(text, 1)
	// an accent over a capital, with a tail in the same words
	tall := max(ink.Height, g.CapHeight(f, 1))
	size = min(full, wood.Height*(1-2*woodAir)/tall,
		wood.Width*woodWide/ink.Width)
	// on a tablet the piano is narrow, and a unit larger to the eye
	least := min(woodReadable, wood.Width/36)
	return size, size >= woodLeast*full || g.CapHeight(f, size) >= least
}

// inkOf is the box round the ink of text written at a size from (0, 0).
func (g *Game) inkOf(text string, size float32) rl.Rectangle {
	return kit.Written{Font: g.TitleFont, Text: text,
		Size: size * look.TextScale()}.Ink()
}

// fitsWood reports whether text reads well on one line in the wood.
func (g *Game) fitsWood(text string, wood rl.Rectangle) bool {
	_, reads := g.woodSize(text, wood)
	return reads
}

// flashOnWood burns p into the wood.
func (g *Game) flashOnWood(p effects.Popup, wood rl.Rectangle) {
	p.Slot, p.Wood = true, wood
	p.Size, _ = g.woodSize(p.Text, wood)
	mid := rl.NewVector2(wood.X+wood.Width/2, wood.Y+wood.Height/2)
	if f := g.TitleFont; f.Texture.ID != 0 {
		ink, air := g.inkOf(p.Text, p.Size), wood.Height*woodAir
		// how far the ink reaches over where the capitals begin, and
		// under it
		over := g.CapOffsetIn(f, p.Size) - ink.Y
		under := ink.Height - over
		top := wood.Height*woodMid - g.CapHeight(f, p.Size)/2
		top = max(min(top, wood.Height-air-under), air+over)
		p.X, p.Y = mid.X-ink.Width/2, wood.Y+top
	}
	g.stage.Flash(p, mid, &g.Kit)
}

// keepOnWood has the words follow the piano, when the phone turns or the
// window has a new shape while they stand there. They go on from where they
// were; what no longer fits comes in parts for the time that is left.
func (g *Game) keepOnWood() {
	i := slices.IndexFunc(g.stage.Popups,
		func(p effects.Popup) bool { return p.Wood.Height > 0 })
	if i < 0 {
		return
	}
	p := g.stage.Popups[i]
	wood, ok := g.woodNow()
	if !ok || wood == p.Wood || g.stage.CarryBurnt(wood) {
		return
	}
	if p.Cut > 0 || g.fitsWood(p.Text, wood) {
		g.flashOnWood(p, wood)
		return
	}
	st := g.flashing.style
	st.Part = false
	g.flashSaid(p.Text, st, p.At, p.Hold)
}

// smallNext sets whether the next digit typed is the small interval (V), and
// has the wood say so.
func (g *Game) smallNext(on bool) {
	if on == g.minorPending {
		return
	}
	g.minorPending = on
	if !on {
		g.stage.Fade(look.Seconds())
		return
	}
	g.flashWords(g.Tr("vesle ..."), voice.Style{Color: look.Muted,
		Size: 26}, look.Seconds())
	g.stage.Hold(smallStands)
}

// smallStands is how long «vesle ...» stands at most, in seconds: till the
// digit is typed.
const smallStands = 60
