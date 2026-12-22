package main

// How far each session of the web game came, the section «Fråfall»
// (Sak 240).
//
// The page sends small events to the server: the load is done, the
// sound is on, a screen is opened, an answer is given (web/wasm/
// funnel.js, internal/game/funnel.go). The server writes them, one line
// each, in funnel/<date>.jsonl in its data folder (cmd/server/
// funnel.go), and they are counted here.
//
// A session is a random id that lives in the page's memory only. So
// this can tell how far a session came, and never who it was: a page
// opened again, or loaded anew, is a new session. Who comes back is
// seen in the list of players.

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// dropOffDays is how far back the section looks, today with it.
const dropOffDays = 14

// event is one line of funnel/<date>.jsonl.
type event struct {
	Time    time.Time `json:"t"` // by the server's clock
	Session string    `json:"s"`
	Device  string    `json:"k"` // "finger" or "mus"
	// Name is what happened: load_start, load_done, sound, answer, fps,
	// or screen:<name>.
	Name string `json:"e"`
	// Value is a number that goes with some of them: how long the load
	// took in milliseconds, or the frames a second.
	Value int `json:"v"`
}

// session is how far one session came.
type session struct {
	date       string // of its first event
	loadMillis int    // 0: the load was never done
	sound      bool
	answers    int
	screen     string // the last one opened
	frameRates []int  // one for each half minute drawn
}

// dropOffDay is one day in the table: of the sessions that began on it,
// how many came so far.
type dropOffDay struct {
	Date     string
	Opened   int // sessions in all
	Loaded   int
	Sound    int
	Answered int // gave at least one answer, right or wrong
	// LoadTime and FrameRate are the median session's, «–» when no
	// session told of it. A load that was given up tells of none, so
	// the slowest are not in the median.
	LoadTime, FrameRate string
}

// dropOff is the section: day by day, and where the sessions stopped.
type dropOff struct {
	Days  []dropOffDay
	Stops []Rad // Del.Alle is the sessions that stopped there
}

// screenNames are the screens as the section calls them, by the names
// the game sends.
var screenNames = map[string]string{
	"home": "Heim", "program": "Leksjonsliste", "exercise": "Øving",
	"result": "Resultat", "review_done": "Repetisjon ferdig",
	"stats": "Statistikk", "collection": "Samling",
	"game_over": "Spelet slutt", "settings": "Innstillingar",
	"rhythm": "Rytme", "step": "Tonestige", "key_sig": "Forteikn",
}

func middle(v []int) int {
	if len(v) == 0 {
		return 0
	}
	c := append([]int{}, v...)
	sort.Ints(c)
	return c[len(c)/2]
}

// stoppedAt is where the session stopped, in words: its last screen. A
// screen that has no name above goes by the game's own.
func (s *session) stoppedAt() string {
	switch {
	case s.screen != "" && screenNames[s.screen] != "":
		return screenNames[s.screen]
	case s.screen != "":
		return s.screen
	case s.loadMillis > 0:
		return "Før fyrste skjerm"
	}
	return "Lasta ikkje ferdig"
}

// localDate is the date of t where the program runs.
func localDate(t time.Time) string {
	return t.Local().Format("2006-01-02")
}

// readDropOff counts the sessions of the last days. It gives nil when
// there is no server folder to read, or nothing in it.
func (s *store) readDropOff() *dropOff {
	if s.server == "" {
		return nil
	}
	sessions := map[string]*session{}
	now := time.Now()
	for i := dropOffDays - 1; i >= 0; i-- {
		// the server names its files by the date in UTC
		name := now.AddDate(0, 0, -i).UTC().Format("2006-01-02")
		path := filepath.Join(s.server, "funnel", name+".jsonl")
		for _, e := range readLines[event](path) {
			one := sessions[e.Session]
			if one == nil {
				one = &session{date: localDate(e.Time)}
				sessions[e.Session] = one
			}
			what, screen, _ := strings.Cut(e.Name, ":")
			switch what {
			case "load_done":
				one.loadMillis = max(1, e.Value)
			case "sound":
				one.sound = true
			case "answer":
				one.answers++
			case "screen":
				one.screen = screen
			case "fps":
				one.frameRates = append(one.frameRates,
					e.Value)
			}
		}
	}
	if len(sessions) == 0 {
		return nil
	}

	type sums struct {
		day               dropOffDay
		loads, frameRates []int
	}
	days := map[string]*sums{}
	stops := map[string]int{}
	for _, s := range sessions {
		d := days[s.date]
		if d == nil {
			d = &sums{day: dropOffDay{Date: s.date}}
			days[s.date] = d
		}
		d.day.Opened++
		if s.loadMillis > 0 {
			d.day.Loaded++
			d.loads = append(d.loads, s.loadMillis)
		}
		if s.sound {
			d.day.Sound++
		}
		if s.answers > 0 {
			d.day.Answered++
		}
		if len(s.frameRates) > 0 {
			d.frameRates = append(d.frameRates,
				middle(s.frameRates))
		}
		stops[s.stoppedAt()]++
	}

	out := &dropOff{}
	for _, d := range days {
		d.day.LoadTime, d.day.FrameRate = "–", "–"
		if len(d.loads) > 0 {
			seconds := float64(middle(d.loads)) / 1000
			d.day.LoadTime = fmt.Sprintf("%.1f s", seconds)
		}
		if len(d.frameRates) > 0 {
			d.day.FrameRate = fmt.Sprint(middle(d.frameRates))
		}
		out.Days = append(out.Days, d.day)
	}
	sort.Slice(out.Days, func(i, j int) bool {
		return out.Days[i].Date > out.Days[j].Date // the newest first
	})
	for name, n := range stops {
		out.Stops = append(out.Stops,
			Rad{Namn: name, Del: Del{Alle: n}})
	}
	sort.Slice(out.Stops, func(i, j int) bool {
		return out.Stops[i].Del.Alle > out.Stops[j].Del.Alle
	})
	return out
}
