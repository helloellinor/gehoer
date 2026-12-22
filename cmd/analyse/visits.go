package main

// Visits to the game's page, from a log (-besok) that another program
// writes: framfor, which stands in front of the server on heim and sees
// every page that is asked for. Its log has one line each time the
// game's page is opened, whether anything is played or not.

import (
	"sort"
	"strings"
	"time"
)

// visit is one line in the log.
type visit struct {
	Time   time.Time `json:"tid"`
	Guest  string    `json:"gjest"`  // the same for the same visitor
	Device string    `json:"eining"` // mobil, nettbrett, datamaskin
	From   string    `json:"fra"`    // the page they came from, or ""
}

// visitDay is one day in the picture.
type visitDay struct {
	Date   string
	Guests int // visitors, each once
	Opened int // times the page was opened
}

// visitSummary is the section «Gjester». Its guests are visitors, not
// the guests of the list of players: one who only looks is here, and one
// who plays without an account is in both.
type visitSummary struct {
	Today, Yesterday int // visitors
	Days             []visitDay
	// Devices has Share.All visitors, each once for every day they came:
	// one who comes on ten days counts as ten.
	Devices []row
	From    []row // Share.All is the times it was opened from there
	Opened  int
}

// readVisits counts the visits. It gives nil when there is no log to
// read, and a summary of nothing when it is empty.
func (s *store) readVisits() *visitSummary {
	if s.visits == "" {
		return nil
	}
	lines := readLines[visit](s.visits)
	if len(lines) == 0 {
		return &visitSummary{}
	}
	out := &visitSummary{Opened: len(lines)}
	guests := map[string]map[string]bool{} // by date
	opened := map[string]int{}             // by date
	devices := map[string]map[string]bool{}
	from := map[string]int{}
	for _, v := range lines {
		date := localDate(v.Time)
		if guests[date] == nil {
			guests[date] = map[string]bool{}
		}
		guests[date][v.Guest] = true
		opened[date]++
		if devices[v.Device] == nil {
			devices[v.Device] = map[string]bool{}
		}
		devices[v.Device][date+v.Guest] = true
		if v.From != "" {
			host := v.From
			if i := strings.Index(host, "://"); i >= 0 {
				host = host[i+3:]
			}
			host, _, _ = strings.Cut(host, "/")
			from[host]++
		}
	}
	var dates []string
	for date := range guests {
		dates = append(dates, date)
	}
	sort.Strings(dates)
	for _, date := range dates {
		out.Days = append(out.Days,
			visitDay{date, len(guests[date]), opened[date]})
	}
	now := time.Now()
	out.Today = len(guests[localDate(now)])
	out.Yesterday = len(guests[localDate(now.AddDate(0, 0, -1))])
	for _, name := range []string{"mobil", "nettbrett", "datamaskin"} {
		if n := len(devices[name]); n > 0 {
			out.Devices = append(out.Devices,
				row{name, share{All: n}})
		}
	}
	for host, n := range from {
		out.From = append(out.From, row{host, share{All: n}})
	}
	sort.Slice(out.From, func(i, j int) bool {
		return out.From[i].Share.All > out.From[j].Share.All
	})
	return out
}
