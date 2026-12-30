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
//
// Since 2026-12-23 (commit b888f21) a rhythm answered is an answer like the
// others. Before that a session that played rhythm alone gave none. So from
// the first version published after it, more sessions answer (Answered),
// and more streaks go on (the list of players), without more pupils.

import (
	"fmt"
	"maps"
	"math"
	"path/filepath"
	"slices"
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
	loadMillis int    // 0: not told of (loaded)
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
	// session told of it. How long a load would have taken that was
	// given up nobody knows, but it counts as slower than all that were
	// done. When most were given up, the median is one of them, and
	// LoadTime is neverLoaded.
	LoadTime, FrameRate string
}

const neverLoaded = "ikkje ferdig"

// dropOff is the section: day by day, and where the sessions stopped.
type dropOff struct {
	Days  []dropOffDay
	Stops []row // Share.All is the sessions that stopped there
}

// screenNames are the screens as the section calls them, by the names
// the game sends.
var screenNames = map[string]string{
	"home": "Heim", "program": "Leksjonsliste", "exercise": "Øving",
	"result": "Resultat", "review_done": "Repetisjon ferdig",
	"stats": "Statistikk", "collection": "Samling",
	"game_over": "Spelet slutt", "settings": "Innstillingar",
	"rhythm": "Rytme", "step": "Tonestige", "key_sig": "Forteikn",
	"weekly_test_answers": "Svara på vekeprøva",
	"scale_steps":         "Neste steg",
}

// played reports whether the game itself told of anything: an answer, or
// how fast it draws. It does so only once it is loaded.
func (s *session) played() bool {
	return s.answers > 0 || len(s.frameRates) > 0
}

// loaded reports whether the game was loaded. The page sends its events
// in batches, and one can be lost, the word of the load with it: a
// session that came further was loaded all the same.
func (s *session) loaded() bool {
	return s.loadMillis > 0 || s.screen != "" || s.played()
}

// stoppedAt is where the session stopped, in words: its last screen. A
// screen that has no name above goes by the game's own.
func (s *session) stoppedAt() string {
	switch {
	case !s.loaded():
		return "Lasta ikkje ferdig"
	case s.screen == "" && s.played():
		return "Ukjend skjerm" // the event that named it was lost
	case s.screen == "":
		return "Før fyrste skjerm"
	case screenNames[s.screen] != "":
		return screenNames[s.screen]
	}
	return s.screen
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
	now := time.Now()
	sessions := gather(s.readEvents(now))
	// the files hold some of the day before too
	first := localDate(now.AddDate(0, 0, 1-dropOffDays))
	maps.DeleteFunc(sessions, func(_ string, one *session) bool {
		return one.date < first
	})
	if len(sessions) == 0 {
		return nil
	}
	byDate := map[string][]*session{}
	stops := map[string]int{}
	for _, one := range sessions {
		byDate[one.date] = append(byDate[one.date], one)
		stops[one.stoppedAt()]++
	}
	out := &dropOff{Stops: mostFirst(stops)}
	for _, date := range sortedKeys(byDate) {
		out.Days = append(out.Days, countDay(date, byDate[date]))
	}
	slices.Reverse(out.Days) // the newest first
	return out
}

// readEvents reads the last days' files, the oldest first. The server
// names them by its own date, which need not be the one here: just after
// midnight in Norway it is still the day before in UTC. So one more is
// read at each end.
func (s *store) readEvents(now time.Time) []event {
	var out []event
	for ago := dropOffDays; ago >= -1; ago-- {
		name := localDate(now.AddDate(0, 0, -ago))
		path := filepath.Join(s.server, "funnel", name+".jsonl")
		out = append(out, readLines[event](path)...)
	}
	return out
}

// gather makes the events, in the order they happened, into sessions.
func gather(events []event) map[string]*session {
	sessions := map[string]*session{}
	for _, e := range events {
		s := sessions[e.Session]
		if s == nil {
			s = &session{date: localDate(e.Time)}
			sessions[e.Session] = s
		}
		s.add(e)
	}
	return sessions
}

// add is what one event says of its session.
func (s *session) add(e event) {
	what, screen, _ := strings.Cut(e.Name, ":")
	switch what {
	case "load_done":
		s.loadMillis = max(1, e.Value) // 0 would say it never was
	case "sound":
		s.sound = true
	case "answer":
		s.answers++
	case "screen":
		s.screen = screen
	case "fps":
		s.frameRates = append(s.frameRates, e.Value)
	}
}

// countDay counts the sessions that began on one date.
func countDay(date string, sessions []*session) dropOffDay {
	day := dropOffDay{Date: date, Opened: len(sessions),
		LoadTime: "–", FrameRate: "–"}
	var loads, frameRates []int // one from each session that has any
	for _, s := range sessions {
		if s.loaded() {
			day.Loaded++
		}
		if s.loadMillis > 0 {
			loads = append(loads, s.loadMillis)
		} else if !s.loaded() {
			loads = append(loads, math.MaxInt)
		}
		if s.sound {
			day.Sound++
		}
		if s.answers > 0 {
			day.Answered++
		}
		if len(s.frameRates) > 0 {
			frameRates = append(frameRates, median(s.frameRates))
		}
	}
	switch load := median(loads); {
	case load == math.MaxInt:
		day.LoadTime = neverLoaded
	case load > 0:
		day.LoadTime = fmt.Sprintf("%.1f s", float64(load)/1000)
	}
	if len(frameRates) > 0 {
		day.FrameRate = fmt.Sprint(median(frameRates))
	}
	return day
}
