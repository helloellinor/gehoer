// Package splash draws the app's loading picture, as the web page has it
// (web/loading.js): a puffy staff with a G clef, and G harmonic minor
// climbing up it as the game loads; then one sweep turns the staff into
// the name, and the picture fades from over the game. The web page's
// button (full screen, and the tap that lets the sound start) is not
// needed in an app.
package splash

import (
	"image/color"
	"math"

	"gehoer/internal/bake"
	"gehoer/internal/kit"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/threads"

	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The picture's layout, in units of its own, as on the web page: x from -4
// to 376, y from -46 to 74; y 0 is the top line.
const (
	introSpace = 12  // one staff space
	introEnd   = 370 // where the staff ends: the final barline's outer edge
	introClefX = 4
)

var introView = rl.Rectangle{X: -4, Y: -46, Width: 380, Height: 120}

// introNote is a note of the scale: where its head stands, the accidental
// before it, if any, and where that stands, and the tone it sounds.
type introNote struct {
	x, y float32
	acc  rune
	ax   float32
	midi int
}

// the scale: G A B♭ C D E♭ F♯ G
var introNotes = [...]introNote{
	{60, 36, 0, 0, 67}, {94, 30, 0, 0, 69}, {138, 24, 0xE260, 124, 70},
	{172, 18, 0, 0, 72}, {206, 12, 0, 0, 74}, {250, 6, 0xE260, 236, 75},
	{294, 0, 0xE262, 279, 78}, {328, -6, 0, 0, 79},
}

// The timings of the web page's picture, in seconds.
const (
	introFadeIn = 0.3 // a part fades in
	// at least this between two notes while the game loads; when it is
	// ready they run (RunStep)
	introStep  = 0.16
	introSweep = 0.55 // the staff turns into the name
	introStay  = 0.56 // from the start of the sweep until the game is drawn
	introFade  = 0.35 // the picture fades from over the game
)

// introPart is one part of the picture, as large as all of it: puffed in a
// goroutine of its own, then made a texture on the drawing thread.
type introPart struct {
	px  chan []color.RGBA
	tex rl.Texture2D
	at  float64 // when it was shown; 0 before
}

// Screen is the loading picture, from the first frame until it has faded
// from over the game.
type Screen struct {
	w, h   int     // the parts' size in pixels
	k      float32 // pixels a layout unit
	leland rl.Font // the clef, the notehead and the accidentals
	// sounds a note as it comes; nil before the sound is ready
	play func(midi int)
	// sounds the notes from one to the last, a RunStep apart, as one
	// sound; false when it cannot yet
	run func(from int) bool

	staff, clef, name introPart
	notes             [len(introNotes)]introPart

	want, shown int // the notes due by what is loaded, and shown
	// when the run to the top began, 0 before; its first note, and
	// whether it is one sound
	runAt   float64
	runFrom int
	oneRun  bool
	// the game has loaded: the rest of the scale, then the name
	loaded bool
	// how far the sweep slides the picture, in layout units, to the middle
	shift   float32
	sweepAt float64 // when the sweep began; 0 before
	// when the picture began to fade: from the game's second frame, not
	// its first, which makes the start screen's name and may take longer
	// than all of the fade; 0 before
	fadeAt  float64
	covered bool // the game's first frame is drawn, under the picture
}

// New starts puffing the staff, the clef and the notes, and draws the
// first frame; fit lays the screen out first, as the game does.
func New(fit func()) *Screen {
	look.FollowTheme()
	l := &Screen{leland: rl.LoadFontEx("assets/fonts/Leland/Leland.otf",
		512, []rune{0xE050, 0xE0A2, 0xE260, 0xE262}, 4)}
	fit()
	scale, _ := look.ViewScale()
	l.w = int(introBox(0).Width * scale * look.DrawScale())
	l.h = int(float32(l.w) * introView.Height / introView.Width)
	l.k = float32(l.w) / introView.Width

	depth := float64(introSpace * l.k * 0.35)
	l.staff.px = l.puff(depth, l.paintStaff)
	l.clef.px = l.puff(depth, l.paintClef)
	for i, n := range introNotes {
		l.notes[i].px = l.puff(depth, func(img *rl.Image) {
			l.paintNote(img, n)
		})
	}
	l.Frame()
	return l
}

// paintStaff paints the five lines and the final barline.
func (l *Screen) paintStaff(img *rl.Image) {
	line := float32(introSpace * 0.16)
	for i := float32(0); i < 5; i++ {
		l.fill(img, 0, i*introSpace-line/2, introEnd, line)
	}
	// the barline in Leland's own measures: thin 0.18, thick 0.55, 0.37
	// apart, in staff spaces
	thick := float32(0.55 * introSpace)
	thin := float32(0.18 * introSpace)
	apart := float32(0.37 * introSpace)
	top, height := -line/2, 4*introSpace+line
	l.fill(img, introEnd-thick, top, thick, height)
	l.fill(img, introEnd-thick-apart-thin, top, thin, height)
}

// paintClef paints the G clef, on the G line.
func (l *Screen) paintClef(img *rl.Image) {
	l.glyph(img, 0xE050, introClefX, 3*introSpace)
}

// paintNote paints a note of the scale and its accidental.
func (l *Screen) paintNote(img *rl.Image, n introNote) {
	if n.acc != 0 {
		l.glyph(img, n.acc, n.ax, n.y)
	}
	l.glyph(img, 0xE0A2, n.x, n.y)
}

// introBox is where the picture stands on the canvas, slid by shift layout
// units: 440 CSS pixels wide on a phone (some 860 units) or 84 % of the
// width, whichever is less, in the middle, a little high, as on the web
// page.
func introBox(shift float32) rl.Rectangle {
	w := min(0.84*look.ScreenWidth, 856)
	h := w * introView.Height / introView.Width
	lift := float32(0.12)
	if look.Portrait() {
		lift = 0.18
	}
	return rl.NewRectangle((look.ScreenWidth-w)/2+shift*w/introView.Width,
		look.ScreenHeight*(1-lift)/2-h/2, w, h)
}

// fill paints a rectangle, given in layout units, into a part.
func (l *Screen) fill(img *rl.Image, x, y, w, h float32) {
	rl.ImageDrawRectangleRec(img,
		rl.NewRectangle((x-introView.X)*l.k, (y-introView.Y)*l.k,
			w*l.k, h*l.k),
		rl.White)
}

// glyph paints a glyph of Leland on a baseline at (x, y), in layout units,
// one em four staff spaces. raylib sizes a font by its ascent and descent
// together, which in Leland is 4.024 em, and puts the baseline half way.
func (l *Screen) glyph(img *rl.Image, r rune, x, y float32) {
	fs := 4 * introSpace * l.k * 4.024
	kit.PaintGlyphs(img, l.leland, []rune{r},
		rl.NewVector2((x-introView.X)*l.k, (y-introView.Y)*l.k-fs/2),
		fs)
}

// puff paints a part and puffs it up in metal, depth pixels deep, in a
// goroutine, as the web page does it in a worker of its own.
func (l *Screen) puff(depth float64,
	paint func(img *rl.Image)) chan []color.RGBA {
	done := make(chan []color.RGBA, 1)
	threads.Start(func() {
		done <- l.metal(kit.CoverOf(l.w, l.h, paint), depth)
	})
	return done
}

// metal is a part that covers cover in the name's metal, depth pixels
// deep, smoothed over a twentieth of a staff space.
func (l *Screen) metal(cover []float64, depth float64) []color.RGBA {
	smooth := max(1, int(math.Round(float64(l.k)*0.6)))
	return material.MetalPixels(cover, l.w, l.h, depth, smooth,
		material.HomeMetal)
}

// Loading shows the notes for a share of the loading, from 0 to 1, and
// draws a frame. It does nothing without the picture.
func (l *Screen) Loading(share float64) {
	if l == nil {
		return
	}
	l.want = max(l.want, int(share*float64(len(introNotes))+1e-9))
	l.Frame()
}

// FontsLoaded puffs the name, with the stage's tag after it. logo is the
// name's font, button the tag's.
//
// The name's own font is licensed and not in the repository. Without it
// the name is in the buttons', as on the home screen: the game is not
// shown before there is a name.
func (l *Screen) FontsLoaded(logo, button rl.Font) {
	if l == nil {
		return
	}
	if logo.Texture.ID == 0 {
		logo = button
	}
	n := l.layName(logo, button)
	S := float64(introSpace * l.k)
	letters := l.puff(S*0.6, func(img *rl.Image) {
		l.text(img, n.letters)
	})
	tag := make(chan []color.RGBA, 1)
	threads.Start(func() {
		tag <- l.metal(l.tagCover(n), S*0.35)
	})
	l.name.px = make(chan []color.RGBA, 1)
	threads.Start(func() {
		name, tagPixels := <-letters, <-tag
		for i, c := range tagPixels {
			name[i] = kit.Over(c, name[i])
		}
		l.name.px <- name
	})
	middle := introView.X + introView.Width/2
	l.shift = middle - (n.left+n.tag.X+n.tag.Width)/2
}

// introText is a text in the picture, its upper left corner at (x, y) and
// size high, in layout units.
type introText struct {
	font       rl.Font
	text       string
	x, y, size float32
}

// nameLayout is where the name stands, in layout units.
type nameLayout struct {
	left    float32 // of the clef's ink, where the name begins
	letters introText
	tag     rl.Rectangle // the pill after the name
	stage   introText    // the word in it
}

// layName lays the name out as the game does: a staff space is half the
// height of the «e», the G line a space above the letters' baseline (here
// the bottom line), and the clef as far from the «e» as one letter from
// the next.
func (l *Screen) layName(f, button rl.Font) nameLayout {
	e, h := rl.GetGlyphInfo(f, 'e'), rl.GetGlyphInfo(f, 'h')
	eRec, hRec := rl.GetGlyphAtlasRec(f, 'e'), rl.GetGlyphAtlasRec(f, 'h')
	// layout units a font pixel
	scale := 2 * introSpace / 0.97 / eRec.Height
	clef := rl.GetGlyphInfo(l.leland, 0xE050)
	clefRec := rl.GetGlyphAtlasRec(l.leland, 0xE050)
	cs := 4 * introSpace * 4.024 / float32(l.leland.BaseSize)
	clefLeft := introClefX + float32(clef.OffsetX)*cs
	clefRight := clefLeft + clefRec.Width*cs
	gap := (float32(e.AdvanceX) - float32(e.OffsetX) - eRec.Width +
		float32(h.OffsetX)) * scale
	size := scale * float32(f.BaseSize)
	textX := clefRight + gap - float32(e.OffsetX)*scale
	// on the bottom line
	textY := 4*introSpace - (float32(h.OffsetY)+hRec.Height)*scale
	textRight := textX + rl.MeasureTextEx(f, "ehør", size, 0).X

	// the tag, as the game draws it (kit.DrawCutTag): a pill centred on
	// the top line, the word in the middle of it
	tagSize := float32(1.1 * introSpace)
	wordW := rl.MeasureTextEx(button, kit.Stage, tagSize, 0).X
	tag := rl.Rectangle{X: textRight + 0.6*introSpace,
		Width: wordW + 1.2*introSpace, Height: 1.6 * introSpace}
	tag.Y = -tag.Height / 2
	return nameLayout{
		left:    clefLeft,
		letters: introText{f, "ehør", textX, textY, size},
		tag:     tag,
		stage: introText{button, kit.Stage,
			tag.X + (tag.Width-wordW)/2, -tagSize / 2, tagSize},
	}
}

// text paints t into a part.
func (l *Screen) text(img *rl.Image, t introText) {
	kit.PaintGlyphs(img, t.font, []rune(t.text),
		rl.NewVector2((t.x-introView.X)*l.k, (t.y-introView.Y)*l.k),
		t.size*l.k)
}

// tagCover is the coverage of the tag: a pill with the word cut out.
func (l *Screen) tagCover(n nameLayout) []float64 {
	word := kit.CoverOf(l.w, l.h, func(img *rl.Image) {
		l.text(img, n.stage)
	})
	radius := n.tag.Height / 2
	cover := kit.PillCover(l.w, l.h,
		float64((n.tag.X+radius-introView.X)*l.k),
		float64((n.tag.X+n.tag.Width-radius-introView.X)*l.k),
		float64(-introView.Y*l.k), float64(radius*l.k))
	for i := range cover {
		cover[i] *= 1 - word[i]
	}
	return cover
}

// ready makes a part a texture once its goroutine is done, and gives
// whether it is.
func (p *introPart) ready(w int) bool {
	if p.tex.ID != 0 {
		return true
	}
	if p.px == nil {
		return false
	}
	select {
	case px := <-p.px:
		p.tex = bake.PixelTexture(w, len(px)/w, px)
		rl.SetTextureFilter(p.tex, rl.FilterBilinear)
		return true
	default:
		return false
	}
}

// MarkLoaded tells the picture the game has loaded: the rest of the
// scale, then the name.
func (l *Screen) MarkLoaded() { l.loaded = true }

// Closed tells whether the picture still covers the game: it does until
// the sweep is over, and the start screen's own pictures are ready; until
// then the name stands, as the scale does while it waits for the name. A
// game that has loaded asks it every frame. Once the game is shown the
// picture never closes again.
func (l *Screen) Closed(now float64, ready bool) bool {
	if l.covered {
		return false
	}
	return l.sweepAt == 0 || now < l.sweepAt+introStay || !ready
}

// Frame draws the picture alone, as a frame of its own.
func (l *Screen) Frame() {
	look.FollowTheme()
	now := look.Seconds()
	l.advance(now)
	rl.BeginDrawing()
	rl.ClearBackground(look.Background)
	look.BeginView()
	l.draw(now, 1)
	rl.EndMode2D()
	rl.EndDrawing()
}

// cover is how much the picture covers the game at now, from 1 to 0, and
// whether it is gone. It is asked once a frame, from the first that draws
// the game: that one it covers whole, however long it takes, and the fade
// begins with the next.
func (l *Screen) cover(now float64) (a float32, gone bool) {
	if !l.covered {
		l.covered = true
		return 1, false
	}
	if l.fadeAt == 0 {
		l.fadeAt = now
	}
	t := (now - l.fadeAt) / introFade
	return float32(1 - ease(min(1, t))), t >= 1
}

// DrawOver draws the picture over the game while it fades, and gives
// whether it is gone. All its parts are shown by then (Closed), so there
// is nothing left to advance.
func (l *Screen) DrawOver(now float64) (gone bool) {
	a, gone := l.cover(now)
	if gone {
		l.unload()
		return true
	}
	paper := look.Background
	paper.A = uint8(255 * a)
	rl.DrawRectangleRec(rl.NewRectangle(-look.ScreenWidth,
		-look.ScreenHeight, 3*look.ScreenWidth, 3*look.ScreenHeight),
		paper)
	l.draw(now, a)
	return false
}

// advance shows what has become ready and is due: the staff and the clef
// at once, then the notes in turn, and at last the name.
func (l *Screen) advance(now float64) {
	for _, p := range []*introPart{&l.staff, &l.clef} {
		if p.ready(l.w) && p.at == 0 {
			p.at = now
		}
	}
	if l.staff.at == 0 || l.clef.at == 0 || l.play == nil {
		return // the notes wait for the staff, and for their tones
	}
	if l.loaded {
		l.runUp(now)
	} else {
		l.nextNote(now)
	}
	l.beginSweep(now)
}

// nextNote shows and sounds the scale's next note, when its share of the
// loading is reached and it is ready, in time after the one before it. The
// last one shown rings and stands for as long as the loading takes.
func (l *Screen) nextNote(now float64) {
	due := min(max(1, l.want), len(introNotes))
	i := l.shown
	if i >= due || !l.notes[i].ready(l.w) {
		return
	}
	if i > 0 && now-l.notes[i-1].at < introStep {
		return
	}
	l.notes[i].at = now
	l.play(introNotes[i].midi)
	l.shown++
}

// runUp plays the notes still to come when the game has loaded, evenly,
// a RunStep apart: all of the scale after a quick start, none after a
// slow one. A frame that comes late shows every note it owes.
func (l *Screen) runUp(now float64) {
	if l.shown == len(introNotes) {
		return
	}
	if l.runAt == 0 {
		ready := true
		for i := range l.notes[l.shown:] {
			ready = l.notes[l.shown+i].ready(l.w) && ready
		}
		if !ready || l.shown > 0 &&
			now < l.notes[l.shown-1].at+RunStep {
			return
		}
		l.runAt, l.runFrom = now, l.shown
		l.oneRun = l.run != nil && l.run(l.shown)
	}
	for l.shown < len(introNotes) {
		at := l.runAt + float64(l.shown-l.runFrom)*RunStep
		if at > now {
			return
		}
		l.notes[l.shown].at = at
		if !l.oneRun {
			l.play(introNotes[l.shown].midi)
		}
		l.shown++
	}
}

// beginSweep turns the staff into the name when the game has loaded, the
// last note has had its time and the name is ready.
func (l *Screen) beginSweep(now float64) {
	if !l.loaded || l.sweepAt != 0 || l.shown < len(introNotes) ||
		!l.name.ready(l.w) {
		return
	}
	if now-l.notes[len(l.notes)-1].at >= RunStep {
		l.sweepAt, l.name.at = now, now
	}
}

// draw draws the picture as it stands at now, at the opacity a.
func (l *Screen) draw(now float64, a float32) {
	p := 0.0
	if l.sweepAt > 0 {
		p = sweepEase(min(1, (now-l.sweepAt)/introSweep))
	}
	box := introBox(l.shift * float32(p))
	// the sweeping edge, as a share of the width, from the left
	edge := float32(1 - p)

	// how far a part has faded in, from 0 to 1
	faded := func(q *introPart) float32 {
		return float32(ease(min(1, (now-q.at)/introFadeIn)))
	}
	// the part q from one share of the width to another, rise of the
	// height below its place
	part := func(q *introPart, from, to, rise float32) {
		if q.at == 0 || to <= from {
			return
		}
		tint := rl.White
		tint.A = uint8(255 * (a * faded(q)))
		src := rl.NewRectangle(from*float32(l.w), 0,
			(to-from)*float32(l.w), float32(l.h))
		dst := rl.NewRectangle(box.X+from*box.Width,
			box.Y+rise*box.Height, (to-from)*box.Width, box.Height)
		rl.DrawTexturePro(q.tex, src, dst, rl.Vector2{}, 0, tint)
	}
	part(&l.staff, 0, edge, 0)
	part(&l.clef, 0, 1, 0)
	for i := range l.notes[:l.shown] {
		// a note rises a little as it fades in
		q := &l.notes[i]
		part(q, 0, edge, 0.06*(1-faded(q)))
	}
	if l.sweepAt > 0 {
		part(&l.name, edge, 1, 0)
	}
}

// unload lets the pictures go.
func (l *Screen) unload() {
	parts := []*introPart{&l.staff, &l.clef, &l.name}
	for i := range l.notes {
		parts = append(parts, &l.notes[i])
	}
	for _, p := range parts {
		if p.tex.ID != 0 {
			rl.UnloadTexture(p.tex)
		}
	}
	rl.UnloadFont(l.leland)
}

// ease is the CSS timing «ease», which the web page's fades use.
func ease(t float64) float64 { return cubicBezier(0.25, 0.1, 0.25, 1, t) }

// sweepEase is the web page's sweep: cubic-bezier(.45, 0, .25, 1).
func sweepEase(t float64) float64 { return cubicBezier(0.45, 0, 0.25, 1, t) }

// cubicBezier is a CSS cubic-bezier timing at t: the curve from (0, 0) to
// (1, 1) with the control points (x1, y1) and (x2, y2), its y where its x is t.
func cubicBezier(x1, y1, x2, y2, t float64) float64 {
	at := func(a, b, s float64) float64 {
		return 3*a*s*(1-s)*(1-s) + 3*b*s*s*(1-s) + s*s*s
	}
	lo, hi := 0.0, 1.0
	for range 30 { // x grows with s: halve until s gives t
		s := (lo + hi) / 2
		if at(x1, x2, s) < t {
			lo = s
		} else {
			hi = s
		}
	}
	return at(y1, y2, (lo+hi)/2)
}

// WithSound readies the scale's tones, so none comes late, and has the
// notes sound as they come. It does nothing without the picture.
func (l *Screen) WithSound(p *sound.Player) {
	if l == nil {
		return
	}
	var midis []int
	for _, n := range introNotes {
		midis = append(midis, n.midi)
	}
	run := p.NewRun(midis)
	l.run = func(from int) bool { return run.Play(from, RunStep) }
	for _, n := range introNotes {
		p.Load(n.midi)
		l.Frame() // the staff may come meanwhile
	}
	l.play = p.Play
}
