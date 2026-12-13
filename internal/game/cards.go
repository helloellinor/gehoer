package game

import (
	"bufio"
	"encoding/json"
	"fmt"
	"gehoer/internal/files"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

// card is one thing to recognise by ear: a shape played in one style,
// for example "rein kvint oppover", in the treble clef or the bass clef.
// FSRS decides when each card is due.
type card struct {
	kind  kind
	shape int // its place in shapes[kind]
	style style
	bass  bool // in the bass clef
	// circle: a degree asked as a neighbour key (circleoffifths.go)
	circle bool
}

// bassMark ends the id of a card in the bass clef; one in the treble clef
// has none, as all cards had before the bass clef had cards of its own.
const bassMark = "/f"

// circleMark ends the id of a Kvintsirkel card, after the bass mark.
const circleMark = "/k"

// id is the name the card is kept under: "kind/shape/style", and the
// bass mark after it in the bass clef, the circle mark after that.
func (c card) id() string {
	id := fmt.Sprintf("%d/%d/%d", c.kind, c.shape, c.style)
	if c.bass {
		id += bassMark
	}
	if c.circle {
		id += circleMark
	}
	return id
}

// parseCard reads an id as card.id writes it; ok is false when it names
// no shape the game has. The home screen counts the cards every frame,
// so it is read by hand, not with fmt.Sscanf, which made most of the
// game's own work in a frame.
func parseCard(id string) (c card, ok bool) {
	id, circle := strings.CutSuffix(id, circleMark)
	id, bass := strings.CutSuffix(id, bassMark)
	parts := [3]int{}
	for i := range parts {
		field, rest, found := strings.Cut(id, "/")
		if found != (i < 2) {
			return
		}
		n, err := strconv.Atoi(field)
		if err != nil {
			return
		}
		parts[i], id = n, rest
	}
	k, shape, st := parts[0], parts[1], parts[2]
	if k < 0 || k >= len(shapes) || shape < 0 ||
		shape >= len(shapes[k]) || st < 0 || st >= int(styleCount) {
		return
	}
	if circle && kind(k) != kindDegree {
		return
	}
	return card{kind(k), shape, style(st), bass, circle}, true
}

// rhythmMark begins the id of a rhythm card: "r/stage/bar", the bar
// as its cells, "2.1.1.0", and the left hand's after a "/".
const rhythmMark = "r/"

// rhythmCardID names the card of a bar asked in stage st.
func rhythmCardID(st int, bars [2][]int) string {
	id := fmt.Sprintf("%s%d/%s", rhythmMark, st, joinCells(bars[handR]))
	if len(bars[handL]) > 0 {
		id += "/" + joinCells(bars[handL])
	}
	return id
}

// joinCells writes a bar's cells with dots between.
func joinCells(bar []int) string {
	s := make([]string, len(bar))
	for i, c := range bar {
		s[i] = strconv.Itoa(c)
	}
	return strings.Join(s, ".")
}

// parseRhythmCard reads an id as rhythmCardID writes it.
func parseRhythmCard(id string) (st int, bars [2][]int, ok bool) {
	rest, found := strings.CutPrefix(id, rhythmMark)
	if !found {
		return
	}
	parts := strings.Split(rest, "/")
	if len(parts) < 2 || len(parts) > 3 {
		return
	}
	st, err := strconv.Atoi(parts[0])
	if err != nil || st < 0 || st >= len(rhythmStages) {
		return
	}
	for h, p := range parts[1:] {
		hand := []int{handR, handL}[h]
		for _, f := range strings.Split(p, ".") {
			c, err := strconv.Atoi(f)
			if err != nil || c < 0 || c >= len(cells) {
				return
			}
			bars[hand] = append(bars[hand], c)
		}
	}
	return st, bars, true
}

// answerRecord is one line in the answer log.
type answerRecord struct {
	Time    time.Time `json:"time"`
	Kind    int       `json:"kind"`
	Shape   int       `json:"shape"`  // what was played
	Chosen  int       `json:"chosen"` // what was answered
	Style   int       `json:"style"`
	Root    int       `json:"root"`    // diatonic step of the root, 28 = middle C
	Millis  int       `json:"millis"`  // thinking time after the tones had sounded
	Replays int       `json:"replays"` // times the question was played again
	Source  string    `json:"source"`  // leksjon, fri or repetisjon
	Device  string    `json:"device"`  // mac or telefon
	Midi    []int     `json:"midi"`    // the tones played, lowest first
}

// bonusRecord is one line in the bonus log: a round of naming the hidden tone.
type bonusRecord struct {
	Time   time.Time `json:"time"`
	Shape  int       `json:"shape"` // the interval
	Style  int       `json:"style"`
	Root   int       `json:"root"`   // diatonic step of the root, 28 = middle C
	Tone   string    `json:"tone"`   // the right name
	Typed  string    `json:"typed"`  // what was sent
	Result string    `json:"result"` // stjerne, sein, feil or hoppa
	Millis int       `json:"millis"` // from the interval answer to Return
	Device string    `json:"device"` // mac or telefon
	Input  string    `json:"input"`  // tastatur or piano
	Midi   int       `json:"midi"`   // the hidden tone
	Played int       `json:"played"` // the key played on the piano, 0 when typed
}

type cardStore struct {
	Cards map[string]fsrs.Card `json:"cards"`

	scheduler *fsrs.FSRS
	cardsPath string
	logPath   string
	bonusPath string
}

func loadCards() *cardStore {
	c := &cardStore{
		Cards:     map[string]fsrs.Card{},
		scheduler: fsrs.NewFSRS(fsrs.DefaultParam()), // FSRS-6, 90 % wanted retention
	}
	dir, err := files.SavedDir()
	if err != nil {
		return c
	}
	c.cardsPath = filepath.Join(dir, "gehoer", "kort.json")
	c.logPath = filepath.Join(dir, "gehoer", "svar.jsonl")
	c.bonusPath = filepath.Join(dir, "gehoer", "bonus.jsonl")
	if data, err := files.ReadSaved(c.cardsPath); err == nil {
		json.Unmarshal(data, c)
		if c.Cards == nil {
			c.Cards = map[string]fsrs.Card{}
		}
	}
	return c
}

// usable reports whether a stored card still names an existing shape.
// Cards that do not are left in the file but never asked.
func usable(id string) bool {
	_, ok := parseCard(id)
	_, _, rhythm := parseRhythmCard(id)
	return ok || rhythm
}

func (c *cardStore) save() {
	if c.cardsPath == "" {
		return
	}
	if data, err := json.MarshalIndent(c, "", "  "); err == nil {
		files.WriteSaved(c.cardsPath, data)
	}
}

// introduce adds a card, due at once, the first time a shape is met in a lesson.
func (c *cardStore) introduce(new card) { c.introduceID(new.id()) }

// introduceID adds the card with this id, due at once, if it is new.
func (c *cardStore) introduceID(id string) {
	if _, ok := c.Cards[id]; ok {
		return
	}
	c.Cards[id] = fsrs.NewCard(time.Now())
	c.save()
}

// review grades a card and returns when it is due again.
func (c *cardStore) review(id string, rating fsrs.Rating) time.Time {
	now := time.Now()
	info, err := c.scheduler.Next(c.Cards[id], now, rating)
	if err != nil {
		return now
	}
	c.Cards[id] = info.Card
	c.save()
	return info.Card.Due
}

// nextDue returns the card that has been due the longest.
func (c *cardStore) nextDue(now time.Time) (string, bool) {
	best := ""
	for id, card := range c.Cards {
		if card.Due.After(now) || !usable(id) {
			continue
		}
		if best == "" || card.Due.Before(c.Cards[best].Due) || (card.Due.Equal(c.Cards[best].Due) && id < best) {
			best = id
		}
	}
	return best, best != ""
}

func (c *cardStore) dueCount(now time.Time) int {
	n := 0
	for id, card := range c.Cards {
		if !card.Due.After(now) && usable(id) {
			n++
		}
	}
	return n
}

// soonest returns the earliest due time of all cards.
func (c *cardStore) soonest() (time.Time, bool) {
	var t time.Time
	for id, card := range c.Cards {
		if usable(id) && (t.IsZero() || card.Due.Before(t)) {
			t = card.Due
		}
	}
	return t, !t.IsZero()
}

// known returns the shapes of a kind that have a card in any style, in
// one clef, in order.
func (c *cardStore) known(k kind, bass, circle bool) []int {
	seen := map[int]bool{}
	for id := range c.Cards {
		c, ok := parseCard(id)
		if ok && c.kind == k && c.bass == bass && c.circle == circle {
			seen[c.shape] = true
		}
	}
	var out []int
	for s := range seen {
		out = append(out, s)
	}
	sort.Ints(out)
	return out
}

func (c *cardStore) log(r answerRecord) { appendLine(c.logPath, r) }

func (c *cardStore) logBonus(r bonusRecord) { appendLine(c.bonusPath, r) }

// appendLine adds one JSON line to a log file.
func appendLine(path string, record any) {
	if path == "" {
		return
	}
	if data, err := json.Marshal(record); err == nil {
		files.AppendSaved(path, append(data, '\n'))
	}
}

// tally counts right answers out of all answers.
type tally struct {
	name         string
	right, total int
	typed        map[string]int // wrong names sent, with counts
}

// bonusStatistics sums up the bonus rounds per interval and per tone.
type bonusStatistics struct {
	rounds, stars, slow, wrong, skipped int
	byInterval                          []tally
	byTone                              []tally
}

func (c *cardStore) bonusStatistics() bonusStatistics {
	var st bonusStatistics
	f, err := files.Opened(c.bonusPath)
	if err != nil {
		return st
	}
	defer f.Close()

	intervals := map[string]*tally{}
	tones := map[string]*tally{}
	count := func(m map[string]*tally, name string, right bool, typed string) {
		t := m[name]
		if t == nil {
			t = &tally{name: name, typed: map[string]int{}}
			m[name] = t
		}
		t.total++
		if right {
			t.right++
		} else {
			t.typed[typed]++
		}
	}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var r bonusRecord
		if json.Unmarshal(scanner.Bytes(), &r) != nil || r.Shape < 0 || r.Shape >= len(shapes[kindInterval]) {
			continue
		}
		st.rounds++
		right := false
		switch r.Result {
		case "stjerne":
			st.stars++
			right = true
		case "sein":
			st.slow++
			right = true
		case "feil":
			st.wrong++
		default:
			st.skipped++
			continue // a skipped round says nothing about which name was believed
		}
		count(intervals, shapes[kindInterval][r.Shape].name, right, r.Typed)
		count(tones, r.Tone, right, r.Typed)
	}
	// most mistakes first
	flatten := func(m map[string]*tally) []tally {
		var out []tally
		for _, t := range m {
			out = append(out, *t)
		}
		sort.Slice(out, func(i, j int) bool {
			a, b := out[i], out[j]
			if wa, wb := a.total-a.right, b.total-b.right; wa != wb {
				return wa > wb
			}
			if a.total != b.total {
				return a.total > b.total
			}
			return a.name < b.name
		})
		return out
	}
	st.byInterval, st.byTone = flatten(intervals), flatten(tones)
	return st
}

// confusion counts how often one shape was taken for another.
type confusion struct {
	kind          kind
	asked, chosen int
	count         int    // times asked was answered as chosen
	askedTotal    int    // times asked was played at all
	byStyle       [3]int // the count split by style
	byRoot        [7]int // the count split by root note, C D E F G A H
}

type statistics struct {
	answers    int
	wrong      int
	since      time.Time
	confusions []confusion
	bonus      bonusStatistics

	// for the charts: intervals only, the kind most practised
	asked  [12]int     // per interval, times asked
	got    [12]int     // per interval, times answered right
	mixed  [12][12]int // [asked][answered], wrong answers only
	days   [14]int     // answers on each of the last 14 days, today last
	months [6]int      // answers in each of the last 6 months, this one last
}

// statistics reads the answer log and finds the most common mix-ups.
func (c *cardStore) statistics() statistics {
	var st statistics
	st.bonus = c.bonusStatistics()
	f, err := files.Opened(c.logPath)
	if err != nil {
		return st
	}
	defer f.Close()

	type pair struct{ kind, asked, chosen int }
	type asked struct{ kind, shape int }
	found := map[pair]*confusion{}
	totals := map[asked]int{}

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var r answerRecord
		if json.Unmarshal(scanner.Bytes(), &r) != nil {
			continue
		}
		if r.Kind < 0 || r.Kind >= len(shapes) || r.Shape < 0 || r.Shape >= len(shapes[r.Kind]) ||
			r.Chosen < 0 || r.Chosen >= len(shapes[r.Kind]) || r.Style < 0 || r.Style >= int(styleCount) || r.Root < 0 {
			continue
		}
		if st.answers == 0 {
			st.since = r.Time
		}
		st.answers++
		totals[asked{r.Kind, r.Shape}]++
		if r.Kind == int(kindInterval) && r.Shape < 12 && r.Chosen < 12 {
			st.asked[r.Shape]++
			if r.Shape == r.Chosen {
				st.got[r.Shape]++
			} else {
				st.mixed[r.Shape][r.Chosen]++
			}
		}
		if d := daysAgo(r.Time); d >= 0 && d < len(st.days) {
			st.days[len(st.days)-1-d]++
		}
		if m := monthsAgo(r.Time); m >= 0 && m < len(st.months) {
			st.months[len(st.months)-1-m]++
		}
		if r.Shape == r.Chosen {
			continue
		}
		st.wrong++
		key := pair{r.Kind, r.Shape, r.Chosen}
		cf := found[key]
		if cf == nil {
			cf = &confusion{kind: kind(r.Kind), asked: r.Shape, chosen: r.Chosen}
			found[key] = cf
		}
		cf.count++
		cf.byStyle[r.Style]++
		cf.byRoot[r.Root%7]++
	}

	for key, cf := range found {
		cf.askedTotal = totals[asked{key.kind, key.asked}]
		st.confusions = append(st.confusions, *cf)
	}
	sort.Slice(st.confusions, func(i, j int) bool {
		a, b := st.confusions[i], st.confusions[j]
		if a.count != b.count {
			return a.count > b.count
		}
		if a.kind != b.kind {
			return a.kind < b.kind
		}
		if a.asked != b.asked {
			return a.asked < b.asked
		}
		return a.chosen < b.chosen
	})
	return st
}

// daysAgo counts the days from t's day to today, by the calendar.
func daysAgo(t time.Time) int {
	y1, m1, d1 := t.Local().Date()
	y2, m2, d2 := time.Now().Date()
	a := time.Date(y1, m1, d1, 0, 0, 0, 0, time.UTC)
	b := time.Date(y2, m2, d2, 0, 0, 0, 0, time.UTC)
	return int(b.Sub(a).Hours() / 24)
}

// monthsAgo counts the months from t's month to this one, by the calendar.
func monthsAgo(t time.Time) int {
	y1, m1, _ := t.Local().Date()
	y2, m2, _ := time.Now().Date()
	return (y2-y1)*12 + int(m2-m1)
}

// inWords says how long it is until t, in Nynorsk.
func inWords(t time.Time) string {
	d := time.Until(t)
	switch {
	case d < 90*time.Second:
		return "om 1 minutt"
	case d < 90*time.Minute:
		return fmt.Sprintf("om %d minutt", int(d.Minutes()+0.5))
	case d < 36*time.Hour:
		if h := int(d.Hours() + 0.5); h > 1 {
			return fmt.Sprintf("om %d timar", h)
		}
		return "om 1 time"
	default:
		return fmt.Sprintf("om %d dagar", int(d.Hours()/24+0.5))
	}
}

// count is the number of usable cards.
func (c *cardStore) count() int {
	n := 0
	for id := range c.Cards {
		if usable(id) {
			n++
		}
	}
	return n
}
