package main

// Visits to the game's page, from a log (-besok) that another program
// writes: framfor, which stands in front of the server on heim and sees
// every page that is asked for. Its log has one line each time the
// game's page is opened, whether anything is played or not.
//
// framfor knows a visitor by their address on the net and the kind of
// browser, and writes a mark made of those and the date, so that no one
// can be followed from day to day. So this tells how many came on a day,
// and never whether they had come before. Two people with the same phone
// behind one address are one visitor, and one person with a phone and a
// computer is two.

import (
	"slices"
	"strings"
	"time"
)

// visit is one line in the log.
type visit struct {
	Time   time.Time `json:"tid"`
	Guest  string    `json:"gjest"`  // the visitor's mark for the day
	Device string    `json:"eining"` // one of visitDevices
	From   string    `json:"fra"`    // the page they came from, or ""
}

// visitDevices are the devices that framfor names, in the order they are
// shown. One by any other name is counted as «anna», so that the table
// has as many visitors as there were.
var visitDevices = []string{"mobil", "nettbrett", "datamaskin"}

// visitDay is one day in the picture.
type visitDay struct {
	Date   string
	Gap    int // days with no visit since the one before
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

// visitors are different ones, counted under names: a date, a device.
type visitors map[string]map[string]bool

func (v visitors) add(name, visitor string) {
	if v[name] == nil {
		v[name] = map[string]bool{}
	}
	v[name][visitor] = true
}

// readVisits counts the visits. It gives nil when there is no log to
// read, and a summary of nothing when it is empty.
func (s *store) readVisits() *visitSummary {
	if s.visits == "" {
		return nil
	}
	return countVisits(readLines[visit](s.visits), time.Now())
}

func countVisits(visits []visit, now time.Time) *visitSummary {
	guests := visitors{}       // by date
	devices := visitors{}      // by device
	opened := map[string]int{} // by date
	from := map[string]int{}   // by site
	for _, v := range visits {
		date := localDate(v.Time)
		guests.add(date, v.Guest)
		device := v.Device
		if !slices.Contains(visitDevices, device) {
			device = other
		}
		devices.add(device, date+v.Guest)
		opened[date]++
		if v.From != "" {
			from[siteOf(v.From)]++
		}
	}

	yesterday := localDate(now.AddDate(0, 0, -1))
	out := &visitSummary{
		Today:     len(guests[localDate(now)]),
		Yesterday: len(guests[yesterday]),
		From:      mostFirst(from),
		Opened:    len(visits),
	}
	before := ""
	for _, date := range sortedKeys(guests) {
		out.Days = append(out.Days, visitDay{Date: date,
			Gap:    daysBetween(before, date),
			Guests: len(guests[date]), Opened: opened[date]})
		before = date
	}
	for _, name := range append(visitDevices, other) {
		if n := len(devices[name]); n > 0 {
			out.Devices = append(out.Devices,
				row{name, share{All: n}})
		}
	}
	return out
}

// siteOf is the site in a page's address: example.org for
// https://example.org/a/page.
func siteOf(address string) string {
	if _, after, ok := strings.Cut(address, "://"); ok {
		address = after
	}
	site, _, _ := strings.Cut(address, "/")
	return site
}
