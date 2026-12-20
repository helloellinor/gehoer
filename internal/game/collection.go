package game

import (
	"bufio"
	"encoding/json"
	"fmt"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/files"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/voice"
	"time"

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
	medalBronze: {10, 6, "Bronse", material.Hex(0xa0612e)}, // > 50 %
	medalSilver: {20, 16, "Sølv", material.Hex(0x9a9a9c)},  // 80 %
	medalGold:   {30, 27, "Gull", material.Hex(0xb38728)},  // 90 %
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
func medalKey(k drill.Kind, shape int, bass bool) string {
	key := fmt.Sprintf("%d/%d", k, shape)
	if bass {
		key += drill.BassMark // the bass clef's medals are its own
	}
	return key
}

// hasBass reports whether a kind is also asked in the bass clef, with
// medals of its own there.
func hasBass(k drill.Kind) bool { return k == drill.KindInterval }

// loadMastery reads the answer log once, at the start: every answer ever
// given, by the shape that was asked. On the way it gives a card to each
// shape answered in the bass clef before the bass clef had cards of its
// own (its roots lie under middle c), so they come up in gjentaking too.
// began is when today's first answer was given, zero when none was: the
// reminder rings at that time of day (reminder.go).
func loadMastery(c *drill.CardStore) (out map[string]*mastery,
	began time.Time) {
	out = map[string]*mastery{}
	now := drill.Now()
	year, day := now.Year(), now.YearDay()
	added := false
	defer func() {
		if added {
			c.Save()
		}
	}()
	f, err := files.Opened(c.LogPath)
	if err != nil {
		return out, began
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var r drill.AnswerRecord
		if json.Unmarshal(sc.Bytes(), &r) != nil || r.Kind < 0 || r.Kind >= len(drill.Shapes) || r.Shape < 0 || r.Shape >= len(drill.Shapes[r.Kind]) {
			continue
		}
		if began.IsZero() {
			if t := r.Time.In(now.Location()); t.Year() == year &&
				t.YearDay() == day {
				began = t
			}
		}
		if r.Root < 28 && r.Source != "repetisjon" && r.Style >= 0 && r.Style < int(drill.StyleCount) {
			inBass := drill.Card{Kind: drill.Kind(r.Kind), Shape: r.Shape,
				Style: drill.Style(r.Style), Bass: true}
			id := inBass.ID()
			if _, ok := c.Cards[id]; !ok {
				c.Cards[id] = fsrs.NewCard(drill.Now())
				added = true
			}
		}
		key := medalKey(drill.Kind(r.Kind), r.Shape, r.Root < 28)
		if out[key] == nil {
			out[key] = &mastery{}
		}
		out[key].add(r.Shape == r.Chosen)
	}
	return out, began
}

// medal is the medal shape has, kept in the progress: never lower than
// it once was.
func (g *core) medal(k drill.Kind, shape int, bass bool) int {
	key := medalKey(k, shape, bass)
	level := g.Progress.Medals[key]
	if m := g.mastery[key]; m != nil {
		level = max(level, medalOf(*m))
	}
	return level
}

// countMastery counts an answer to the shape asked, and when it wins a
// new medal, says so: the medal's name and the shape's, sparks in its
// colour and the star's glass ring.
func (g *Game) countMastery(k drill.Kind, shape int, bass, right bool) {
	if g.mastery == nil {
		g.mastery = map[string]*mastery{}
	}
	if shape >= len(drill.HeardOf(k)) {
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
	if g.Progress.Medals == nil {
		g.Progress.Medals = map[string]int{}
	}
	g.Progress.Medals[key] = after
	g.Progress.Save()
	name := drill.HeardOf(drill.Kind(k))[shape].Name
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
	st := voice.Style{Color: r.colour, Size: 48, Level: 3}
	g.speak("Ny medalje!", st, func() {
		c := g.juice.flashC
		g.burstWith(c.X, c.Y, 32, []rl.Color{r.colour, look.Shade(r.colour, 1.3), look.Star}, look.Seconds(), g.Twinkle)
		buzz(hapticHeavy)
	})
	g.speak(r.name+": "+name, voice.Style{Color: r.colour, Size: 36, Mute: true})
}

// bassMedal is the bass clef's one medal: the lowest any interval has
// won in it, so it is won by all of them.
func (g *core) bassMedal() int {
	level := medalGold
	for s := range drill.HeardOf(drill.KindInterval) {
		level = min(level, g.medal(drill.KindInterval, s, true))
	}
	return level
}

// medalCount is how many shapes have at least the given medal, and how
// many shapes there are.
func (g *core) medalCount(level int) (have, of int) {
	for k := range drill.Shapes[:drill.KindDegree] {
		for s := range drill.HeardOf(drill.Kind(k)) {
			of++
			if g.medal(drill.Kind(k), s, false) >= level {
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
	if look.Touch {
		g.drawMenuHeader("Samling", "", true)
		area = menuArea()
	} else {
		g.Title("Samling", look.Margin, macTitleY(g.TitleFont, macMenuTitle), macMenuTitle, look.Ink)
		g.drawEscUnder(look.Margin, macMenuEscY(g.TitleFont))
		area = rl.NewRectangle(look.Margin, macRowTop, look.ScreenWidth-2*look.Margin, look.ScreenHeight-20-macRowTop)
	}
	ts := look.TextScale()
	gap := float32(look.Pad)
	titles := [...]string{"Intervall", "Akkordar", "Skalaer"}
	headH := 26*ts + gap
	// side by side, a column for each kind; upright, one under the other,
	// each in two columns, so the names keep their full length
	boxes := [3]rl.Rectangle{}
	inner := 1
	if look.Touch && look.Portrait() {
		inner = 2
		rows := 0
		for k := range drill.Shapes[:drill.KindDegree] {
			rows += (len(drill.HeardOf(drill.Kind(k))) + 1) / 2
		}
		rowH := min(64*ts, (area.Height-3*headH-5*gap)/float32(rows))
		y := area.Y
		for k := range drill.Shapes[:drill.KindDegree] {
			h := headH + float32((len(drill.HeardOf(drill.Kind(k)))+1)/2)*rowH + gap
			boxes[k] = rl.NewRectangle(area.X, y, area.Width, h)
			y += h + gap
		}
	} else {
		colW := (area.Width - 2*gap) / 3
		most := 0
		for k := range drill.Shapes[:drill.KindDegree] {
			most = max(most, len(drill.HeardOf(drill.Kind(k))))
		}
		rowH := min(56*ts, (area.Height-headH-2*gap)/float32(most))
		for k := range drill.Shapes[:drill.KindDegree] {
			boxes[k] = rl.NewRectangle(area.X+float32(k)*(colW+gap), area.Y, colW, headH+float32(len(drill.HeardOf(drill.Kind(k))))*rowH+gap)
		}
	}
	for k := range drill.Shapes[:drill.KindDegree] {
		box := boxes[k]
		n := len(drill.HeardOf(drill.Kind(k)))
		perCol := (n + inner - 1) / inner
		rowH := (box.Height - headH - gap) / float32(perCol)
		colW := (box.Width - gap) / float32(inner)
		r := min(14*ts, rowH*0.3)
		// one size for the names of a box: the largest at which all fit
		size := min(float32(22), rowH/ts*0.5)
		for s := range drill.HeardOf(drill.Kind(k)) {
			for size > 12 && g.TextWidth(drill.HeardOf(drill.Kind(k))[s].Name, size)+2*r+gap*1.8 > colW {
				size--
			}
		}
		look.DrawShape(box, look.Corners{look.Small, look.Small, look.Small, look.Small}, look.ButtonFill)
		g.TextIn(g.ButtonFont, titles[k], box.X+gap, box.Y+gap*0.6, 22, look.Ink)
		if hasBass(drill.Kind(k)) {
			// the bass clef's one medal, on the title's line at the right
			label := "F-nøkkel"
			cy := box.Y + gap*0.6 + 11*ts
			w := g.TextWidth(label, size)
			x := box.X + box.Width - gap - w - 2*r - gap*0.8
			g.medalBall(x+r, cy, r, g.bassMedal())
			ink := look.Ink
			if g.bassMedal() == medalNone {
				ink = look.Muted
			}
			g.Text(label, x+2*r+gap*0.8, cy-size*ts/2, size, ink)
		}
		for s := range drill.HeardOf(drill.Kind(k)) {
			x := box.X + gap + float32(s/perCol)*colW
			cy := box.Y + headH + float32(s%perCol)*rowH + rowH/2
			level := g.medal(drill.Kind(k), s, false)
			ink := look.Ink
			if level == medalNone {
				ink = look.Muted
			}
			g.medalBall(x+r, cy, r, level)
			g.Text(drill.HeardOf(drill.Kind(k))[s].Name, x+2*r+gap*0.8, cy-size*ts/2, size, ink)
		}
	}
}

// medalBall draws a medal as a sugar ball, a ring while there is none.
func (g *core) medalBall(cx, cy, r float32, level int) {
	if level == medalNone {
		material.DrawSugarBall(cx, cy, r, look.Faint, false)
		return
	}
	drawMedal(cx, cy, r, level)
}

// drawMedal draws a won medal as a sugar ball, a cushion as all the
// game's things are, in the colour of its metal: bronze, silver or gold,
// as the score box at those steps of the combo.
func drawMedal(cx, cy, r float32, level int) {
	// a half ball of satin metal (satin.go)
	key := material.SugarKey{Filled: true, Satin: material.FaceMetals[level-medalBronze]}
	material.DrawSugar(cx, cy, r, key, rl.White)
}

// collectionStatus stands for the home card's line, for its height only:
// the line itself is drawn as the medals with their counts (drawMedalRow).
func (g *core) collectionStatus() string { return "0" }

// medalRowScale is how much larger than the text the medals' row stands.
const medalRowScale = 1.5

// drawMedalRow draws, from x on a line of text at y in size, each medal
// with how many shapes have it as their best: gold, silver, bronze.
func (g *core) drawMedalRow(x, y, size, maxW, bottom float32, ink rl.Color) {
	ts := look.TextScale()
	size *= medalRowScale // a row to see, larger than the words
	h := size * ts
	r := h * 0.45
	gold, _ := g.medalCount(medalGold)
	silver, _ := g.medalCount(medalSilver)
	bronze, _ := g.medalCount(medalBronze)
	counts := []int{gold, silver - gold, bronze - silver}
	var w float32
	for _, n := range counts {
		w += 2*r + 8 + g.WidthIn(g.DigitFont, fmt.Sprint(n), size)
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
				material.DrawSugarBall(cx, y+rr, rr, look.Faint, false)
			}
			num := fmt.Sprint(n)
			g.Digits(num, cx-g.WidthIn(g.DigitFont, num, ns)/2, y+2*rr+3, ns, ink)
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
			material.DrawSugarBall(x+r, cy, r, look.Faint, false)
		}
		num := fmt.Sprint(n)
		g.Digits(num, x+2*r+8, y, size, ink)
		x += 2*r + 8 + g.WidthIn(g.DigitFont, num, size) + between
	}
}

// PreviewCollection opens the collection with some medals won.
func (g *Game) PreviewCollection() {
	g.Progress.Medals = map[string]int{}
	won := map[drill.Kind][]int{drill.KindInterval: {3, 3, 2, 3, 1, 0, 3, 2, 1, 0, 0, 3}, drill.KindChord: {3, 2, 1, 0, 1}, drill.KindScale: {2, 1}}
	for k, levels := range won {
		for s, l := range levels {
			if l > 0 {
				g.Progress.Medals[medalKey(k, s, false)] = l
			}
		}
	}
	for s := range drill.HeardOf(drill.KindInterval) {
		// the bass clef's: bronze for all
		g.Progress.Medals[medalKey(drill.KindInterval, s, true)] =
			medalBronze
	}
	g.Screen = commons.ScreenCollection
}

// PreviewHome goes back to the home screen.
func (g *Game) PreviewHome() {
	g.Screen, g.HomeGroup, g.AtPerformance = commons.ScreenHome, -1, false
}
