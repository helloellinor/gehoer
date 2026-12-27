package chips

import (
	"math"

	"gehoer/internal/kit"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// DrawListen draws «Lytt» before a title whose text is drawn at y in font f
// at size, its left edge at x. It is drawn as a chosen setting is in
// Kommunikator (Prikkord): the word in the dot font, in a frame of dots
// round its letters, the same air on every side; in the ink's colour, white
// in the dark.
func DrawListen(k *kit.Kit, x, y float32, f rl.Font, size float32) {
	ts, dot, w, h := listenSize(k, f, size)
	mid := y + k.CapOffsetIn(f, size) + k.CapHeight(f, size)/2
	frame := rl.NewRectangle(x+dot/2, mid-h/2+dot/2, w-dot, h-dot)
	drawDotFrame(frame, dot, dot, look.Ink)
	// the letters' ink in the middle of the frame
	df := k.DigitFont
	top := mid - (k.CapHeight(df, ts)+k.Descent(df, "Lytt", ts)-
		k.Rise(df, "Lytt", ts))/2
	k.TextIn(df, "Lytt", x+dot*1.5-k.InkLeft(df, "Lytt", ts),
		top-k.CapOffsetIn(df, ts), ts, look.Ink)
}

// ListenWidth is the room «Lytt» takes before such a title, with the gap
// after it.
func ListenWidth(k *kit.Kit, f rl.Font, size float32) float32 {
	_, _, w, _ := listenSize(k, f, size)
	return w + k.CapHeight(f, size)*0.5
}

// listenSize is the text size, the dots' spacing, and the width and height
// of the «Lytt» frame before a title in font f at size.
func listenSize(k *kit.Kit, f rl.Font,
	size float32) (ts, dot, w, h float32) {
	df := k.DigitFont
	// its capitals as tall as the title's: the word stands as large as it
	ts = size * k.CapHeight(f, size) / max(1, k.CapHeight(df, size))
	dot = k.CapHeight(df, ts) * 0.3
	inkW := k.WidthIn(df, "Lytt", ts) - k.InkLeft(df, "Lytt", ts)
	inkH := k.CapHeight(df, ts) + k.Descent(df, "Lytt", ts) +
		k.Rise(df, "Lytt", ts) // the accent of «Écouter»
	// a dot's air round the letters, then the dots, half a dot each side
	return ts, dot, inkW + 3*dot, inkH + 3*dot
}

// drawDotFrame draws a rounded frame of round dots along r's edge, step
// apart, its corners of the given radius.
func drawDotFrame(r rl.Rectangle, step, radius float32, color rl.Color) {
	radius = min(radius, r.Width/2, r.Height/2)
	w, h := r.Width-2*radius, r.Height-2*radius
	left, right := r.X+radius, r.X+r.Width-radius
	top, bottom := r.Y+radius, r.Y+r.Height-radius
	// clockwise from the top left: each side is long, runs from a point
	// in a direction, and ends in a corner round a centre
	sides := [4]struct {
		long              float32
		from, dir, centre rl.Vector2
	}{
		{w, rl.NewVector2(left, r.Y), rl.NewVector2(1, 0),
			rl.NewVector2(right, top)},
		{h, rl.NewVector2(r.X+r.Width, top), rl.NewVector2(0, 1),
			rl.NewVector2(right, bottom)},
		{w, rl.NewVector2(right, r.Y+r.Height), rl.NewVector2(-1, 0),
			rl.NewVector2(left, bottom)},
		{h, rl.NewVector2(r.X, bottom), rl.NewVector2(0, -1),
			rl.NewVector2(left, top)},
	}
	arc := float32(math.Pi) / 2 * radius
	total := 2*w + 2*h + 4*arc
	n := max(4, int(total/step+0.5))
	// the dots evenly round, none doubled where it closes
	step = total / float32(n)

	i, past := 0, float32(0) // the side, and how long those before it are
	for dot := range n {
		d := float32(dot)*step - past
		for i < len(sides)-1 && d > sides[i].long+arc {
			past += sides[i].long + arc
			d -= sides[i].long + arc
			i++
		}
		s := sides[i]
		at := rl.NewVector2(s.from.X+s.dir.X*d, s.from.Y+s.dir.Y*d)
		if d > s.long {
			// round the corner, in quarter turns: the first side's
			// begins straight up, each later one a quarter on
			turn := (d-s.long)/max(arc, 0.0001) + float32(i) - 1
			a := float64(turn) * math.Pi / 2
			at.X = s.centre.X + radius*float32(math.Cos(a))
			at.Y = s.centre.Y + radius*float32(math.Sin(a))
		}
		rl.DrawCircleV(at, step/4, color)
	}
}
