package game

import (
	"bufio"
	"encoding/json"
	"fmt"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/files"
	"gehoer/internal/gamut"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/menus"
	"gehoer/internal/voice"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

// The medals: every interval, chord and scale earns a medal as it is
// learnt, bronze, silver and gold. A medal is won by right answers to
// that very shape, wherever it was asked, and is never lost again.
// This is the record they are won by, counted as answers are given;
// the collection page that shows them is internal/menus, which reads
// the record through medalRecord.

// medalRules: a medal is the share right, not a count. Of the last
// answers to the shape, so many must be right; fewer answers than that
// and the share is not yet sure, so no medal. The levels are menus'
// (menus.MedalBronze and up).
var medalRules = [...]struct {
	last   int // of the last this many answers to it
	need   int // at least this many right
	name   string
	colour rl.Color
}{
	// the colours: set by satin.go from what each chip averages to
	menus.MedalBronze: {10, 6, "Bronse", material.Hex(0xa0612e)}, // 60 %
	menus.MedalSilver: {20, 16, "Sølv", material.Hex(0x9a9a9c)},  // 80 %
	menus.MedalGold:   {30, 27, "Gull", material.Hex(0xb38728)},  // 90 %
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
	best := menus.MedalNone
	for level := menus.MedalBronze; level <= menus.MedalGold; level++ {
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

// loadMastery reads the answer log once, at the start: every answer ever
// given, by the shape that was asked. On the way it gives a card to each
// shape answered in the bass clef before the bass clef had cards of its
// own (its roots lie under middle c), so they come up in gjentaking too.
// began is when today's first answer was given, zero when none was: the
// reminder rings at that time of day (reminder.go). lastRight is when the
// last right answers were given, for the streak (drill.Progress.RightAt).
func loadMastery(c *drill.CardStore) (out map[string]*mastery,
	began time.Time, lastRight []time.Time) {
	out = map[string]*mastery{}
	today := drill.DayOf(drill.Now())
	added := false
	defer func() {
		if added {
			c.Save()
		}
	}()
	f, err := files.Opened(c.LogPath)
	if err != nil {
		return out, began, lastRight
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var r drill.AnswerRecord
		if json.Unmarshal(sc.Bytes(), &r) != nil || r.Kind < 0 ||
			r.Kind >= len(drill.Shapes) || r.Shape < 0 ||
			r.Shape >= len(drill.Shapes[r.Kind]) {
			continue
		}
		if began.IsZero() && drill.DayOf(r.Time) == today {
			began = drill.Local(r.Time)
		}
		if r.Shape == r.Chosen {
			// the log's lines are in order
			lastRight = drill.LastByClock(lastRight, r.Time)
		}
		bass := r.Root < gamut.MiddleC
		if bass && r.Source != "repetisjon" && r.Style >= 0 &&
			r.Style < int(drill.StyleCount) {
			inBass := drill.Card{Kind: drill.Kind(r.Kind),
				Shape: r.Shape, Style: drill.Style(r.Style),
				Bass: true}
			id := inBass.ID()
			if _, ok := c.Cards[id]; !ok {
				c.Cards[id] = fsrs.NewCard(drill.Now())
				added = true
			}
		}
		key := medalKey(drill.Kind(r.Kind), r.Shape, bass)
		if out[key] == nil {
			out[key] = &mastery{}
		}
		out[key].add(r.Shape == r.Chosen)
	}
	return out, began, lastRight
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
		c := g.juice.flashCentre
		colours := []rl.Color{r.colour, look.Shade(r.colour, 1.3),
			look.Star}
		g.burstWith(c.X, c.Y, 32, colours, look.Seconds(), g.Twinkle)
		buzz(hapticHeavy)
	})
	g.speak(r.name+": "+name,
		voice.Style{Color: r.colour, Size: 36, Mute: true})
}

// bassMedal is the bass clef's one medal: the lowest any interval has
// won in it, so it is won by all of them.
func (g *core) bassMedal() int {
	level := menus.MedalGold
	for s := range drill.HeardOf(drill.KindInterval) {
		level = min(level, g.medal(drill.KindInterval, s, true))
	}
	return level
}

// medalRecord is the record of medals as the menu pages read it
// (menus.Medals): the medal each shape has, and the bass clef's.
type medalRecord struct{ *core }

// Medal is the medal a shape has won (medal).
func (r medalRecord) Medal(k drill.Kind, shape int, bass bool) int {
	return r.medal(k, shape, bass)
}

// BassMedal is the bass clef's one medal (bassMedal).
func (r medalRecord) BassMedal() int { return r.bassMedal() }

// PreviewCollection opens the collection with some medals won.
func (g *Game) PreviewCollection() {
	g.Progress.Medals = map[string]int{}
	won := map[drill.Kind][]int{
		drill.KindInterval: {3, 3, 2, 3, 1, 0, 3, 2, 1, 0, 0, 3},
		drill.KindChord:    {3, 2, 1, 0, 1},
		drill.KindScale:    {2, 1},
	}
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
			menus.MedalBronze
	}
	g.Screen = commons.ScreenCollection
}
