package menus

import (
	"gehoer/internal/kit"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// drawBeta marks the game as not yet finished: a small tag with the
// stage (kit.Stage) after the name drawn at (x, base) in the given size,
// up by the tops of the letters, as an index stands by a word. When the
// game is finished the tag goes from here and from both loading pictures
// (internal/splash and web/loading.js).
func (p *Home) drawBeta(x, base, size float32) {
	if p.LogoFont.Texture.ID == 0 || p.ClefFont.Texture.ID == 0 {
		return
	}
	r, text, sp := p.betaTag(x, base, size)
	// the staff is rubbed out under the tag, whose edge is soft; then the
	// tag itself: a bubble of metal with the word struck down into it
	paper := look.Background
	if look.Touch {
		paper = look.ButtonFill // the phone's top panel
	}
	round := r.Height / 2
	look.DrawShape(r, look.Corners{round, round, round, round}, paper)
	p.DrawCutTag(kit.Stage, r, text, sp)
}

// betaTag is where the tag of drawBeta stands, how large its text is, and
// the name's staff space, which the tag is measured in.
func (p *Home) betaTag(x, base, size float32) (r rl.Rectangle,
	text, sp float32) {
	parts := p.GehorParts(x, base, size, p.LogoFont, p.ClefFont)
	sp = p.GehorSpace(size)
	ts := look.TextScale()
	text = float32(int(max(11, 1.1*sp/ts)))
	w := p.WidthIn(p.ButtonFont, kit.Stage, text) + 1.2*sp
	h := text*ts + 0.5*sp
	// the letters' top is the staff's top line (base less four spaces)
	r = rl.NewRectangle(parts.Ink.X+parts.Ink.Width+0.6*sp,
		base-4*sp-h/2, w, h)
	if look.Touch && look.Portrait() {
		// upright the stars stand there: as far left of them as the
		// rows stand apart, over the low letters at the end of the
		// name
		info, _ := p.column()
		r.X = min(r.X, info.X-look.Pad-w)
	}
	return r, text, sp
}
