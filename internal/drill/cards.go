package drill

import (
	"bufio"
	"encoding/json"
	"fmt"
	"gehoer/internal/files"
	"hash/crc32"
	"iter"
	"log"
	"math"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

// Card is one thing to recognise by ear: a shape played in one style,
// for example "rein kvint oppover", in the treble clef or the bass clef.
// FSRS decides when each Card is due.
type Card struct {
	Kind  Kind
	Shape int // its place in Shapes[Kind]
	Style Style
	Bass  bool // in the bass clef
	// Circle: a degree asked as a neighbour key (circleoffifths.go)
	Circle bool
}

// BassMark ends the id of a card in the bass clef; one in the treble clef
// has none, as all cards had before the bass clef had cards of its own.
const BassMark = "/f"

// circleMark ends the id of a Kvintsirkel card, after the bass mark.
const circleMark = "/k"

// ID is the name the card is kept under: "kind/shape/style", and the
// bass mark after it in the bass clef, the circle mark after that.
func (c Card) ID() string {
	id := fmt.Sprintf("%d/%d/%d", c.Kind, c.Shape, c.Style)
	if c.Bass {
		id += BassMark
	}
	if c.Circle {
		id += circleMark
	}
	return id
}

// ParseCard reads an id as Card.ID writes it; ok is false when it names
// no shape the game has. The home screen counts the cards every frame,
// so it is read by hand, not with fmt.Sscanf, which made most of the
// game's own work in a frame.
func ParseCard(id string) (c Card, ok bool) {
	id, circle := strings.CutSuffix(id, circleMark)
	id, bass := strings.CutSuffix(id, BassMark)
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
	if k < 0 || k >= len(Shapes) || shape < 0 ||
		shape >= len(Shapes[k]) || st < 0 || st >= int(StyleCount) {
		return
	}
	if circle && Kind(k) != KindDegree {
		return
	}
	return Card{Kind(k), shape, Style(st), bass, circle}, true
}

// AnswerRecord is one line in the answer log.
//
// Root is the root the question was spelled on, before a chord is
// inverted. Until December 2026 an inverted chord's line had its lowest
// tone there instead. No line says which it is: a reader that needs the
// root of any chord finds it by Shape and Midi, which were always right
// (but the augmented and the diminished seventh chord sound alike on
// each of their tones). Intervals, scales and degrees are not inverted,
// and their Root was always the root. So in the bonus log.
//
// Source is where it was asked: leksjon, fri, repetisjon, spel or
// weeklyTest (Game.record).
//
// A question of Spel whose time ran out is a wrong answer with nothing
// chosen (NoAnswer) and no thinking time. No line before 2026-12-23 is so.
type AnswerRecord struct {
	Time  time.Time `json:"time"`
	Kind  int       `json:"kind"`
	Shape int       `json:"shape"` // what was played
	// what was answered, or NoAnswer
	Chosen int `json:"chosen"`
	Style  int `json:"style"`
	// diatonic step of the root, 28 = middle C
	Root int `json:"root"`
	// thinking time after the tones had sounded; 0 with NoAnswer
	Millis int `json:"millis"`
	// times the question was played again
	Replays int    `json:"replays"`
	Source  string `json:"source"` // see below
	Device  string `json:"device"` // mac or telefon
	Midi    []int  `json:"midi"`   // the tones played, lowest first
}

// NoAnswer is what was chosen when the time ran out: no shape, so it is
// wrong, and no mix-up. The number is fixed: cmd/analyse reads it, and a
// game from before it passes the line over or counts it as wrong.
const NoAnswer = -1

// MiddleC is the diatonic step of the C between the two staves
// (internal/gamut tells how the steps are counted).
const MiddleC = 28

// Bass reports whether the question was asked in the bass clef: its
// roots lie under middle C, and the treble clef's do not.
func (r AnswerRecord) Bass() bool { return r.Root < MiddleC }

// Right reports whether the shape played was the one answered.
func (r AnswerRecord) Right() bool { return r.Shape == r.Chosen }

// BonusRecord is one line in the bonus log: a round of naming the hidden
// tone.
type BonusRecord struct {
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
	// the key played on the piano, 0 when typed
	Played int `json:"played"`
}

// CardStore is every card met, with when each is due again (FSRS), and
// the logs of every answer given.
type CardStore struct {
	Cards map[string]fsrs.Card `json:"cards"`

	scheduler *fsrs.FSRS
	cardsPath string
	seen      uint32 // the checksum of what it last held (twogames.go)
	// LogPath is the answer log; not saved in the cards' file
	LogPath   string `json:"-"`
	bonusPath string

	// how many cards are due, and when the next one is, as last counted
	// (refreshSummary), and what they were counted from
	version       int
	cachedValid   bool
	cachedVersion int
	cachedLen     int
	cachedDue     int
	nextDueChange time.Time
	cachedSoonest time.Time
}

// LoadCards reads the cards saved, or gives an empty store. A file that
// does not parse is kept beside the new one (backUpDamaged). The logs are
// read only when they are asked for (Answers, Statistics).
func LoadCards() *CardStore {
	c := &CardStore{
		Cards: map[string]fsrs.Card{},
		// FSRS-6, 90 % wanted retention
		scheduler: fsrs.NewFSRS(fsrs.DefaultParam()),
	}
	dir, err := files.SavedDir()
	if err != nil {
		return c
	}
	own := filepath.Join(dir, "gehoer", "kort.json")
	c.LogPath = filepath.Join(dir, "gehoer", "svar.jsonl")
	c.bonusPath = filepath.Join(dir, "gehoer", "bonus.jsonl")
	data, saveTo, err := readOwn(own)
	c.cardsPath = saveTo
	if err == nil {
		c.seen = crc32.ChecksumIEEE(data)
		if err := json.Unmarshal(data, c); err != nil {
			log.Printf("drill: %s does not parse: %v",
				c.cardsPath, err)
			backUpDamaged(c.cardsPath, data)
		}
		if c.Cards == nil {
			c.Cards = map[string]fsrs.Card{}
		}
	}
	if c.cardsPath == own {
		joinApart(own, c.join, c.writeNow)
	}
	return c
}

// Reload reads the cards anew, as Progress.Reload does the progress.
func (c *CardStore) Reload() {
	version := c.version + 1
	*c = *LoadCards()
	c.version += version
}

// Usable reports whether a stored card still names an existing shape.
// Cards that do not are left in the file but never asked.
func Usable(id string) bool {
	_, ok := ParseCard(id)
	_, rhythm := ParseRhythmCard(id)
	return ok || rhythm
}

// Save writes the cards to their file, and must be called after every
// change to them: what is counted of them is counted anew after it. A
// write that fails is logged, and the game goes on.
func (c *CardStore) Save() {
	c.version++
	c.cachedValid = false
	if c.cardsPath == "" {
		return
	}
	_ = c.writeNow() // told in the log
}

// Introduce adds a card, due at once, the first time a shape is met in a
// lesson.
func (c *CardStore) Introduce(new Card) { c.IntroduceID(new.ID()) }

// IntroduceAll adds all unseen cards in one batch and writes kort.json
// at most once.
func (c *CardStore) IntroduceAll(cards []Card) {
	now := Now()
	added := false
	for _, n := range cards {
		id := n.ID()
		if _, ok := c.Cards[id]; !ok {
			c.Cards[id] = fsrs.NewCard(now)
			added = true
		}
	}
	if added {
		c.Save()
	}
}

// IntroduceID adds the card with this id, due at once, if it is new.
func (c *CardStore) IntroduceID(id string) {
	if _, ok := c.Cards[id]; ok {
		return
	}
	c.Cards[id] = fsrs.NewCard(Now())
	c.Save()
}

// Review grades a card and returns when it is due again: at once, and
// the card as it was, if FSRS refuses it.
func (c *CardStore) Review(id string, rating fsrs.Rating) time.Time {
	now := Now()
	info, err := c.scheduler.Next(c.Cards[id], now, rating)
	if err != nil {
		return now
	}
	c.Cards[id] = info.Card
	c.Save()
	return info.Card.Due
}

// ReviewOnce grades a card answered outside a gjentaking session, at
// most once a day: the first answer of a day is the card's review, the
// later ones the same day are practice and leave its schedule alone. A
// card the store does not have is left alone too. It reports whether
// the card was graded.
func (c *CardStore) ReviewOnce(id string, rating fsrs.Rating) bool {
	card, ok := c.Cards[id]
	if !ok {
		return false
	}
	last := card.LastReview
	if !last.IsZero() && DayOf(last) == DayOf(Now()) {
		return false
	}
	c.Review(id, rating)
	return true
}

// NextDue returns the card that has been due the longest.
func (c *CardStore) NextDue(now time.Time) (string, bool) {
	best := ""
	for id, card := range c.Cards {
		if card.Due.After(now) || !Usable(id) {
			continue
		}
		if best == "" || card.Due.Before(c.Cards[best].Due) ||
			(card.Due.Equal(c.Cards[best].Due) && id < best) {
			best = id
		}
	}
	return best, best != ""
}

// refreshSummary counts the due cards and finds the soonest anew, only
// when a card changed or a due time has passed since the last count.
func (c *CardStore) refreshSummary(now time.Time) {
	same := c.cachedValid && c.cachedVersion == c.version &&
		c.cachedLen == len(c.Cards)
	if same && (c.nextDueChange.IsZero() ||
		now.Before(c.nextDueChange)) {
		return
	}
	due := 0
	var soonest, nextChange time.Time
	for id, card := range c.Cards {
		if !Usable(id) {
			continue
		}
		if soonest.IsZero() || card.Due.Before(soonest) {
			soonest = card.Due
		}
		if !card.Due.After(now) {
			due++
		} else if nextChange.IsZero() ||
			card.Due.Before(nextChange) {
			nextChange = card.Due
		}
	}
	c.cachedValid = true
	c.cachedVersion = c.version
	c.cachedLen = len(c.Cards)
	c.cachedDue = due
	c.nextDueChange = nextChange
	c.cachedSoonest = soonest
}

// Version counts the saves, so a screen knows when to count anew.
func (c *CardStore) Version() int { return c.version }

func (c *CardStore) DueCount(now time.Time) int {
	c.refreshSummary(now)
	return c.cachedDue
}

// Soonest returns the earliest due time of all cards.
func (c *CardStore) Soonest() (time.Time, bool) {
	c.refreshSummary(Now())
	return c.cachedSoonest, !c.cachedSoonest.IsZero()
}

// Known returns the shapes of a kind that have a card in any style, in
// one clef, in order.
func (c *CardStore) Known(k Kind, bass, circle bool) []int {
	seen := map[int]bool{}
	for id := range c.Cards {
		c, ok := ParseCard(id)
		if ok && c.Kind == k && c.Bass == bass && c.Circle == circle {
			seen[c.Shape] = true
		}
	}
	var out []int
	for s := range seen {
		out = append(out, s)
	}
	sort.Ints(out)
	return out
}

func (c *CardStore) Log(r AnswerRecord) { appendLine(c.LogPath, r) }

// Answers reads the answer log: every answer ever given, oldest first.
func (c *CardStore) Answers() []AnswerRecord {
	return slices.Collect(c.logged())
}

// logged gives the answers in the log, oldest first. Lines that do not
// parse are left out, and those the game cannot have written (known).
func (c *CardStore) logged() iter.Seq[AnswerRecord] {
	return func(yield func(AnswerRecord) bool) {
		for line := range logLines(c.LogPath) {
			var r AnswerRecord
			if json.Unmarshal(line, &r) != nil || !r.known() {
				continue
			}
			if !yield(r) {
				return
			}
		}
	}
}

// known reports whether the game has all that the answer speaks of: the
// shape asked and the one chosen, if any was, the style, and a root on the
// staff.
func (r AnswerRecord) known() bool {
	if r.Kind < 0 || r.Kind >= len(Shapes) {
		return false
	}
	shapes := len(Shapes[r.Kind])
	return r.Shape >= 0 && r.Shape < shapes &&
		r.Chosen >= NoAnswer && r.Chosen < shapes &&
		r.Style >= 0 && r.Style < int(StyleCount) && r.Root >= 0
}

// IntroduceBass gives a card to each shape answered in the bass clef
// before the bass clef had cards of its own, so they come up in
// gjentaking too. Answers given in gjentaking itself are passed over:
// what is asked there has its card. answers are the log's (Answers).
func (c *CardStore) IntroduceBass(answers []AnswerRecord) {
	var met []Card
	for _, r := range answers {
		if !r.Bass() || r.Source == "repetisjon" {
			continue
		}
		met = append(met, Card{Kind: Kind(r.Kind), Shape: r.Shape,
			Style: Style(r.Style), Bass: true})
	}
	c.IntroduceAll(met)
}

func (c *CardStore) LogBonus(r BonusRecord) { appendLine(c.bonusPath, r) }

// appendLine adds one JSON line to a log file.
func appendLine(path string, record any) {
	if path == "" {
		return
	}
	data, err := json.Marshal(record)
	if err == nil {
		err = files.AppendSaved(path, append(data, '\n'))
	}
	if err != nil {
		log.Printf("drill: adding to %s: %v", path, err)
	}
}

// logLines gives the lines of the log at path, oldest first; none when
// there is no log. A line may be as long as it is: a Scanner left to
// itself stops for good at one over 64 kB, and all after it are lost. A
// line's bytes are good until the next line is asked for.
func logLines(path string) iter.Seq[[]byte] {
	return func(yield func([]byte) bool) {
		f, err := files.OpenSaved(path)
		if err != nil {
			return
		}
		defer f.Close()
		lines := bufio.NewScanner(f)
		lines.Buffer(nil, math.MaxInt)
		for lines.Scan() {
			if !yield(lines.Bytes()) {
				return
			}
		}
		if err := lines.Err(); err != nil {
			log.Printf("drill: reading %s: %v", path, err)
		}
	}
}

// Statistics is what the statistics page shows of the answer log.
type Statistics struct {
	Answers int
	Wrong   int

	// for the charts: intervals only, the kind most practised
	Asked  [12]int     // per interval, times asked
	Got    [12]int     // per interval, times answered right
	Mixed  [12][12]int // [asked][answered], where a wrong one was given
	Days   [14]int     // answers on each of the last 14 days, today last
	Months [6]int      // answers in each of the last 6 months, this one last
}

// Statistics reads the answer log and counts what is in it.
func (c *CardStore) Statistics() Statistics {
	var st Statistics
	for r := range c.logged() {
		st.Answers++
		if !r.Right() {
			st.Wrong++
		}
		if r.Kind == int(KindInterval) &&
			r.Shape < Heard && r.Chosen < Heard {
			st.Asked[r.Shape]++
			if r.Right() {
				st.Got[r.Shape]++
			} else if r.Chosen != NoAnswer {
				st.Mixed[r.Shape][r.Chosen]++
			}
		}
		if d := daysAgo(r.Time); d >= 0 && d < len(st.Days) {
			st.Days[len(st.Days)-1-d]++
		}
		if m := monthsAgo(r.Time); m >= 0 && m < len(st.Months) {
			st.Months[len(st.Months)-1-m]++
		}
	}
	return st
}

// daysAgo counts the days from t's day to today, by the calendar.
func daysAgo(t time.Time) int {
	return daysBetween(DayOf(t), DayOf(Now()))
}

// monthsAgo counts the months from t's month to this one, by the calendar.
func monthsAgo(t time.Time) int {
	y1, m1, _ := Local(t).Date()
	y2, m2, _ := Local(Now()).Date()
	return (y2-y1)*12 + int(m2-m1)
}

// InWords says how long it is until t, in Nynorsk.
func InWords(t time.Time) string {
	d := t.Sub(Now()) // not time.Until: cmd/preview stops Now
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

// Count is the number of usable cards.
func (c *CardStore) Count() int {
	n := 0
	for id := range c.Cards {
		if Usable(id) {
			n++
		}
	}
	return n
}
