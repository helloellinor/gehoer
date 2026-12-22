package main

import (
	"fmt"
	"sort"
	"time"
)

// The names of what is asked for, in the order of shapes in
// internal/drill/programs.go. Keep them alike when Gehør gets new ones.
var intervalNames = []string{
	"vesle sekund", "stor sekund", "vesle ters", "stor ters",
	"rein kvart", "tritonus", "rein kvint", "vesle sekst",
	"stor sekst", "vesle septim", "stor septim", "oktav",
}
var intervalShort = []string{"v2", "s2", "v3", "s3", "r4", "tt",
	"r5", "v6", "s6", "v7", "s7", "r8"}

var chordNames = []string{"dur", "moll", "forminska", "forstørra",
	"sus4", "sus2", "dominantseptim", "maj7", "moll7",
	"halvforminska", "forminska septim"}
var scaleNames = []string{"dur", "naturleg moll", "harmonisk moll",
	"melodisk moll", "dorisk", "frygisk", "lydisk", "miksolydisk",
	"lokrisk", "durpentaton", "mollpentaton"}
var kindNames = []string{"Intervall", "Akkordar", "Skalaer", "Tonetrinn"}
var styleNames = []string{"oppover", "nedover", "samklang"}

func shapeName(kind, i int) string {
	var names []string
	switch kind {
	case 0:
		names = intervalNames
	case 1:
		names = chordNames
	case 2:
		names = scaleNames
	case 3:
		return fmt.Sprintf("trinn %d", i+1)
	}
	if i >= 0 && i < len(names) {
		return names[i]
	}
	return fmt.Sprintf("nr. %d", i)
}

// Thinking for more than a minute is a pause, and is not counted.
const longestThinking = 60000

// share is how many were right of how many.
type share struct{ Right, All int }

func (s *share) add(right bool) {
	s.All++
	if right {
		s.Right++
	}
}
func (s share) Percent() int {
	if s.All == 0 {
		return 0
	}
	return (s.Right*100 + s.All/2) / s.All
}

// shapeStats is what is known of one shape (vesle sekst, say).
type shapeStats struct {
	Name     string
	Short    string
	Share    share
	Styles   [3]share
	Thinking int // the median, in milliseconds
	times    []int
}

// mixUp is one shape taken for another.
type mixUp struct {
	Heard, Answered string
	Times           int
}

type row struct {
	Name  string
	Share share
}

type dayShare struct {
	Date  string
	Share share
}

type toneStats struct {
	Name                        string
	Stars, Late, Wrong, Skipped int
	CommonWrong                 string // the wrong name given most
	wrong                       map[string]int
}

func (t toneStats) All() int {
	return t.Stars + t.Late + t.Wrong + t.Skipped
}
func (t toneStats) Percent() int {
	if t.All() == 0 {
		return 0
	}
	return (t.Stars + t.Late) * 100 / t.All()
}

// kindStats is all about one kind of question (intervals, chords …).
type kindStats struct {
	Name   string
	Shapes []*shapeStats
	Matrix [][]int // [heard][answered], for intervals only
	Header []string
	MixUps []mixUp
	Share  share
}

// analysis is all the page shows for one player or for all.
type analysis struct {
	Player      string
	Answers     int
	First, Last time.Time
	Kinds       []*kindStats
	Registers   []row
	Replays     []row
	Sources     []row
	Devices     []row
	Days        []dayShare
	Tones       []*toneStats
	ToneShare   share
	Suggestions suggestions

	Players    []player      // every player, with the streak
	WithStreak int           // players with a live streak
	CameBack   share         // players who played on two days or more
	Visits     *visitSummary // only on the page for all
	DropOff    *dropOff      // only on the page for all
}

// suggestions is what teaching can build on: what should be practised
// against each other, and how hard the shapes are. Others can read it
// as JSON (/framlegg.json).
type suggestions struct {
	Player    string       `json:"spelar"`
	Contrasts []pair       `json:"kontrast"` // to practise together
	Hardest   []difficulty `json:"vanske"`   // intervals, hardest first
	Weakest   string       `json:"svakaste"` // the weakest style
	Tones     []string     `json:"tonar"`    // names that often go wrong
}

type pair struct {
	Low   int    `json:"spurt"`
	High  int    `json:"svara"`
	Name  string `json:"namn"`
	Times int    `json:"gonger"`
}

type difficulty struct {
	Shape   int     `json:"form"`
	Name    string  `json:"namn"`
	Wrong   float64 `json:"feil"` // percent, each player weighing alike
	Players int     `json:"spelarar"`
}

func median(v []int) int {
	if len(v) == 0 {
		return 0
	}
	s := append([]int(nil), v...)
	sort.Ints(s)
	return s[len(s)/2]
}

func register(root int) string {
	switch {
	case root < 21:
		return "djupt"
	case root < 28:
		return "lågt"
	case root < 35:
		return "midt"
	default:
		return "høgt"
	}
}

// analyse counts all from the logs. player is "" for all.
func analyse(player string, answers map[string][]answer,
	rounds map[string][]toneRound) *analysis {
	out := &analysis{Player: player}
	kinds := map[int]*kindStats{}
	registers := map[string]*share{}
	replays := map[string]*share{}
	sources := map[string]*share{}
	devices := map[string]*share{}
	days := map[string]*share{}

	for _, list := range answers {
		for _, a := range list {
			if a.Kind < 0 || a.Kind > 3 {
				continue
			}
			k := kinds[a.Kind]
			if k == nil {
				k = &kindStats{Name: kindNames[a.Kind]}
				kinds[a.Kind] = k
			}
			for len(k.Shapes) <= a.Shape {
				i := len(k.Shapes)
				s := &shapeStats{Name: shapeName(a.Kind, i)}
				if a.Kind == 0 && i < len(intervalShort) {
					s.Short = intervalShort[i]
				}
				k.Shapes = append(k.Shapes, s)
			}
			right := a.right()
			s := k.Shapes[a.Shape]
			s.Share.add(right)
			k.Share.add(right)
			if a.Style >= 0 && a.Style < 3 {
				s.Styles[a.Style].add(right)
			}
			if a.Millis > 0 && a.Millis < longestThinking {
				s.times = append(s.times, a.Millis)
			}
			if !right && a.Chosen >= 0 && a.Kind == 0 &&
				a.Shape < 12 && a.Chosen < 12 {
				if k.Matrix == nil {
					k.Matrix = make([][]int, 12)
					for i := range k.Matrix {
						k.Matrix[i] = make([]int, 12)
					}
				}
				k.Matrix[a.Shape][a.Chosen]++
			}
			if a.Kind == 0 {
				count(registers, register(a.Root), right)
			}
			again := "0"
			if a.Replays == 1 {
				again = "1"
			} else if a.Replays > 1 {
				again = "2+"
			}
			count(replays, again, right)
			if a.Source != "" {
				count(sources, a.Source, right)
			}
			if a.Device != "" {
				count(devices, a.Device, right)
			}
			count(days, a.date(), right)
			out.Answers++
			if out.First.IsZero() || a.Time.Before(out.First) {
				out.First = a.Time
			}
			if a.Time.After(out.Last) {
				out.Last = a.Time
			}
		}
	}

	// mix-ups, for every kind
	wrong := map[int]map[[2]int]int{}
	for _, list := range answers {
		for _, a := range list {
			if !a.right() && a.Chosen >= 0 {
				if wrong[a.Kind] == nil {
					wrong[a.Kind] = map[[2]int]int{}
				}
				wrong[a.Kind][[2]int{a.Shape, a.Chosen}]++
			}
		}
	}

	for kind := range kindNames {
		k := kinds[kind]
		if k == nil {
			continue
		}
		for _, s := range k.Shapes {
			s.Thinking = median(s.times)
		}
		if k.Matrix != nil {
			k.Header = intervalShort
		}
		for p, n := range wrong[kind] {
			k.MixUps = append(k.MixUps, mixUp{
				Heard:    shapeName(kind, p[0]),
				Answered: shapeName(kind, p[1]),
				Times:    n,
			})
		}
		sort.Slice(k.MixUps, func(i, j int) bool {
			if k.MixUps[i].Times != k.MixUps[j].Times {
				return k.MixUps[i].Times > k.MixUps[j].Times
			}
			return k.MixUps[i].Heard < k.MixUps[j].Heard
		})
		if len(k.MixUps) > 8 {
			k.MixUps = k.MixUps[:8]
		}
		out.Kinds = append(out.Kinds, k)
	}

	out.Registers = rows(registers,
		[]string{"djupt", "lågt", "midt", "høgt"})
	out.Replays = rows(replays, []string{"0", "1", "2+"})
	out.Sources = rows(sources,
		[]string{"leksjon", "spel", "fri", "repetisjon"})
	out.Devices = rows(devices, []string{"mac", "telefon", "nett"})
	var dates []string
	for date := range days {
		dates = append(dates, date)
	}
	sort.Strings(dates)
	for _, date := range dates {
		out.Days = append(out.Days, dayShare{date, *days[date]})
	}

	tones := map[string]*toneStats{}
	for _, list := range rounds {
		for _, r := range list {
			t := tones[r.Tone]
			if t == nil {
				t = &toneStats{Name: r.Tone,
					wrong: map[string]int{}}
				tones[r.Tone] = t
			}
			switch r.Result {
			case "stjerne":
				t.Stars++
			case "sein":
				t.Late++
			case "feil":
				t.Wrong++
				if r.Typed != "" {
					t.wrong[r.Typed]++
				}
			case "hoppa":
				t.Skipped++
			}
			out.ToneShare.add(r.Result == "stjerne" ||
				r.Result == "sein")
		}
	}
	for _, t := range tones {
		best := 0
		for typed, n := range t.wrong {
			if n > best || (n == best && typed < t.CommonWrong) {
				best, t.CommonWrong = n, typed
			}
		}
		out.Tones = append(out.Tones, t)
	}
	sort.Slice(out.Tones, func(i, j int) bool {
		if out.Tones[i].Percent() != out.Tones[j].Percent() {
			return out.Tones[i].Percent() < out.Tones[j].Percent()
		}
		return out.Tones[i].Name < out.Tones[j].Name
	})

	out.Suggestions = suggest(player, out, wrong[0], answers)
	return out
}

func count(shares map[string]*share, name string, right bool) {
	if shares[name] == nil {
		shares[name] = &share{}
	}
	shares[name].add(right)
}

func rows(shares map[string]*share, order []string) []row {
	var out []row
	seen := map[string]bool{}
	for _, name := range order {
		if s := shares[name]; s != nil {
			out = append(out, row{name, *s})
			seen[name] = true
		}
	}
	var rest []string
	for name := range shares {
		if !seen[name] {
			rest = append(rest, name)
		}
	}
	sort.Strings(rest)
	for _, name := range rest {
		out = append(out, row{name, *shares[name]})
	}
	return out
}

func suggest(player string, from *analysis, wrong map[[2]int]int,
	answers map[string][]answer) suggestions {
	out := suggestions{Player: player, Contrasts: []pair{},
		Hardest: []difficulty{}, Tones: []string{}}

	// contrasts: mix-ups that happened twice or more, both ways added
	// together
	both := map[[2]int]int{}
	for p, n := range wrong {
		both[[2]int{min(p[0], p[1]), max(p[0], p[1])}] += n
	}
	for p, n := range both {
		if n >= 2 {
			name := shapeName(0, p[0]) + " – " + shapeName(0, p[1])
			out.Contrasts = append(out.Contrasts, pair{
				Low: p[0], High: p[1], Name: name, Times: n,
			})
		}
	}
	sort.Slice(out.Contrasts, func(i, j int) bool {
		if out.Contrasts[i].Times != out.Contrasts[j].Times {
			return out.Contrasts[i].Times > out.Contrasts[j].Times
		}
		return out.Contrasts[i].Name < out.Contrasts[j].Name
	})
	if len(out.Contrasts) > 5 {
		out.Contrasts = out.Contrasts[:5]
	}

	// difficulty: the percent wrong for each interval, counted for each
	// player and then averaged, so that one who plays much weighs no
	// more than one who plays little
	type sum struct {
		wrong   float64
		players int
	}
	sums := map[int]*sum{}
	for _, list := range answers {
		shapes := map[int]*share{}
		for _, a := range list {
			if a.Kind != 0 || a.Shape >= 12 {
				continue
			}
			if shapes[a.Shape] == nil {
				shapes[a.Shape] = &share{}
			}
			shapes[a.Shape].add(a.right())
		}
		for shape, s := range shapes {
			if s.All < 3 {
				continue
			}
			if sums[shape] == nil {
				sums[shape] = &sum{}
			}
			sums[shape].wrong += 100 -
				float64(s.Right*100)/float64(s.All)
			sums[shape].players++
		}
	}
	for shape, s := range sums {
		out.Hardest = append(out.Hardest, difficulty{shape,
			shapeName(0, shape),
			float64(int(s.wrong/float64(s.players)*10)) / 10,
			s.players})
	}
	sort.Slice(out.Hardest, func(i, j int) bool {
		if out.Hardest[i].Wrong != out.Hardest[j].Wrong {
			return out.Hardest[i].Wrong > out.Hardest[j].Wrong
		}
		return out.Hardest[i].Shape < out.Hardest[j].Shape
	})

	// the weakest style, for intervals
	var styles [3]share
	for _, k := range from.Kinds {
		if k.Name != kindNames[0] {
			continue
		}
		for _, s := range k.Shapes {
			for i := range styles {
				styles[i].Right += s.Styles[i].Right
				styles[i].All += s.Styles[i].All
			}
		}
	}
	lowest, enough := 101, 0
	weakest := ""
	for i, s := range styles {
		if s.All >= 5 {
			enough++
			if s.Percent() < lowest {
				lowest, weakest = s.Percent(), styleNames[i]
			}
		}
	}
	if enough >= 2 { // only when there is something to compare with
		out.Weakest = weakest
	}

	for _, t := range from.Tones {
		if t.All() >= 3 && t.Percent() < 70 && len(out.Tones) < 5 {
			out.Tones = append(out.Tones, t.Name)
		}
	}
	return out
}
