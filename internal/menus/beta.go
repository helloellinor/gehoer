package menus

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// beta marks the game as not yet finished: a small tag after the name, in
// the staff's ink with letters in the paper's colour,
// on the home screen. Set it to false and the tag is gone; nothing else
// depends on it.
const beta = true

// stage is what the tag says: how far the game has come
const stage = "alfa"

// drawBeta draws the tag after the name drawn at (x, base) in the given
// size: up by the tops of the letters, as an index stands by a word.
func (p *Home) drawBeta(x, base, size float32) {
	if !beta || p.LogoFont.Texture.ID == 0 || p.ClefFont.Texture.ID == 0 {
		return
	}
	parts := p.GehorParts(x, base, size, p.LogoFont, p.ClefFont)
	sp := p.GehorSpace(size)
	ts := look.TextScale()
	text := float32(int(max(11, 1.1*sp/ts)))
	w := p.WidthIn(p.ButtonFont, stage, text) + 1.2*sp
	h := text*ts + 0.5*sp
	// the letters' top is the staff's top line (base less four spaces)
	r := rl.NewRectangle(parts.Ink.X+parts.Ink.Width+0.6*sp,
		base-4*sp-h/2, w, h)
	if look.Touch && look.Portrait() {
		// upright the stars stand there: as far left of them as the
		// rows stand apart, over the low letters at the end of the
		// name
		info, _ := p.column()
		r.X = min(r.X, info.X-look.Pad-w)
	}
	// the staff is rubbed out under the tag, so the paper shows through its
	// letters; then the tag: the bubble with the word cut out of it, the
	// whole puffed as the name is
	paper := look.Background
	if look.Touch {
		paper = look.ButtonFill // the phone's top panel
	}
	look.DrawShape(r, look.Corners{h / 2, h / 2, h / 2, h / 2}, paper)
	p.DrawCutTag(stage, r, text, sp)
}
