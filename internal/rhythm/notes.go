package rhythm

import (
	"math"
	"strconv"

	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/notation"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The notes of a rhythm bar, written on one line as rhythm is: heads
// on the line, stems up, beams over each beat. The engraver draws them,
// as it draws the staff's (internal/notation, stem.go); dots and ties
// are drawn here.

// drawRhythmNotes writes bar on strip s: the line, the time
// signature, the notes of each cell where their strokes fall (x),
// and the barlines. line is the line's height, sp a staff space.
func (p *Page) drawRhythmNotes(s rl.Rectangle, bar []int,
	x func(float64) float32, line, sp float32) {
	r := &p.round
	in := float32(look.Pad)
	// the line and the bars lie on whole pixels, as the stems do
	pixels := notation.PixelsUnder(look.ViewCamera())
	thin := pixels.Thick(max(1.5, 0.12*sp))
	left, right := s.X+in, pixels.X(s.X+s.Width-in)
	staff := rl.NewRectangle(left, pixels.Y(line-thin/2), right-left, thin)
	rl.DrawRectangleRec(staff, look.SoftInk)
	line = staff.Y + thin/2

	// the time signature, the stage's: 4 over 4, 6 over 8
	digit := func(d int) string { return "timeSig" + strconv.Itoa(d) }
	over, under := digit(r.stage.Meter.Top), digit(r.stage.Meter.Bottom)
	_, dh := p.Engraver.InkSize(over, sp)
	p.Buffer.Clear()
	p.Engraver.Ink(p.Buffer, over, left+0.6*sp, line-0.15*sp-dh, sp,
		look.Ink)
	p.Engraver.Ink(p.Buffer, under, left+0.6*sp, line+0.15*sp, sp,
		look.Ink)
	p.Buffer.Execute(p.Renderer)

	// barlines: at the end, and inside after each written bar (in 6/8
	// two beats), half way from the last note before it to the beat
	// after
	gapX := (x(1) - x(0)) / 6
	bars := []float32{right - thin}
	per := r.stage.Meter.Beats()
	for b := per; b < drill.RhythmBeats; b += per {
		bars = append(bars, pixels.X(x(float64(b))-gapX))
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
	e, buf := p.Engraver, p.Buffer
	size := notation.Size{Space: sp,
		Pixels: notation.PixelsUnder(look.ViewCamera())}
	buf.Clear()
	stems := make([]notation.Stem, len(c.Notes))
	for i, n := range c.Notes {
		nx := x(b + n.At)
		if n.Head >= drill.HeadRest {
			rest := "restQuarter"
			if n.Head == drill.HeadRest8 {
				rest = "rest8th"
			}
			w, h := e.InkSize(rest, sp)
			e.Ink(buf, rest, nx-w/2, line-h/2, sp, look.Ink)
			continue
		}
		head := "noteheadBlack"
		if n.Head == drill.HeadHalf {
			head = "noteheadHalf"
		}
		w, _ := e.InkSize(head, sp)
		stems[i] = e.Stemmed(buf, head, nx-w/2, line, true, size,
			look.Ink)
		if n.Dot {
			at := rl.NewVector2(stems[i].Right+0.5*sp, line-0.5*sp)
			rl.DrawCircleV(at, 0.2*sp, look.Ink)
		}
		if n.Flag {
			e.Flag(buf, 1, stems[i], size, look.Ink)
		}
		if n.Tie && i+1 < len(c.Notes) {
			drawTie(nx, x(b+c.Notes[i+1].At), line+0.8*sp, sp)
		}
	}
	// the beams, the second under the first
	for level, set := range [][][2]int{c.Beams, c.Beams2} {
		for _, be := range set {
			e.Beam(buf, stems[be[0]], stems[be[1]], level, size,
				look.Ink)
		}
	}
	buf.Execute(p.Renderer)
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
