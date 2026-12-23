package main

// GET /?spelar=<name>: the page, for one player, or for all without a
// name. page.html is what it looks like; here is what it is filled with.

import (
	_ "embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"
)

//go:embed page.html
var pageSource string

// pageData is all that page.html can show.
type pageData struct {
	*analysis

	// the rest is only on the page for all

	Players    []player
	WithStreak int // players whose streak goes on, for sure
	AnyUnsure  bool
	// CameBack is how many have played on two days or more, of those
	// who have played at all. One who began today has not had the time
	// to come back, and counts as one who did not.
	CameBack share

	// nil when there is nothing to read them from
	Visits  *visitSummary
	DropOff *dropOff
}

func (s site) template() *template.Template {
	return template.Must(template.New("page").
		Funcs(s.pageFuncs()).Parse(pageSource))
}

func (s site) page() http.HandlerFunc {
	page := s.template()
	return func(w http.ResponseWriter, r *http.Request) {
		player := r.URL.Query().Get("spelar")
		if player != "" && !s.store.known(player) {
			http.Error(w, "ukjend spelar", http.StatusNotFound)
			return
		}
		data := s.pageData(player)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(w, data); err != nil {
			log.Print(err)
		}
	}
}

func (s site) pageData(player string) pageData {
	l := s.store.read(player)
	out := pageData{analysis: analyse(player, l)}
	if player != "" {
		return out
	}
	out.Players = s.store.listPlayers(l)
	for _, p := range out.Players {
		if p.InStreak {
			out.WithStreak++
		}
		out.AnyUnsure = out.AnyUnsure || p.Unsure
		if p.Answers.All > 0 {
			out.CameBack.add(p.Days >= 2)
		}
	}
	out.Visits = s.store.readVisits()
	out.DropOff = s.store.readDropOff()
	return out
}

// unread says how many lines of the logs are not counted.
func unread(lines int) string {
	if lines == 1 {
		return "1 line i loggane er uleseleg og ikkje teld med."
	}
	return fmt.Sprintf("%d liner i loggane er uleselege "+
		"og ikkje talde med.", lines)
}

// pageFuncs are the words page.html can use beside the data.
func (s site) pageFuncs() template.FuncMap {
	return template.FuncMap{
		"short": func(name string) string {
			d, _ := s.store.document(name)
			return shownName(name, d)
		},
		"unread":      unread,
		"icon":        icon,
		"clock":       clock,
		"seconds":     seconds,
		"heat":        heat,
		"largest":     largest,
		"dayHeight":   dayHeight,
		"visitHeight": visitHeight,
		"gapWidth":    gapWidth,
	}
}

// icon is one of the game's pictures, by its name in hus/sukker.
func icon(name string) template.HTML {
	n := template.HTMLEscapeString(name)
	img := `<img class="ikon" alt="" src="/hus/sukker/` + n + `.png">`
	if !strings.HasSuffix(name, "-tom") {
		return template.HTML(img)
	}
	// empty glass is dark at night, as in the game
	return template.HTML(`<picture><source srcset="/hus/sukker/` + n +
		`-natt.png" media="(prefers-color-scheme: dark)">` +
		img + `</picture>`)
}

// clock is the day and the time where the program runs, which need not
// be where the player is. A time that is not known is empty.
func clock(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Local().Format("2.1. 15:04")
}

func seconds(millis int) string {
	return fmt.Sprintf("%.1f", float64(millis)/1000)
}

// heat is the colour of a square in the grid of mix-ups, stronger the
// nearer n is to the most in the grid. One mix-up can be seen, so it
// begins at 15 percent. The strongest is as strong in every grid: colours
// can't be compared between two pages.
//
// It is template.CSS, since the template lets no text with a bracket in
// it into a style, and there is only a number in this one.
func heat(n, most int) template.CSS {
	if n == 0 || most == 0 {
		return "transparent"
	}
	return template.CSS(fmt.Sprintf("color-mix(in oklab, "+
		"var(--feil) %d%%, transparent)", 15+85*n/most))
}

// largest is the largest number in the grid.
func largest(grid [][]int) int {
	most := 0
	for _, line := range grid {
		for _, n := range line {
			most = max(most, n)
		}
	}
	return most
}

// dayHeight is the height of a day's bar, in percent of the day with the
// most answers.
func dayHeight(day share, days []dayShare) int {
	most := 1
	for _, d := range days {
		most = max(most, d.Share.All)
	}
	return day.All * 100 / most
}

// visitHeight is the same for the visitors.
func visitHeight(day visitDay, days []visitDay) int {
	most := 1
	for _, d := range days {
		most = max(most, d.Guests)
	}
	return day.Guests * 100 / most
}

// widestGap is the most days that are drawn empty between two bars. One
// guest whose clock is a year wrong would else squeeze all the others'
// days together. How many there are is told when it is pointed at.
const widestGap = 30

// gapWidth is how many bars wide an opening of so many days is.
func gapWidth(days int) int { return min(days, widestGap) }
