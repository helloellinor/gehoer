package main_test

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// What Gehørsanalyse shows, held as it is, byte for byte.
//
// The program is built and run as it is on the server, on a folder of
// made-up players (pindata_test.go), and all it answers is compared
// with the files in testdata. The test knows the program only from the
// outside: its flags, its addresses and its files. So the code can be
// renamed and moved about, and this file need not change with it.
//
// It tells that a number is the same as before, not that it is right.
//
// When a page is meant to change, write the files anew, and read the
// difference before it is committed:
//
//	go test ./cmd/analyse -run Pin -update

var update = flag.Bool("update", false, "write testdata anew")

func TestPin(t *testing.T) {
	program := buildProgram(t)

	t.Run("pages", func(t *testing.T) {
		folder := makeFolder(t)
		s := startServer(t, program, "-data", folder.players,
			"-lagring", folder.store, "-besok", folder.visits)
		for file, path := range map[string]string{
			"all.html":     "/",
			"player.html":  "/?spelar=kari-nordmann",
			"account.html": "/?spelar=" + accountName,
			"guest.html":   "/?spelar=" + guestName,
			"nobody.html":  "/?spelar=ingen",
		} {
			compare(t, file, s.get(path).body)
		}
		compare(t, "replies.txt", askAll(s))
	})

	t.Run("nothing to show", func(t *testing.T) {
		s := startServer(t, program, "-data", t.TempDir())
		compare(t, "empty.html", s.get("/").body)

		visits := filepath.Join(t.TempDir(), "visits.jsonl")
		writeFile(t, visits, "")
		s = startServer(t, program, "-data", t.TempDir(),
			"-lagring", t.TempDir(), "-besok", visits)
		compare(t, "emptystore.html", s.get("/").body)
	})

	t.Run("sent to it", func(t *testing.T) {
		dir := t.TempDir()
		s := startServer(t, program, "-data", dir)
		compare(t, "sent.txt", sendAll(s)+filesIn(t, dir))
	})

	t.Run("fetched from the Mac and the phone", func(t *testing.T) {
		dir := t.TempDir()
		s := startServer(t, program, "-data", dir)
		out := run(t, program, homeWithGame(t), "-til", s.address,
			"-spelar", "ola", "hent")
		compare(t, "fetched.txt", out+filesIn(t, dir))
	})

	t.Run("command line", func(t *testing.T) {
		home := t.TempDir()
		var got strings.Builder
		for _, word := range []string{"-h", "hent", "tull"} {
			fmt.Fprintf(&got, "analyse %s\n", word)
			got.WriteString(run(t, program, home, word))
		}
		data := t.TempDir()
		for _, player := range []string{"kari-nordmann", "ola"} {
			writeFile(t, filepath.Join(data, player,
				"svar.jsonl"), "")
		}
		got.WriteString("analyse hent, not told whose\n" +
			run(t, program, home, "-til", "http://127.0.0.1:1",
				"-data", data, "hent"))
		compare(t, "command.txt", strings.ReplaceAll(got.String(),
			filepath.Dir(program), "<beside the program>"))
	})
}

// askAll is the answers that are not pages.
func askAll(s server) string {
	var got strings.Builder
	for _, path := range []string{
		"/pakka",
		"/framlegg.json",
		"/framlegg.json?spelar=ola",
		"/framlegg.json?spelar=ingen",
		"/elev.json?spelar=" + accountName,
		"/elev.json?spelar=" + guestName,
		"/elev.json?spelar=ingen",
		"/elev.json",
		"/finst-ikkje",
	} {
		fmt.Fprintf(&got, "GET %s\n%s\n", path, s.get(path))
	}
	fmt.Fprintf(&got, "GET /\n%s\n", s.get("/").kind)
	// of these, only that they are there
	for _, path := range []string{
		"/hus/Ubuntu-R.ttf",
		"/hus/sukker/bla.png",
		"/hus/sukker/flamme-tom-natt.png",
	} {
		fmt.Fprintf(&got, "GET %s\n%d\n", path, s.get(path).status)
	}
	return got.String()
}

// sendAll sends logs as `hent` does, the good and the bad.
func sendAll(s server) string {
	const (
		one = `{"time":"2025-11-03T10:00:00Z","kind":0,` +
			`"shape":3,"chosen":4,"style":1,"root":28,` +
			`"millis":900}` + "\n"
		two = `{"time":"2025-11-03T10:01:00+01:00","kind":1,` +
			`"shape":2,"chosen":2,"device":"nett",` +
			`"midi":[60]}` + "\n"
		untimed = `{"kind":1,"shape":2,"chosen":2}` + "\n"
		tone    = `{"time":"2025-11-03T10:02:00Z","shape":3,` +
			`"tone":"fiss","typed":"f","result":"feil"}` + "\n"
	)
	var got strings.Builder
	for _, c := range []struct{ query, body string }{
		{"spelar=kari&eining=telefon", one},
		{"spelar=kari&fil=svar.jsonl&eining=mac", one + two},
		{"spelar=kari&fil=svar.jsonl", one + two},
		{"spelar=kari&fil=svar.jsonl", untimed + "tull\n\n"},
		{"spelar=kari&fil=bonus.jsonl&eining=mac", tone + tone},
		{"spelar=kari&fil=framgang.json", `{"stars":4}`},
		{"spelar=kari&fil=framgang.json", `{"stars":`},
		{"spelar=kari&fil=kort.json", `{}`},
		{"spelar=..&fil=svar.jsonl", one},
		{"", one},
	} {
		fmt.Fprintf(&got, "POST /svar?%s\n%s", c.query,
			s.post("/svar?"+c.query, c.body))
	}
	return got.String()
}

var isoDate = regexp.MustCompile(`\d{4}-\d\d-\d\d`)

// compare holds got against a file in testdata. Dates near today are
// written as the number of days since, so the files need not change
// from one day to the next.
func compare(t *testing.T, file, got string) {
	t.Helper()
	got = isoDate.ReplaceAllStringFunc(got, func(date string) string {
		if n, near := daysSince(date); near {
			return fmt.Sprintf("<%d days ago>", n)
		}
		return date
	})
	path := filepath.Join("testdata", file)
	if *update {
		err := os.WriteFile(path, []byte(got), 0o644)
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := string(data)
	if got == want {
		return
	}
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := range min(len(g), len(w)) {
		if g[i] != w[i] {
			t.Errorf("%s:%d:\n got %s\nwant %s",
				path, i+1, g[i], w[i])
			return
		}
	}
	t.Errorf("%s: %d lines, want %d", path, len(g), len(w))
}
