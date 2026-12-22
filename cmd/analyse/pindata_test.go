package main_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	_ "time/tzdata" // Norway's clock, also where there is none

	"gehoer/internal/files"
)

// The made-up players of TestPin: two who sent their logs from a Mac, an
// account, some guests, one of whom got an account later, and a file that
// can't be read.
//
// Some counts in a list are the same, on purpose: they must come in the
// same order each time.

const (
	norway      = "Europe/Oslo"
	accountName = "@1a2b3c4d5e"
	guestName   = "~9f8e7d6c5b"
	// where the browser's game keeps its files (localStorage)
	gameFolder = "/gehoer-lagra/gehoer/"
)

// today is noon in Norway: the same date as the program's own.
var today = func() time.Time {
	loc, err := time.LoadLocation(norway)
	if err != nil {
		panic(err)
	}
	y, m, d := time.Now().In(loc).Date()
	return time.Date(y, m, d, 12, 0, 0, 0, loc)
}()

func dateAgo(days int) string {
	return today.AddDate(0, 0, -days).Format(time.DateOnly)
}

// daysSince is how many days ago a date was, if it is near.
func daysSince(date string) (n int, near bool) {
	for n := range 60 {
		if dateAgo(n) == date {
			return n, true
		}
	}
	return 0, false
}

// folder is where the program finds its data.
type folder struct {
	players string // -data
	store   string // -lagring, as cmd/server keeps it
	visits  string // -besok
}

func makeFolder(t *testing.T) folder {
	t.Helper()
	dir := t.TempDir()
	f := folder{
		players: filepath.Join(dir, "data"),
		store:   filepath.Join(dir, "store"),
		visits:  filepath.Join(dir, "visits.jsonl"),
	}
	player := func(name, file, content string) {
		writeFile(t, filepath.Join(f.players, name, file), content)
	}
	stored := func(folder, file, content string) {
		writeFile(t, filepath.Join(f.store, folder, file), content)
	}

	const mac = "kari-nordmann"
	player(mac, "svar.jsonl", lines(answers(1)))
	player(mac, "bonus.jsonl", lines(tones(1)))
	player(mac, "framgang.json", progress(12, dateAgo(1)))
	player("ola", "svar.jsonl", lines(answers(2)))
	player("ola", "framgang.json", progress(5, dateAgo(9)))
	// no player: the name can't be one
	player("Kopi av ola", "svar.jsonl", lines(answers(3)))

	account, guest := accountName[1:]+".json", guestName[1:]+".json"
	stored("framgang", account, document(t, "Åse <3", game{
		"svar.jsonl":    lines(answers(3)),
		"bonus.jsonl":   lines(tones(3)),
		"framgang.json": progress(31, dateAgo(0)),
	}))
	stored("kontoar", account, `{"made":"2025-10-01T08:00:00Z"}`)
	packed := files.PackLines(slices.Values(answers(5)))
	stored("gjester", guest, document(t, "", game{
		"svar.jsonl": packed}))
	stored("gjester", "new.json", document(t, "", game{
		"svar.jsonl": answers(1)[0]}))
	stored("gjester", "broken.json", "{")

	// one who played as a guest, in English, and then got an account:
	// the guest's document stays as it was that day
	played, named := answers(4), englishTones()
	stored("framgang", "wasguest.json", document(t, "Nora", game{
		"svar.jsonl":    lines(played),
		"bonus.jsonl":   lines(named),
		"framgang.json": progress(8, dateAgo(1)),
	}))
	stored("gjester", "nora.json", document(t, "", game{
		"svar.jsonl":    lines(played[:200]),
		"bonus.jsonl":   lines(named[:9]),
		"framgang.json": progress(6, dateAgo(1)),
	}))
	// one who played over midnight, first in a game that wrote UTC. The
	// streak has freezes, which the game has no more
	stored("gjester", "nightowl.json", document(t, "Uggla", game{
		"svar.jsonl": lines([]string{
			answerAt("2025-12-01T23:30:00Z"),
			answerAt("2025-12-02T10:00:00+01:00")}),
		"framgang.json": strings.Replace(progress(9, dateAgo(3)),
			"{", `{"freezes":2,`, 1),
	}))

	for date, events := range sessions() {
		stored("funnel", date+".jsonl", lines(events))
	}
	writeFile(t, f.visits, lines(visits()))
	return f
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	err := os.MkdirAll(filepath.Dir(path), 0o755)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(path, []byte(content), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

func lines(list []string) string {
	return strings.Join(list, "\n") + "\n"
}

// game is a browser game's files, by name.
type game map[string]string

// document is what the server keeps of an account or a guest.
func document(t *testing.T, name string, g game) string {
	t.Helper()
	kept := map[string]string{}
	for file, content := range g {
		kept[gameFolder+file] = content
	}
	data, err := json.Marshal(map[string]any{
		"lagra": "2025-11-20T18:00:00Z",
		"namn":  name,
		"filer": kept,
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func progress(streak int, last string) string {
	return fmt.Sprintf(`{"stars":%d,"xp":%d,"bestLevel":%d,`+
		`"streakDays":%d,"streakLast":%q,"lang":"nn"}`,
		streak*3, streak*170, streak%7, streak, last)
}

// mistake is a shape heard and taken for another, some times.
type mistake struct{ heard, chosen, times int }

// mistakes are what each player mixes up, by kind: intervals, chords,
// scales and scale steps. A player makes them n times over. More kinds
// of chords than are shown are mixed up, and the last of them equally
// often.
var mistakes = [][]mistake{
	{{7, 8, 11}, {8, 7, 10}, {10, 11, 9}, {4, 6, 8}, {6, 4, 6},
		{5, 6, 5}, {0, 1, 4}, {2, 3, 3}, {9, 10, 2}, {1, 0, 1}},
	{{0, 5, 4}, {1, 2, 3}, {4, 5, 2}, {6, 7, 1}, {6, 5, 1},
		{0, 1, 1}, {8, 9, 1}, {10, 9, 1}, {3, 2, 1}, {9, 10, 1}},
	{{4, 5, 5}, {2, 3, 3}, {1, 10, 1}, {1, 2, 1}},
	{{6, 0, 2}, {3, 4, 1}},
}

// answers is a player's svar.jsonl. n is the player's own number, and
// decides how much they have played, and how well.
func answers(n int) []string {
	var list []string
	at := time.Date(2025, 11, n, 7, 0, 0, 0, today.Location())
	if n == 2 {
		at = at.UTC() // an older game, which wrote UTC
	}
	add := func(kind, shape, chosen int) {
		i := len(list)
		at = at.Add(time.Duration(37+n*i%50) * time.Minute)
		source := pick(i, "leksjon", "spel", "fri",
			"repetisjon", "weeklyTest", "anna", "")
		device := pick(i/9, "mac", "telefon", "nett", "")
		list = append(list, fmt.Sprintf(`{"time":%q,`+
			`"kind":%d,"shape":%d,"chosen":%d,"style":%d,`+
			`"root":%d,"millis":%d,"replays":%d,`+
			`"source":%q,"device":%q,"midi":[60,64]}`,
			at.Format(time.RFC3339Nano), kind, shape,
			chosen, i%3, 14+(i*5)%30, (i*733)%65000,
			(i*n)%4, source, device))
	}
	for kind, shapes := range []int{12, 11, 11, 7} {
		for shape := range shapes {
			for range 1 + (shape*n+kind)%(3+n) {
				add(kind, shape, shape)
			}
		}
		for _, m := range mistakes[kind] {
			for range m.times * n {
				add(kind, m.heard, m.chosen)
			}
		}
	}
	add(0, 3, -1)  // given up: no answer chosen
	add(4, 0, 0)   // a kind of a game newer than this program
	add(-1, 0, 0)  // and one that never was
	// the augmented and diminished intervals, asked for in writing
	add(0, 12, 13)
	for range n + 2 {
		add(0, 16, 17) // the tritone, spelt the other way
		add(0, 12, 2)
		add(0, 22, 22)
	}
	return append(list, "", `{"time":"2025-11-0`,
		`{"shape":"three"}`)
}

func pick(i int, from ...string) string { return from[i%len(from)] }

// answerAt is one answer, given at a time written as RFC 3339.
func answerAt(at string) string {
	return fmt.Sprintf(`{"time":%q,"kind":0,"shape":3,"chosen":3,`+
		`"root":28,"millis":1200,"source":"spel",`+
		`"device":"telefon"}`, at)
}

// englishTones is a bonus.jsonl from a game set to English, where b is
// the Norwegian h, and bb the Norwegian b.
func englishTones() []string {
	var list []string
	at := time.Date(2025, 11, 4, 20, 0, 0, 0, today.Location())
	add := func(times, midi int, tone, typed, result string) {
		for range times {
			at = at.Add(31 * time.Minute)
			list = append(list, fmt.Sprintf(`{"time":%q,`+
				`"shape":4,"tone":%q,"typed":%q,`+
				`"result":%q,"midi":%d}`,
				at.Format(time.RFC3339Nano), tone,
				typed, result, midi))
		}
	}
	add(3, 71, "b", "b", "stjerne")
	add(2, 59, "b", "c", "feil")
	add(3, 70, "bb", "bb", "sein")
	add(4, 66, "f#", "f#", "stjerne")
	add(3, 60, "c", "b", "feil")
	return list
}

// tones is a player's bonus.jsonl: naming the hidden tone. The lines are
// old ones, which do not have the tone's number.
func tones(n int) []string {
	var list []string
	at := time.Date(2025, 11, n, 20, 0, 0, 0, today.Location())
	add := func(times int, tone, typed, result string) {
		for range times {
			at = at.Add(31 * time.Minute)
			list = append(list, fmt.Sprintf(`{"time":%q,`+
				`"shape":4,"tone":%q,"typed":%q,`+
				`"result":%q}`,
				at.Format(time.RFC3339Nano), tone,
				typed, result))
		}
	}
	add(5, "c", "c", "stjerne")
	add(n, "fiss", "fiss", "sein")
	add(2, "fiss", "f", "feil")
	add(2, "fiss", "ess", "feil")
	add(1, "ass", "", "hoppa")
	add(3, "ass", "a", "feil")
	add(2*n, "ass", "ass", "stjerne")
	add(1, "b", "h", "feil") // too few to say anything
	add(2, "h", "", "feil")
	add(1, "h", "", "ukjend")
	return list
}

// sessions is what the page says of how far each visit came, by the
// date the server got it. An event is its name, and its value after an
// equals sign. The last visits are too old to be counted.
func sessions() map[string][]string {
	days := map[string][]string{}
	id := 0
	visitAt := func(ago, hour int, events ...string) {
		id++
		y, m, d := today.AddDate(0, 0, -ago).Date()
		from := time.Date(y, m, d, hour, 10, 0, 0, today.Location())
		for i, e := range events {
			at := from.Add(time.Duration(i) * time.Second).UTC()
			name, value, found := strings.Cut(e, "=")
			if !found {
				value = "0"
			}
			line := fmt.Sprintf(`{"t":%q,"s":"s%d",`+
				`"k":"finger","e":%q,"v":%s}`,
				at.Format(time.RFC3339), id, name, value)
			date := at.Format(time.DateOnly)
			days[date] = append(days[date], line)
		}
	}
	visit := func(ago int, events ...string) {
		visitAt(ago, 12, events...)
	}
	visit(1, "load_start")
	for range 2 {
		visit(1, "load_start", "load_done=2100")
	}
	for range 3 {
		visit(1, "load_done=1400", "screen:home", "fps=58",
			"fps=31")
	}
	for range 4 {
		visit(2, "load_done=990", "sound", "screen:home",
			"screen:exercise", "answer=1", "answer", "fps=60")
	}
	for range 5 {
		visit(2, "load_done", "sound", "screen:exercise",
			"answer", "screen:result")
	}
	for range 6 {
		visit(12, "load_done=5000", "screen:something_new")
	}
	for range 6 { // as many
		visit(12, "load_done=5000", "screen:settings")
	}
	// most give up: how long the load takes is then not known
	visit(3, "load_start", "load_done=3000", "screen:home",
		"screen:weekly_test_answers")
	for range 3 {
		visit(3, "load_start")
	}
	// the first of the days shown, just after midnight: in UTC, and so
	// by the file's name, it is the day before
	visitAt(13, 0, "load_done=1700", "screen:rhythm")
	visit(14, "load_done=1", "screen:stats")
	for range 7 {
		visit(20, "load_done=1", "screen:stats")
	}
	return days
}

// visits is the log of the front page's opened game (-besok).
func visits() []string {
	var list []string
	add := func(ago, times int, guest, device, from string) {
		at := today.AddDate(0, 0, -ago).Format(time.RFC3339)
		for range times {
			list = append(list, fmt.Sprintf(`{"tid":%q,`+
				`"gjest":%q,"eining":%q,"stad":"Oslo",`+
				`"fra":%q}`, at, guest, device, from))
		}
	}
	add(5, 3, "a", "mobil", "https://example.org/side?x=1")
	add(5, 1, "b", "datamaskin", "")
	add(1, 2, "a", "mobil", "example.com")
	add(1, 1, "a", "mobil", "http://example.edu/x") // as many as .net
	add(1, 1, "c", "nettbrett", "")
	add(0, 1, "a", "mobil", "http://example.net")
	add(0, 1, "b", "datamaskin", "")
	add(0, 1, "d", "klokke", "")
	return list
}

// homeWithGame is a home folder with the Mac's game in it, and an adb
// that stands in for a phone: it has answers, and nothing more.
func homeWithGame(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	for _, config := range []string{"Library/Application Support",
		".config"} { // the Mac's, and Linux's
		dir := filepath.Join(home, config, "gehoer")
		writeFile(t, filepath.Join(dir, "svar.jsonl"),
			lines(answers(1)[:3]))
		writeFile(t, filepath.Join(dir, "framgang.json"),
			progress(4, "2025-11-04"))
	}
	phone := filepath.Join(home, "phone.jsonl")
	writeFile(t, phone, lines(answers(1)[2:5]))
	adb := filepath.Join(home, "bin", "adb")
	writeFile(t, adb, `#!/bin/sh
case "$5" in
*svar.jsonl) cat "`+phone+`" ;;
*bonus.jsonl) echo "run-as: package not debuggable" ;;
*) exit 1 ;;
esac
`)
	if err := os.Chmod(adb, 0o700); err != nil {
		t.Fatal(err)
	}
	return home
}
