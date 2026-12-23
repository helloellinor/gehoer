package rhythm

import (
	"math"

	"gehoer/internal/drill"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The notes of a rhythm bar, written on one line as rhythm is: heads
// on the line, stems up, beams over each beat. The glyphs are the
// music font's (SMuFL); stems, beams, dots and ties are drawn.

const (
	glyphBlack = 0xE0A4 // noteheadBlack
	glyphHalf  = 0xE0A3 // noteheadHalf
	glyphRest  = 0xE4E5 // restQuarter
	glyphRest8 = 0xE4E6 // rest8th
	glyphFlag  = 0xE240 // flag8thUp
	glyphSig0  = 0xE080 // timeSig0; the digits follow it
)

const noteFontPath = "assets/fonts/Leland/Leland.otf"

// NoteFont is the music font with the glyphs rhythm needs (kept in
// the kit as RhythmFont), loaded the first time it is asked for: the
// game asks under the loading picture, so the first bar written does
// not wait for it.
func (p *Page) NoteFont() rl.Font {
	if p.RhythmFont.Texture.ID != 0 {
		return p.RhythmFont
	}
	runes := []rune{glyphBlack, glyphHalf, glyphRest, glyphRest8,
		glyphFlag}
	for d := rune(0); d < 10; d++ {
		runes = append(runes, glyphSig0+d)
	}
	p.RhythmFont = rl.LoadFontEx(noteFontPath, 256, runes,
		int32(len(runes)))
	rl.SetTextureFilter(p.RhythmFont.Texture, rl.FilterBilinear)
	return p.RhythmFont
}

// noteScale is what a glyph's pixels in the atlas are multiplied by
// when a staff space is sp: a black notehead is one space tall.
func (p *Page) noteScale(sp float32) float32 {
	return sp / rl.GetGlyphAtlasRec(p.NoteFont(), glyphBlack).Height
}

// glyphSize is how wide and tall glyph cp's ink is at space sp.
func (p *Page) glyphSize(cp rune, sp float32) (w, h float32) {
	rec := rl.GetGlyphAtlasRec(p.NoteFont(), cp)
	k := p.noteScale(sp)
	return rec.Width * k, rec.Height * k
}

// drawGlyph draws glyph cp with the top left of its ink at x, y.
func (p *Page) drawGlyph(cp rune, x, y, sp float32, ink rl.Color) {
	f := p.NoteFont()
	k := p.noteScale(sp)
	info := rl.GetGlyphInfo(f, cp)
	at := rl.NewVector2(x-float32(info.OffsetX)*k,
		y-float32(info.OffsetY)*k)
	rl.DrawTextCodepoint(f, cp, at, float32(f.BaseSize)*k, ink)
}

// drawRhythmNotes writes bar on strip s: the line, the time
// signature, the notes of each cell where their strokes fall (x),
// and the barlines. line is the line's height, sp a staff space.
func (p *Page) drawRhythmNotes(s rl.Rectangle, bar []int,
	x func(float64) float32, line, sp float32) {
	r := &p.round
	if p.NoteFont().Texture.ID == 0 {
		return
	}
	in := float32(look.Pad)
	thin := max(1.5, 0.12*sp)
	left, right := s.X+in, s.X+s.Width-in
	staff := rl.NewRectangle(left, line-thin/2, right-left, thin)
	rl.DrawRectangleRec(staff, look.SoftInk)

	// the time signature, the stage's: 4 over 4, 6 over 8
	over, under := rune(r.stage.Meter.Top), rune(r.stage.Meter.Bottom)
	_, dh := p.glyphSize(glyphSig0+over, sp)
	p.drawGlyph(glyphSig0+over, left+0.6*sp, line-0.15*sp-dh, sp,
		look.Ink)
	p.drawGlyph(glyphSig0+under, left+0.6*sp, line+0.15*sp, sp,
		look.Ink)

	// barlines: at the end, and inside after each written bar (in 6/8
	// two beats), half way from the last note before it to the beat
	// after
	gapX := (x(1) - x(0)) / 6
	bars := []float32{right - thin}
	per := r.stage.Meter.Beats()
	for b := per; b < drill.RhythmBeats; b += per {
		bars = append(bars, x(float64(b))-gapX)
	}
	for _, bx := range bars {
		bar := rl.NewRectangle(bx, line-1.5*sp, thin, 3*sp)
		rl.DrawRectangleRec(bar, look.Ink)
	}

	b := 0.0
	for _, c := range bar {
		p.drawCell(drill.Cells[c], b, x, line, sp)
		b += float64(drill.Cells[c].Beats)
	}
}

// drawCell writes one cell whose first beat is b.
func (p *Page) drawCell(c drill.Cell, b float64,
	x func(float64) float32, line, sp float32) {
	headW, headH := p.glyphSize(glyphBlack, sp)
	stemW := max(1.5, 0.13*sp)
	top := line - 3.5*sp // where the stems end
	// stemX is the left edge of note i's stem: on the head's right
	stemX := func(i int) float32 {
		return x(b+c.Notes[i].At) + headW/2 - stemW
	}
	for i, n := range c.Notes {
		nx := x(b + n.At)
		if n.Head >= drill.HeadRest {
			rest := rune(glyphRest)
			if n.Head == drill.HeadRest8 {
				rest = glyphRest8
			}
			w, h := p.glyphSize(rest, sp)
			p.drawGlyph(rest, nx-w/2, line-h/2, sp, look.Ink)
			continue
		}
		head := rune(glyphBlack)
		if n.Head == drill.HeadHalf {
			head = glyphHalf
		}
		p.drawGlyph(head, nx-headW/2, line-headH/2, sp, look.Ink)
		stem := rl.NewRectangle(stemX(i), top, stemW,
			line-0.15*sp-top)
		rl.DrawRectangleRec(stem, look.Ink)
		if n.Dot {
			at := rl.NewVector2(nx+headW/2+0.5*sp, line-0.5*sp)
			rl.DrawCircleV(at, 0.2*sp, look.Ink)
		}
		if n.Flag {
			p.drawGlyph(glyphFlag, stemX(i)+stemW*0.5, top, sp,
				look.Ink)
		}
		if n.Tie && i+1 < len(c.Notes) {
			drawTie(nx, x(b+c.Notes[i+1].At), line+0.8*sp, sp)
		}
	}
	// beams: half a space thick, the second under the first
	for level, set := range [][][2]int{c.Beams, c.Beams2} {
		y := top + float32(level)*0.75*sp
		for _, be := range set {
			from := stemX(be[0])
			beam := rl.NewRectangle(from, y,
				stemX(be[1])+stemW-from, 0.5*sp)
			rl.DrawRectangleRec(beam, look.Ink)
		}
	}
}

// drawTie draws a tie under two heads at x1 and x2: a bow hanging
// from y, thickest in its middle.
func drawTie(x1, x2, y, sp float32) {
	const parts = 16
	x1, x2 = x1+0.2*sp, x2-0.2*sp
	at := func(i int) rl.Vector2 {
		t := float64(i) / parts
		sag := float32(math.Sin(t*math.Pi)) * 0.7 * sp
		return rl.NewVector2(x1+(x2-x1)*float32(t), y+sag)
	}
	for i := 0; i < parts; i++ {
		mid := float32(math.Sin((float64(i) + 0.5) / parts * math.Pi))
		rl.DrawLineEx(at(i), at(i+1), (0.06+0.14*mid)*sp, look.Ink)
	}
}
