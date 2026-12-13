package game

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"gehoer/internal/files"

	rl "github.com/gen2brain/raylib-go/raylib"
	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

// The collection: every interval, chord and scale earns a medal as it is
// learnt, bronze, silver and gold, and the collection page shows them all,
// so what is missing shows too. A medal is won by right answers to that
// very shape, wherever it was asked, and is never lost again.

// medal levels
const (
	medalNone = iota
	medalBronze
	medalSilver
	medalGold
)

// medalRules: a medal is the share right, not a count. Of the last
// answers to the shape, so many must be right; fewer answers than that
// and the share is not yet sure, so no medal.
var medalRules = [...]struct {
	last   int // of the last this many answers to it
	need   int // at least this many right
	name   string
	colour rl.Color
}{
	// the colours: set by satin.go from what each chip averages to
	medalBronze: {10, 6, "Bronse", hex(0xa0612e)}, // > 50 %
	medalSilver: {20, 16, "Sølv", hex(0x9a9a9c)},  // 80 %
	medalGold:   {30, 27, "Gull", hex(0xb38728)},  // 90 %
}

// recentKept is how many of the last answers to each shape are kept.
const recentKept = 30

// mastery is what is known of one shape: its right answers in all, and
// the last answers to it, the newest last, true for right.
type mastery struct {
	right  int
	recent []bool
}

// add counts one more answer to the shape.
func (m *mastery) add(right bool) {
	if right {
		m.right++
	}
	m.recent = append(m.recent, right)
	if len(m.recent) > recentKept {
		m.recent = m.recent[len(m.recent)-recentKept:]
	}
}

// struggled reports whether the shape is one usually got wrong: of its
// last 10 answers (4 at least), fewer than half right.
func (m *mastery) struggled() bool {
	last := m.recent[max(0, len(m.recent)-10):]
	if len(last) < 4 {
		return false
	}
	got := 0
	for _, ok := range last {
		if ok {
			got++
		}
	}
	return 2*got < len(last)
}

// struggledWith reports whether shape, as asked now, is usually got
// wrong.
func (g *Game) struggledWith(shape int) bool {
	m := g.mastery[medalKey(g.kind, shape, g.bass())]
	return m != nil && m.struggled()
}

// grade is the Norwegian school grade, 1 to 6, of the share right in
// answers: 90 % a 6, 80 % a 5, 60 % a 4, 40 % a 3, 20 % a 2.
func grade(answers []bool) int {
	got := 0
	for _, ok := range answers {
		if ok {
			got++
		}
	}
	p := 100 * got / len(answers)
	for i, at := range []int{90, 80, 60, 40, 20} {
		if p >= at {
			return 6 - i
		}
	}
	return 1
}

// gradeUp is the shape's new grade, of its last 10 answers, if a right
// answer now lifts it; else 0. Not before 5 answers: fewer tell little.
func (g *Game) gradeUp(shape int) int {
	m := g.mastery[medalKey(g.kind, shape, g.bass())]
	if m == nil || len(m.recent) < 4 {
		return 0
	}
	before := m.recent[max(0, len(m.recent)-10):]
	after := append(append([]bool{}, m.recent...), true)
	after = after[max(0, len(after)-10):]
	if g := grade(after); g > grade(before) {
		return g
	}
	return 0
}

// medalOf is the highest medal the answers so far earn.
func medalOf(m mastery) int {
	best := medalNone
	for level := medalBronze; level <= medalGold; level++ {
		r := medalRules[level]
		if len(m.recent) < r.last {
			break // too few answers for the share to tell
		}
		got := 0
		for _, ok := range m.recent[len(m.recent)-r.last:] {
			if ok {
				got++
			}
		}
		if got < r.need {
			break
		}
		best = level
	}
	return best
}

// medalKey names a shape in the collection.
func medalKey(k kind, shape int, bass bool) string {
	key := fmt.Sprintf("%d/%d", k, shape)
	if bass {
		key += bassMark // the bass clef's medals are its own
	}
	return key
}

// hasBass reports whether a kind is also asked in the bass clef, with
// medals of its own there.
func hasBass(k kind) bool { return k == kindInterval }

// loadMastery reads the answer log once, at the start: every answer ever
// given, by the shape that was asked. On the way it gives a card to each
// shape answered in the bass clef before the bass clef had cards of its
// own (its roots lie under middle c), so they come up in gjentaking too.
func (c *cardStore) loadMastery() map[string]*mastery {
	out := map[string]*mastery{}
	added := false
	defer func() {
		if added {
			c.save()
		}
	}()
	f, err := files.Opened(c.logPath)
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var r answerRecord
		if json.Unmarshal(sc.Bytes(), &r) != nil || r.Kind < 0 || r.Kind >= len(shapes) || r.Shape < 0 || r.Shape >= len(shapes[r.Kind]) {
			continue
		}
		if r.Root < 28 && r.Source != "repetisjon" && r.Style >= 0 && r.Style < int(styleCount) {
			inBass := card{kind: kind(r.Kind), shape: r.Shape,
				style: style(r.Style), bass: true}
			id := inBass.id()
			if _, ok := c.Cards[id]; !ok {
				c.Cards[id] = fsrs.NewCard(time.Now())
				added = true
			}
		}
		key := medalKey(kind(r.Kind), r.Shape, r.Root < 28)
		if out[key] == nil {
			out[key] = &mastery{}
		}
		out[key].add(r.Shape == r.Chosen)
	}
	return out
}

// medal is the medal shape has, kept in the progress: never lower than
// it once was.
func (g *core) medal(k kind, shape int, bass bool) int {
	key := medalKey(k, shape, bass)
	level := g.progress.Medals[key]
	if m := g.mastery[key]; m != nil {
		level = max(level, medalOf(*m))
	}
	return level
}

// countMastery counts an answer to the shape asked, and when it wins a
// new medal, says so: the medal's name and the shape's, sparks in its
// colour and the star's glass ring.
func (g *Game) countMastery(k kind, shape int, bass, right bool) {
	if g.mastery == nil {
		g.mastery = map[string]*mastery{}
	}
	if shape >= len(heardOf(k)) {
		return // read, not heard: no medal
	}
	key := medalKey(k, shape, bass)
	if g.mastery[key] == nil {
		g.mastery[key] = &mastery{}
	}
	before := g.medal(k, shape, bass)
	clefBefore := g.bassMedal()
	g.mastery[key].add(right)
	after := medalOf(*g.mastery[key])
	if after <= before {
		return
	}
	if g.progress.Medals == nil {
		g.progress.Medals = map[string]int{}
	}
	g.progress.Medals[key] = after
	g.progress.save()
	name := heardOf(kind(k))[shape].name
	if bass {
		// in the bass clef the medal is the clef's own, for all its
		// intervals: it rises when the last of them does
		after = g.bassMedal()
		if after <= clefBefore {
			return
		}
		name = "F-nøkkel"
	}
	r := medalRules[after]
	// in Rått's mood, dancing, in the medal's own colour
	st := sayStyle{color: r.colour, size: 48, level: 3}
	g.speak("Ny medalje!", st, func() {
		c := g.juice.flashC
		g.burstWith(c.X, c.Y, 32, []rl.Color{r.colour, shade(r.colour, 1.3), colStar}, rl.GetTime(), g.twinkle)
		buzz(hapticHeavy)
	})
	g.speak(r.name+": "+name, sayStyle{color: r.colour, size: 36, mute: true})
}

// bassMedal is the bass clef's one medal: the lowest any interval has
// won in it, so it is won by all of them.
func (g *core) bassMedal() int {
	level := medalGold
	for s := range heardOf(kindInterval) {
		level = min(level, g.medal(kindInterval, s, true))
	}
	return level
}

// medalCount is how many shapes have at least the given medal, and how
// many shapes there are.
func (g *core) medalCount(level int) (have, of int) {
	for k := range shapes[:kindDegree] {
		for s := range heardOf(kind(k)) {
			of++
			if g.medal(kind(k), s, false) >= level {
				have++
			}
		}
	}
	of++ // and the bass clef's
	if g.bassMedal() >= level {
		have++
	}
	return
}

// drawCollection page: a column for each kind, a row for each shape, its
// medal as a sugar ball (a ring while there is none) and its name.
func (g *core) drawCollectionPage() {
	var area rl.Rectangle
	if touch {
		g.drawMenuHeader("Samling", "", true)
		area = menuArea()
	} else {
		g.title("Samling", margin, macTitleY(g.titleFont, macMenuTitle), macMenuTitle, colInk)
		g.drawEscUnder(margin, macMenuEscY(g.titleFont))
		area = rl.NewRectangle(margin, macRowTop, ScreenWidth-2*margin, ScreenHeight-20-macRowTop)
	}
	ts := textScale()
	gap := float32(pad)
	titles := [...]string{"Intervall", "Akkordar", "Skalaer"}
	headH := 26*ts + gap
	// side by side, a column for each kind; upright, one under the other,
	// each in two columns, so the names keep their full length
	boxes := [3]rl.Rectangle{}
	inner := 1
	if touch && portrait() {
		inner = 2
		rows := 0
		for k := range shapes[:kindDegree] {
			rows += (len(heardOf(kind(k))) + 1) / 2
		}
		rowH := min(64*ts, (area.Height-3*headH-5*gap)/float32(rows))
		y := area.Y
		for k := range shapes[:kindDegree] {
			h := headH + float32((len(heardOf(kind(k)))+1)/2)*rowH + gap
			boxes[k] = rl.NewRectangle(area.X, y, area.Width, h)
			y += h + gap
		}
	} else {
		colW := (area.Width - 2*gap) / 3
		most := 0
		for k := range shapes[:kindDegree] {
			most = max(most, len(heardOf(kind(k))))
		}
		rowH := min(56*ts, (area.Height-headH-2*gap)/float32(most))
		for k := range shapes[:kindDegree] {
			boxes[k] = rl.NewRectangle(area.X+float32(k)*(colW+gap), area.Y, colW, headH+float32(len(heardOf(kind(k))))*rowH+gap)
		}
	}
	for k := range shapes[:kindDegree] {
		box := boxes[k]
		n := len(heardOf(kind(k)))
		perCol := (n + inner - 1) / inner
		rowH := (box.Height - headH - gap) / float32(perCol)
		colW := (box.Width - gap) / float32(inner)
		r := min(14*ts, rowH*0.3)
		// one size for the names of a box: the largest at which all fit
		size := min(float32(22), rowH/ts*0.5)
		for s := range heardOf(kind(k)) {
			for size > 12 && g.textWidth(heardOf(kind(k))[s].name, size)+2*r+gap*1.8 > colW {
				size--
			}
		}
		drawShape(box, corners{small, small, small, small}, colButton)
		g.textIn(g.buttonFont, titles[k], box.X+gap, box.Y+gap*0.6, 22, colInk)
		if hasBass(kind(k)) {
			// the bass clef's one medal, on the title's line at the right
			label := "F-nøkkel"
			cy := box.Y + gap*0.6 + 11*ts
			w := g.textWidth(label, size)
			x := box.X + box.Width - gap - w - 2*r - gap*0.8
			g.medalBall(x+r, cy, r, g.bassMedal())
			ink := colInk
			if g.bassMedal() == medalNone {
				ink = colMuted
			}
			g.text(label, x+2*r+gap*0.8, cy-size*ts/2, size, ink)
		}
		for s := range heardOf(kind(k)) {
			x := box.X + gap + float32(s/perCol)*colW
			cy := box.Y + headH + float32(s%perCol)*rowH + rowH/2
			level := g.medal(kind(k), s, false)
			ink := colInk
			if level == medalNone {
				ink = colMuted
			}
			g.medalBall(x+r, cy, r, level)
			g.text(heardOf(kind(k))[s].name, x+2*r+gap*0.8, cy-size*ts/2, size, ink)
		}
	}
}

// medalBall draws a medal as a sugar ball, a ring while there is none.
func (g *core) medalBall(cx, cy, r float32, level int) {
	if level == medalNone {
		drawSugarBall(cx, cy, r, colFaint, false)
		return
	}
	drawMedal(cx, cy, r, level)
}

// drawMedal draws a won medal as a sugar ball, a cushion as all the
// game's things are, in the colour of its metal: bronze, silver or gold,
// as the score box at those steps of the combo.
func drawMedal(cx, cy, r float32, level int) {
	// a half ball of satin metal (satin.go)
	key := sugarKey{filled: true, satin: faceMetals[level-medalBronze]}
	drawSugar(cx, cy, r, key, rl.White)
}

// collectionStatus stands for the home card's line, for its height only:
// the line itself is drawn as the medals with their counts (drawMedalRow).
func (g *core) collectionStatus() string { return "0" }

// medalRowScale is how much larger than the text the medals' row stands.
const medalRowScale = 1.5

// drawMedalRow draws, from x on a line of text at y in size, each medal
// with how many shapes have it as their best: gold, silver, bronze.
func (g *core) drawMedalRow(x, y, size, maxW, bottom float32, ink rl.Color) {
	ts := textScale()
	size *= medalRowScale // a row to see, larger than the words
	h := size * ts
	r := h * 0.45
	gold, _ := g.medalCount(medalGold)
	silver, _ := g.medalCount(medalSilver)
	bronze, _ := g.medalCount(medalBronze)
	counts := []int{gold, silver - gold, bronze - silver}
	var w float32
	for _, n := range counts {
		w += 2*r + 8 + g.widthIn(g.digitFont, fmt.Sprint(n), size)
	}
	if maxW > 0 && w+2*2.5*r > maxW {
		// too narrow for the numbers beside: each under its medal, the
		// three spread evenly from edge to edge of the card's content and
		// standing on its bottom margin
		rr := h * 0.3
		ns := size * 0.62
		if bottom > 0 {
			y = bottom - (2*rr + 3 + ns*ts)
		}
		for i, n := range counts {
			level := medalGold - i
			cx := x + rr + (maxW-2*rr)*float32(i)/2
			if n > 0 {
				drawMedal(cx, y+rr, rr, level)
			} else {
				drawSugarBall(cx, y+rr, rr, colFaint, false)
			}
			num := fmt.Sprint(n)
			g.digits(num, cx-g.widthIn(g.digitFont, num, ns)/2, y+2*rr+3, ns, ink)
		}
		return
	}
	between := 2.5 * r
	for i, n := range counts {
		level := medalGold - i
		cy := y + h/2
		if n > 0 {
			drawMedal(x+r, cy, r, level)
		} else {
			drawSugarBall(x+r, cy, r, colFaint, false)
		}
		num := fmt.Sprint(n)
		g.digits(num, x+2*r+8, y, size, ink)
		x += 2*r + 8 + g.widthIn(g.digitFont, num, size) + between
	}
}

// PreviewCollection opens the collection with some medals won.
func (g *Game) PreviewCollection() {
	g.progress.Medals = map[string]int{}
	won := map[kind][]int{kindInterval: {3, 3, 2, 3, 1, 0, 3, 2, 1, 0, 0, 3}, kindChord: {3, 2, 1, 0, 1}, kindScale: {2, 1}}
	for k, levels := range won {
		for s, l := range levels {
			if l > 0 {
				g.progress.Medals[medalKey(k, s, false)] = l
			}
		}
	}
	for s := range heardOf(kindInterval) {
		g.progress.Medals[medalKey(kindInterval, s, true)] = medalBronze // the bass clef's: bronze for all
	}
	g.screen = screenCollection
}

// PreviewHome goes back to the home screen.
func (g *Game) PreviewHome() {
	g.screen, g.homeGroup, g.atPerformance = screenHome, -1, false
}

// colIce is the colour of a freeze: a day the streak survives unplayed.
var colIce = rl.NewColor(110, 170, 225, 255)

// drawSnowflake draws a freeze as a snowflake of radius r at (cx, cy):
// three strokes through the middle, each with a little V near both ends.
func drawSnowflake(cx, cy, r float32, c rl.Color) {
	thick := max(1.5, r*0.2)
	for k := 0; k < 3; k++ {
		a := float64(k)*math.Pi/3 + math.Pi/2
		dx, dy := float32(math.Cos(a)), float32(math.Sin(a))
		rl.DrawLineEx(rl.NewVector2(cx-dx*r, cy-dy*r), rl.NewVector2(cx+dx*r, cy+dy*r), thick, c)
		for _, end := range []float32{1, -1} {
			// the V: from 0.6 of the way out, back towards the middle
			mx, my := cx+dx*r*0.6*end, cy+dy*r*0.6*end
			for _, side := range []float64{1, -1} {
				b := a + side*math.Pi/4
				if end < 0 {
					b = a + math.Pi + side*math.Pi/4
				}
				ex, ey := float32(math.Cos(b))*r*0.35, float32(math.Sin(b))*r*0.35
				rl.DrawLineEx(rl.NewVector2(mx, my), rl.NewVector2(mx+ex, my+ey), thick*0.8, c)
			}
		}
		rl.DrawCircleV(rl.NewVector2(cx, cy), thick*0.6, c)
	}
}
