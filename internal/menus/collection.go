package menus

import (
	"fmt"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The collection: every interval, chord and scale earns a medal as it is
// learnt, bronze, silver and gold, and the collection page shows them all,
// so what is missing shows too. The medals are won as answers are given,
// which is the game's to count; the page reads them through Medals.

// Medals is the record of medals won, as the game keeps it. The pages
// only read it.
type Medals interface {
	// Medal is the medal a shape has won (a level: drill.MedalNone
	// and up), in the bass clef or the treble.
	Medal(k drill.Kind, shape int, bass bool) int
	// BassMedal is the bass clef's one medal, won by all its
	// intervals: the lowest any of them has in it.
	BassMedal() int
}

// Collection is the page of medals: the state every screen shares, the
// frame the game draws round it, and the medals it shows.
//
// The game keeps one Collection and fills in its fields once, before
// the first frame.
type Collection struct {
	// State is what every screen shares: the kit (fonts, drawing).
	// It is embedded, so p.Text and p.TextWidth reach it directly.
	*commons.State

	// Medals is the record of medals, the game's.
	Medals Medals
}

// hasBass reports whether a kind is also asked in the bass clef, with
// medals of its own there.
func hasBass(k drill.Kind) bool { return k == drill.KindInterval }

// Draw draws the page: a column for each kind, a row for each shape,
// its medal as a sugar ball (a ring while there is none) and its name.
func (p *Collection) Draw() {
	p.DrawPageHeader("Samling")
	area := chartArea(p.State)
	ts := look.TextScale()
	gap := float32(look.Pad)
	titles := [...]string{"Intervall", "Akkordar", "Skalaer"}
	headH := 26*ts + gap
	// heard is how many shapes of kind k are heard, and so have medals
	heard := func(k int) int { return len(drill.HeardOf(drill.Kind(k))) }
	// side by side, a column for each kind; upright, one under the other,
	// each in two columns, so the names keep their full length
	boxes := [3]rl.Rectangle{}
	inner := 1
	if look.Touch && look.Portrait() {
		inner = 2
		rows := 0
		for k := range drill.Shapes[:drill.KindDegree] {
			rows += (heard(k) + 1) / 2
		}
		rowH := min(64*ts, (area.Height-3*headH-5*gap)/float32(rows))
		y := area.Y
		for k := range drill.Shapes[:drill.KindDegree] {
			h := headH + float32((heard(k)+1)/2)*rowH + gap
			boxes[k] = rl.NewRectangle(area.X, y, area.Width, h)
			y += h + gap
		}
	} else {
		colW := (area.Width - 2*gap) / 3
		most := 0
		for k := range drill.Shapes[:drill.KindDegree] {
			most = max(most, heard(k))
		}
		rowH := min(56*ts, (area.Height-headH-2*gap)/float32(most))
		for k := range drill.Shapes[:drill.KindDegree] {
			boxes[k] = rl.NewRectangle(area.X+float32(k)*(colW+gap),
				area.Y, colW, headH+float32(heard(k))*rowH+gap)
		}
	}
	small := look.Corners{look.Small, look.Small, look.Small, look.Small}
	for k := range drill.Shapes[:drill.KindDegree] {
		box := boxes[k]
		shapes := drill.HeardOf(drill.Kind(k))
		n := len(shapes)
		perCol := (n + inner - 1) / inner
		rowH := (box.Height - headH - gap) / float32(perCol)
		colW := (box.Width - gap) / float32(inner)
		r := min(14*ts, rowH*0.3)
		// one size for the names of a box: the largest at which all fit
		size := min(float32(22), rowH/ts*0.5)
		for s := range shapes {
			name := shapes[s].Name
			for size > 12 &&
				p.TextWidth(name, size)+2*r+gap*1.8 > colW {
				size--
			}
		}
		look.DrawShape(box, small, look.ButtonFill)
		p.TextIn(p.ButtonFont, titles[k], box.X+gap, box.Y+gap*0.6, 22,
			look.Ink)
		if hasBass(drill.Kind(k)) {
			// the bass clef's one medal, on the title's line at the
			// right
			label := "F-nøkkel"
			cy := box.Y + gap*0.6 + 11*ts
			w := p.TextWidth(label, size)
			x := box.X + box.Width - gap - w - 2*r - gap*0.8
			p.medalBall(x+r, cy, r, p.Medals.BassMedal())
			ink := look.Ink
			if p.Medals.BassMedal() == drill.MedalNone {
				ink = look.Muted
			}
			p.Text(label, x+2*r+gap*0.8, cy-size*ts/2, size, ink)
		}
		for s := range shapes {
			x := box.X + gap + float32(s/perCol)*colW
			cy := box.Y + headH + float32(s%perCol)*rowH + rowH/2
			level := p.Medals.Medal(drill.Kind(k), s, false)
			ink := look.Ink
			if level == drill.MedalNone {
				ink = look.Muted
			}
			p.medalBall(x+r, cy, r, level)
			p.Text(shapes[s].Name, x+2*r+gap*0.8, cy-size*ts/2,
				size, ink)
		}
	}
}

// medalBall draws a medal as a sugar ball, a ring while there is none.
func (p *Collection) medalBall(cx, cy, r float32, level int) {
	if level == drill.MedalNone {
		material.DrawSugarBall(cx, cy, r, look.Faint, false)
		return
	}
	DrawMedal(cx, cy, r, level)
}

// Preview gives the player some medals of every metal, and lets some be
// missing, for screenshots. In the bass clef every interval has bronze,
// so its one medal is won too.
func (p *Collection) Preview() {
	medals := map[string]int{}
	won := map[drill.Kind][]int{
		drill.KindInterval: {3, 3, 2, 3, 1, 0, 3, 2, 1, 0, 0, 3},
		drill.KindChord:    {3, 2, 1, 0, 1},
		drill.KindScale:    {2, 1},
	}
	for k, levels := range won {
		for s, l := range levels {
			if l > 0 {
				medals[drill.MedalKey(k, s, false)] = l
			}
		}
	}
	for s := range drill.HeardOf(drill.KindInterval) {
		key := drill.MedalKey(drill.KindInterval, s, true)
		medals[key] = drill.MedalBronze
	}
	p.Progress.Medals = medals
}

// DrawMedal draws a won medal (drill.MedalBronze and up) centred on
// (cx, cy) with radius r: a sugar ball, a cushion as all the game's
// things are, in the colour of its metal, as the score box at those
// steps of the combo.
func DrawMedal(cx, cy, r float32, level int) {
	// a half ball of satin metal (the game's satin.go)
	key := material.SugarKey{Filled: true,
		Satin: material.FaceMetals[level-drill.MedalBronze]}
	material.DrawSugar(cx, cy, r, key, rl.White)
}

// medalCount is how many shapes have at least the given medal, and how
// many shapes there are.
func medalCount(m Medals, level int) (have, of int) {
	for k := range drill.Shapes[:drill.KindDegree] {
		for s := range drill.HeardOf(drill.Kind(k)) {
			of++
			if m.Medal(drill.Kind(k), s, false) >= level {
				have++
			}
		}
	}
	of++ // and the bass clef's
	if m.BassMedal() >= level {
		have++
	}
	return
}

// MedalRowScale is how much larger than the text the medals' row
// stands (DrawMedalRow).
const MedalRowScale = 1.5

// DrawMedalRow draws, from x on a line of text at y in size, each medal
// with how many shapes have it as their best: gold, silver, bronze. It
// is the line of the collection's card on the home screen. Where maxW
// is too narrow for the numbers beside the medals, each stands under
// its medal, on bottom when that is set.
func DrawMedalRow(s *commons.State, m Medals, x, y, size, maxW,
	bottom float32, ink rl.Color) {
	ts := look.TextScale()
	size *= MedalRowScale // a row to see, larger than the words
	h := size * ts
	r := h * 0.45
	gold, _ := medalCount(m, drill.MedalGold)
	silver, _ := medalCount(m, drill.MedalSilver)
	bronze, _ := medalCount(m, drill.MedalBronze)
	counts := []int{gold, silver - gold, bronze - silver}
	var w float32
	for _, n := range counts {
		w += 2*r + 8 + s.WidthIn(s.DigitFont, fmt.Sprint(n), size)
	}
	if maxW > 0 && w+2*2.5*r > maxW {
		// too narrow for the numbers beside: each under its medal,
		// the three spread evenly from edge to edge of the card's
		// content and standing on its bottom margin
		rr := h * 0.3
		ns := size * 0.62
		if bottom > 0 {
			y = bottom - (2*rr + 3 + ns*ts)
		}
		for i, n := range counts {
			level := drill.MedalGold - i
			cx := x + rr + (maxW-2*rr)*float32(i)/2
			if n > 0 {
				DrawMedal(cx, y+rr, rr, level)
			} else {
				material.DrawSugarBall(cx, y+rr, rr, look.Faint,
					false)
			}
			num := fmt.Sprint(n)
			s.Digits(num, cx-s.WidthIn(s.DigitFont, num, ns)/2,
				y+2*rr+3, ns, ink)
		}
		return
	}
	between := 2.5 * r
	for i, n := range counts {
		level := drill.MedalGold - i
		cy := y + h/2
		if n > 0 {
			DrawMedal(x+r, cy, r, level)
		} else {
			material.DrawSugarBall(x+r, cy, r, look.Faint, false)
		}
		num := fmt.Sprint(n)
		s.Digits(num, x+2*r+8, y, size, ink)
		x += 2*r + 8 + s.WidthIn(s.DigitFont, num, size) + between
	}
}
