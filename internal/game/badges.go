package game

import (
	"fmt"
	"gehoer/internal/control"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// drawStarOf draws the star by a count of n stars: empty while there are
// none, as a ball is a ring until it is won.
func drawStarOf(cx, cy, r float32, n int) {
	material.DrawSugarStar(cx, cy, r*1.12, n > 0)
}

// starChipRect is the star box fitted to what is in it, with the common gap
// on each side and room for its corner curve; its right edge stays put.
func (g *core) starChipRect(b control.Button) rl.Rectangle {
	w := g.WidthIn(g.DigitFont, fmt.Sprint(g.progress.Stars), 30) + 2*18 + 12
	right := b.Rect.X + b.Rect.Width
	r := b.Rect
	r.Width = w + 2*look.Pad + max(b.Corners[1], b.Corners[2])*(1-0.7071)
	r.X = right - r.Width
	return r
}

// listenBubble draws «Lytt» before a title whose text is drawn at y in
// font f at size, its left edge at x, and gives how much room it takes
// with the gap after it. It is drawn as a chosen setting is in Kommunikator
// (Prikkord): the word in the dot font, in a frame of dots round
// its letters, the same air on every side; in the ink's colour, white in
// the dark.
func (g *core) listenBubble(x, y float32, f rl.Font, size float32) float32 {
	ts, dot, w, h := g.listenBubbleSize(f, size)
	mid := y + g.CapOffsetIn(f, size) + g.CapHeight(f, size)/2
	frame := rl.NewRectangle(x+dot/2, mid-h/2+dot/2, w-dot, h-dot)
	drawDotFrame(frame, dot, dot, look.Ink)
	// the letters' ink in the middle of the frame
	df := g.DigitFont
	top := mid - (g.CapHeight(df, ts)+g.Descent(df, "Lytt", ts))/2
	g.TextIn(df, "Lytt", x+dot*1.5-g.InkLeft(df, "Lytt", ts), top-g.CapOffsetIn(df, ts), ts, look.Ink)
	return w + g.CapHeight(f, size)*0.5
}

// listenBubbleSize is the text size, the dots' spacing, and the width and
// height of the «Lytt» frame before a title in font f at size.
func (g *core) listenBubbleSize(f rl.Font, size float32) (ts, dot, w, h float32) {
	df := g.DigitFont
	// its capitals as tall as the title's: the word stands as large as it
	ts = size * g.CapHeight(f, size) / max(1, g.CapHeight(df, size))
	dot = g.CapHeight(df, ts) * 0.3
	inkW := g.WidthIn(df, "Lytt", ts) - g.InkLeft(df, "Lytt", ts)
	inkH := g.CapHeight(df, ts) + g.Descent(df, "Lytt", ts)
	// a dot's air round the letters, then the dots, half a dot each side
	return ts, dot, inkW + 3*dot, inkH + 3*dot
}

// drawDotFrame draws a rounded frame of round dots along r's edge, step
// apart, its corners of the given radius.
func drawDotFrame(r rl.Rectangle, step, radius float32, color rl.Color) {
	radius = min(radius, r.Width/2, r.Height/2)
	straightW, straightH := r.Width-2*radius, r.Height-2*radius
	arc := float32(math.Pi) / 2 * radius
	total := 2*straightW + 2*straightH + 4*arc
	n := max(4, int(total/step+0.5))
	step = total / float32(n) // the dots evenly round, none doubled where it closes
	at := func(d float32) rl.Vector2 {
		// along the top, round the top right corner, down the right, and so on
		segs := []float32{straightW, arc, straightH, arc, straightW, arc, straightH, arc}
		for i, l := range segs {
			if d > l {
				d -= l
				continue
			}
			t := d / max(l, 0.0001)
			cx := [4]float32{r.X + r.Width - radius, r.X + r.Width - radius, r.X + radius, r.X + radius}
			cy := [4]float32{r.Y + radius, r.Y + r.Height - radius, r.Y + r.Height - radius, r.Y + radius}
			switch i {
			case 0:
				return rl.NewVector2(r.X+radius+t*straightW, r.Y)
			case 2:
				return rl.NewVector2(r.X+r.Width, r.Y+radius+t*straightH)
			case 4:
				return rl.NewVector2(r.X+r.Width-radius-t*straightW, r.Y+r.Height)
			case 6:
				return rl.NewVector2(r.X, r.Y+r.Height-radius-t*straightH)
			default:
				k := i / 2
				a := float64(-math.Pi/2 + float64(k)*math.Pi/2 + float64(t)*math.Pi/2)
				return rl.NewVector2(cx[k]+radius*float32(math.Cos(a)), cy[k]+radius*float32(math.Sin(a)))
			}
		}
		return rl.NewVector2(r.X+radius, r.Y)
	}
	for i := range n {
		rl.DrawCircleV(at(float32(i)*step), step/4, color)
	}
}
