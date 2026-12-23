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

// the scale: G A B♭ C D E♭ F♯ G, at x, with an accidental before some; and
// the tone each sounds
var introNotes = [...]struct {
	x, y float32
	acc  rune
	ax   float32
	midi int
}{
	{60, 36, 0, 0, 67}, {94, 30, 0, 0, 69}, {138, 24, 0xE260, 124, 70},
	{172, 18, 0, 0, 72}, {206, 12, 0, 0, 74}, {250, 6, 0xE260, 236, 75},
	{294, 0, 0xE262, 279, 78}, {328, -6, 0, 0, 79},
}

// The timings of the web page's picture, in seconds.
const (
	introFadeIn = 0.3 // a part fades in
	// from one note of the scale to the next: the app plays them
	introStep  = 0.16
	introWait  = 0.3  // the whole scale stands a moment
	introSweep = 0.55 // the staff turns into the name
	introStay  = 0.56 // from the start of the sweep until the picture goes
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
	ink    rl.Color
	leland rl.Font // the clef, the notehead and the accidentals
	// sounds a note as it comes; nil before the sound is ready
	play func(midi int)

	staff, clef, name introPart
	notes             [len(introNotes)]introPart

	want, shown int // the notes due by what is loaded, and shown
	// the game has loaded: the rest of the scale, then the name
	loaded bool
	// how far the sweep slides the picture, in layout units, to the middle
	shift   float32
	sweepAt float64 // when the sweep began; 0 before
}

// New starts puffing the staff, the clef and the notes, and draws the
// first frame; fit lays the screen out first, as the game does.
func New(fit func()) *Screen {
	look.FollowTheme()
	// a warm grey in the dark, as the web page
	l := &Screen{ink: look.InkFill}
	l.leland = rl.LoadFontEx("assets/fonts/Leland/Leland.otf", 512,
		[]rune{0xE050, 0xE0A2, 0xE260, 0xE262}, 4)
	fit()
	scale, _ := look.ViewScale()
	l.w = int(introBox(0).Width * scale * look.DrawScale())
	l.h = int(float32(l.w) * introView.Height / introView.Width)
	l.k = float32(l.w) / introView.Width

	S := introSpace * l.k
	smooth := max(1, int(math.Round(float64(l.k)*0.6)))
	puff := func(depth float32,
		paint func(img *rl.Image)) chan []color.RGBA {
		return l.puff(paint, float64(S*depth), smooth)
	}
	l.staff.px = puff(0.35, func(img *rl.Image) {
		line := float32(introSpace * 0.16)
		for i := float32(0); i < 5; i++ {
			l.fill(img, 0, i*introSpace-line/2, introEnd, line)
		}
		// the final barline, in Leland's own measures: thin 0.18, thick
		// 0.55, 0.37 apart, in staff spaces
		thick := float32(0.55 * introSpace)
		thin := float32(0.18 * introSpace)
		apart := float32(0.37 * introSpace)
		top, height := -line/2, 4*introSpace+line
		l.fill(img, introEnd-thick, top, thick, height)
		l.fill(img, introEnd-thick-apart-thin, top, thin, height)
	})
	l.clef.px = puff(0.35, func(img *rl.Image) {
		l.glyph(img, 0xE050, introClefX, 3*introSpace) // on the G line
	})
	for i, n := range introNotes {
		l.notes[i].px = puff(0.35, func(img *rl.Image) {
			if n.acc != 0 {
				l.glyph(img, n.acc, n.ax, n.y)
			}
			l.glyph(img, 0xE0A2, n.x, n.y)
		})
	}
	l.Frame()
	return l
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

// puff paints a part and puffs it up in metal like the name
// (material.MetalPixels), in a goroutine, as the web page does it in a
// worker of its own.
func (l *Screen) puff(paint func(img *rl.Image), depth float64,
	smooth int) chan []color.RGBA {
	done := make(chan []color.RGBA, 1)
	threads.Start(func() {
		img := rl.GenImageColor(l.w, l.h, rl.Blank)
		paint(img)
		cols := rl.LoadImageColors(img)
		cover := make([]float64, l.w*l.h)
		for i := range cover {
			cover[i] = float64(cols[i].A) / 255
		}
		rl.UnloadImageColors(cols)
		rl.UnloadImage(img)
		done <- material.MetalPixels(cover, l.w, l.h, depth, smooth,
			material.HomeMetal)
	})
	return done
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

// FontsLoaded puffs the name, as the game lays it, with the stage's tag
// after it: a staff space is half the height of the «e», the G line a
// space above the letters' baseline (here the bottom line), and the clef as
// far from the «e» as one letter from the next. logo is the name's
// font, button the tag's.
//
// The name's own font is licensed and not in the repository. Without it
// the name is in the buttons', as on the home screen: the game is not
// shown before there is a name.
func (l *Screen) FontsLoaded(logo, button rl.Font) {
	if l == nil {
		return
	}
	f := logo
	if f.Texture.ID == 0 {
		f = button
	}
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

	// the tag, as the game draws it (DrawCutTag): a pill centred on the top
	// line with the word cut out of it
	const stage = "alfa"
	tagSize := float32(1.1 * introSpace)
	tagW := rl.MeasureTextEx(button, stage, tagSize, 0).X + 1.2*introSpace
	tagH := float32(1.6 * introSpace)
	tagX := textRight + 0.6*introSpace

	S := float64(introSpace * l.k)
	smooth := max(1, int(math.Round(float64(l.k)*0.6)))
	letters := l.puff(func(img *rl.Image) {
		kit.PaintGlyphs(img, f, []rune("ehør"),
			rl.NewVector2((textX-introView.X)*l.k,
				(textY-introView.Y)*l.k),
			size*l.k)
	}, S*0.6, smooth)
	tag := make(chan []color.RGBA, 1)
	threads.Start(func() {
		words := l.cover(func(img *rl.Image) {
			at := rl.NewVector2(
				(tagX+(tagW-rl.MeasureTextEx(button, stage,
					tagSize, 0).X)/2-introView.X)*l.k,
				(-tagSize/2-introView.Y)*l.k)
			kit.PaintGlyphs(img, button, []rune(stage), at,
				tagSize*l.k)
		})
		// the pill, reckoned, its edge soft over one pixel; the word
		// taken out
		cover := make([]float64, l.w*l.h)
		rad := float64(tagH / 2 * l.k)
		cy := float64(-introView.Y * l.k)
		x0, x1 := float64((tagX+tagH/2-introView.X)*l.k),
			float64((tagX+tagW-tagH/2-introView.X)*l.k)
		for y := 0; y < l.h; y++ {
			for x := 0; x < l.w; x++ {
				px, py := float64(x)+0.5, float64(y)+0.5
				d := math.Hypot(math.Max(0,
					math.Max(x0-px, px-x1)),
					py-cy) - rad
				cover[y*l.w+x] =
					math.Min(1, math.Max(0, 0.5-d)) *
						(1 - words[y*l.w+x])
			}
		}
		tag <- material.MetalPixels(cover, l.w, l.h, S*0.35,
			smooth, material.HomeMetal)
	})
	l.name.px = make(chan []color.RGBA, 1)
	threads.Start(func() {
		px, over := <-letters, <-tag
		for i, c := range over { // the tag over the letters
			a := float64(c.A) / 255
			u := px[i]
			mix := func(top, under uint8) uint8 {
				return uint8(float64(top)*a +
					float64(under)*(1-a) + 0.5)
			}
			px[i] = kit.RGBA8(mix(c.R, u.R), mix(c.G, u.G),
				mix(c.B, u.B), uint8(math.Min(255,
					float64(c.A)+float64(u.A)*(1-a)+0.5)))
		}
		l.name.px <- px
	})
	middle := introView.X + introView.Width/2
	l.shift = middle - (clefLeft+tagX+tagW)/2
}

// cover is the coverage of what paint paints, in a part's size.
func (l *Screen) cover(paint func(img *rl.Image)) []float64 {
	img := rl.GenImageColor(l.w, l.h, rl.Blank)
	paint(img)
	cols := rl.LoadImageColors(img)
	cover := make([]float64, l.w*l.h)
	for i := range cover {
		cover[i] = float64(cols[i].A) / 255
	}
	rl.UnloadImageColors(cols)
	rl.UnloadImage(img)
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
// the sweep is over. A game that has loaded asks it every frame.
func (l *Screen) Closed(now float64) bool {
	return l.sweepAt == 0 || now < l.sweepAt+introStay
}

// Frame draws the picture alone, as a frame of its own.
func (l *Screen) Frame() {
	look.FollowTheme()
	rl.BeginDrawing()
	rl.ClearBackground(look.Background)
	look.BeginView()
	l.draw(look.Seconds())
	rl.EndMode2D()
	rl.EndDrawing()
}

// DrawOver draws the picture over the game while it fades, and gives
// whether it is gone.
func (l *Screen) DrawOver(now float64) (gone bool) {
	t := (now - l.sweepAt - introStay) / introFade
	if t >= 1 {
		l.unload()
		return true
	}
	a := float32(1 - ease(t))
	paper := look.Background
	paper.A = uint8(255 * a)
	rl.DrawRectangleRec(rl.NewRectangle(-look.ScreenWidth,
		-look.ScreenHeight, 3*look.ScreenWidth, 3*look.ScreenHeight),
		paper)
	l.drawWith(now, a)
	return false
}

func (l *Screen) draw(now float64) { l.drawWith(now, 1) }

// drawWith draws the picture at the opacity a: the staff and the clef once
// puffed, the notes in turn, then the sweep.
func (l *Screen) drawWith(now float64, a float32) {
	show := func(p *introPart) bool {
		if !p.ready(l.w) {
			return false
		}
		if p.at == 0 {
			p.at = now
		}
		return true
	}
	lines, clef := show(&l.staff), show(&l.clef)
	if lines && clef && l.play != nil { // the notes wait for their tones
		// the notes come in order, each when its share is reached and
		// it is ready, in time, as the app plays them
		want := max(1, l.want)
		if l.loaded {
			want = len(introNotes)
		}
		if l.shown < min(want, len(introNotes)) &&
			l.notes[l.shown].ready(l.w) &&
			(l.shown == 0 ||
				now-l.notes[l.shown-1].at >= introStep) {
			l.notes[l.shown].at = now
			if l.play != nil {
				l.play(introNotes[l.shown].midi)
			}
			l.shown++
		}
		// the whole scale, and the name ready: a moment, then the sweep
		last := l.notes[len(l.notes)-1].at
		if l.loaded && l.sweepAt == 0 && l.shown == len(introNotes) &&
			l.name.ready(l.w) && now-last > introWait {
			l.sweepAt = now
			l.name.at = now
		}
	}
	p := 0.0
	if l.sweepAt > 0 {
		p = sweepEase(min(1, (now-l.sweepAt)/introSweep))
	}
	box := introBox(l.shift * float32(p))
	// the sweeping edge, as a share of the width, from the left
	edge := float32(1 - p)

	// a part fades in, a note rising a little as it does
	alpha := func(q *introPart) float32 {
		return a * float32(ease(min(1, (now-q.at)/introFadeIn)))
	}
	part := func(q *introPart, from, to, rise float32) {
		if q.at == 0 || to <= from {
			return
		}
		tint := rl.White
		tint.A = uint8(255 * alpha(q))
		src := rl.NewRectangle(from*float32(l.w), 0,
			(to-from)*float32(l.w), float32(l.h))
		dst := rl.NewRectangle(box.X+from*box.Width,
			box.Y+rise*box.Height, (to-from)*box.Width, box.Height)
		rl.DrawTexturePro(q.tex, src, dst, rl.Vector2{}, 0, tint)
	}
	part(&l.staff, 0, edge, 0)
	part(&l.clef, 0, 1, 0)
	for i := range l.notes[:l.shown] {
		q := &l.notes[i]
		part(q, 0, edge,
			0.06*(1-float32(ease(min(1, (now-q.at)/introFadeIn)))))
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
	for _, n := range introNotes {
		p.Load(n.midi)
		l.Frame() // the staff may come meanwhile
	}
	l.play = p.Play
}
