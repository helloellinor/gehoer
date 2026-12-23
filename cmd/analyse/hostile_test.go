package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"gehoer/internal/files"
)

// Anyone can play as a guest, and send any document. These tests are of
// what no game would write.

const soundAnswer = `{"time":"2026-12-01T09:00:00Z","shape":3,"chosen":4}`

// guestStore is a server's folder with these guests' logs in it.
func guestStore(t testing.TB, guests map[string][2]string) *store {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "gjester"), 0o700); err != nil {
		t.Fatal(err)
	}
	for id, logs := range guests {
		writeGuest(t, dir, id, logs[0], logs[1])
	}
	return &store{folder: t.TempDir(), server: dir}
}

func writeGuest(t testing.TB, dir, id, answers, tones string) {
	t.Helper()
	data, err := json.Marshal(document{Files: map[string]string{
		gameFolder + answersFile: answers,
		gameFolder + tonesFile:   tones,
	}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "gjester", id+".json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func ask(s *store, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	site{s}.routes().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w
}

// wholePage reports whether all of a page came.
func wholePage(w *httptest.ResponseRecorder) bool {
	return w.Code == http.StatusOK &&
		strings.HasSuffix(w.Body.String(), "</html>\n")
}

// A line with a number the game can't write is not counted, and told of.
func TestUnsoundLines(t *testing.T) {
	at := func(rest string) string {
		return `{"time":"2026-12-01T09:00:00Z",` + rest + `}`
	}
	many := strings.Repeat("60,", 16) + "60"
	bad := []string{
		at(`"shape":-1`), at(`"shape":23`), at(`"shape":2000000000`),
		at(`"kind":1,"shape":11`), at(`"kind":3,"shape":7`),
		at(`"kind":-1`), at(`"kind":4`),
		at(`"chosen":-2`), at(`"chosen":23`),
		at(`"style":-1`), at(`"style":3`),
		at(`"root":-1`), at(`"root":100`),
		at(`"millis":-1`), at(`"replays":-1`),
		at(`"midi":[-1]`), at(`"midi":[128]`),
		at(`"midi":[` + many + `]`),
		at(`"shape":1e99`), at(`"shape":"three"`),
		at(`"source":"` + strings.Repeat("x", longestLine) + `"`),
		`{"time":"9999-01-01T00:00:00Z"}`,
		`{"time":"0001-01-01T00:00:01Z"}`,
		`{}`, `[]`, `null`, `{"time":`, "\x00\xff",
	}
	for _, line := range bad {
		log := []byte(line + "\n" + soundAnswer)
		got, unread := parseLog[answer](log)
		if len(got) != 1 || unread != 1 {
			t.Errorf("%.60s: %d answers, %d unread; want 1, 1",
				line, len(got), unread)
		}
	}

	tone := `"tone":"c","result":"feil"`
	for _, line := range []string{
		at(`"tone":"løynd","result":"feil"`), at(`"tone":"c"`),
		at(tone + `,"typed":"noko heilt anna"`),
		at(tone + `,"shape":23`), at(tone + `,"shape":-1`),
		at(tone + `,"midi":128`), at(tone + `,"played":-1`),
	} {
		log := []byte(line + "\n" + at(tone))
		got, unread := parseLog[toneRound](log)
		if len(got) != 1 || unread != 1 {
			t.Errorf("%.60s: %d rounds, %d unread; want 1, 1",
				line, len(got), unread)
		}
	}
}

// hostileLogs are some that would take much time or room, each about as
// large as the server takes from a guest (cmd/server's maxGuestSize).
func hostileLogs() map[string]string {
	const size = 2 << 20
	fill := func(line func(i int) string) string {
		var b strings.Builder
		for i := 0; b.Len() < size*3/4; i++ {
			b.WriteString(line(i))
		}
		return b.String()
	}
	timed := func(i int, rest string) string {
		at := time.Date(2026, 1, 1, 0, 0, i, 0, time.UTC)
		return fmt.Sprintf(`{"time":%q%s}`+"\n",
			at.Format(time.RFC3339), rest)
	}
	// more than is unpacked, and as many lines as there can be
	bomb := files.PackLines(func(yield func(string) bool) {
		for range 30 << 20 {
			if !yield("1") {
				return
			}
		}
	})
	return map[string]string{
		"bomb": bomb[:min(len(bomb), size)],
		"huge shape": fill(func(i int) string {
			return timed(i, `,"shape":2000000000`)
		}),
		"sources": fill(func(i int) string {
			return timed(i, fmt.Sprintf(`,"source":"s%d",`+
				`"device":"d%d"`, i, i))
		}),
		"dates": fill(func(i int) string {
			at := time.Date(1, 1, 1+i, 0, 0, 0, 0, time.UTC)
			return `{"time":"` + at.Format(time.RFC3339) + "\"}\n"
		}),
		"short lines": fill(func(int) string { return "1\n" }),
		"pieces": fill(func(int) string {
			return "gehoer-packed/"
		}),
		"nested pieces": fill(func(int) string {
			return `{"gehoer-packed/":`
		}),
		"nested pieces in lines": fill(func(i int) string {
			if i%200 == 0 {
				return "\n"
			}
			return `{"gehoer-packed/":`
		}),
	}
}

// processorTime is how long this program has been worked on so far. While
// it waits for its turn on a busy machine, the time stands still.
func processorTime(t *testing.T) time.Duration {
	t.Helper()
	var u syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &u); err != nil {
		t.Fatal(err)
	}
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}

// cost is the work of making one page.
type cost struct {
	time time.Duration // the processor's
	mb   uint64        // all that was asked for, given back or not
}

// askWithBadGuest makes the page of a good guest and one with this log.
func askWithBadGuest(t *testing.T, log string) (*store,
	*httptest.ResponseRecorder, cost) {
	t.Helper()
	s := guestStore(t, map[string][2]string{
		"good-guest": {soundAnswer, ""},
		"bad-guest":  {log, log},
	})
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := processorTime(t)
	w := ask(s, "/")
	took := processorTime(t) - start
	runtime.ReadMemStats(&after)
	return s, w, cost{took, (after.TotalAlloc - before.TotalAlloc) >> 20}
}

// One guest can neither stop the page for all, nor change what is said
// of another, nor make it slow, long or hungry.
//
// Slow is not told by the clock: a limit in seconds failed on a busy
// machine, with nothing wrong. Two things tell of it that the load does
// not change:
//
//   - how much memory is asked for in all. A reader that copies the rest
//     of a line at each of its cuts asks for tens of gigabytes.
//   - how the time grows with the log. Four times the log is four times
//     the work, or some more; for a reader that looks through the rest of
//     the line at each cut it is sixteen times. Both are timed here, one
//     after the other, so a slow machine is slow for both.
func TestOneGuestCantStopThePage(t *testing.T) {
	const (
		mostMB     = 2000
		mostGrowth = 9 // between 4 and 16
		// less is no trouble, and too short to compare
		noTrouble = 500 * time.Millisecond
	)
	for name, log := range hostileLogs() {
		t.Run(name, func(t *testing.T) {
			_, _, quarter := askWithBadGuest(t, log[:len(log)/4])
			s, w, whole := askWithBadGuest(t, log)
			growth := float64(whole.time) / float64(quarter.time)
			t.Logf("%v, %.1f times a quarter's %v; %d MB in all, "+
				"a page of %d kB", whole.time, growth,
				quarter.time, whole.mb, w.Body.Len()>>10)

			if !wholePage(w) || w.Body.Len() > 200<<10 {
				t.Errorf("status %d, %d bytes",
					w.Code, w.Body.Len())
			}
			if whole.mb > mostMB {
				t.Errorf("%d MB in all, want at most %d",
					whole.mb, mostMB)
			}
			if whole.time > noTrouble && growth > mostGrowth {
				t.Errorf("four times the log took %.1f times "+
					"the work", growth)
			}
			got := analyse("~good-guest", s.read("~good-guest"))
			if got.Answers != 1 || got.Unread != 0 {
				t.Errorf("the other guest: %d answers, "+
					"%d unread", got.Answers, got.Unread)
			}
		})
	}
}

// Only players there are can be asked for, whatever the name looks like.
func TestNoPathFromAName(t *testing.T) {
	s := guestStore(t, map[string][2]string{"guest": {soundAnswer, ""}})
	secret, err := json.Marshal(document{Name: "LØYNDOM",
		Files: map[string]string{
			gameFolder + answersFile: soundAnswer}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(s.server, "secret.json")
	if err := os.WriteFile(path, secret, 0o600); err != nil {
		t.Fatal(err)
	}
	routes := map[string]int{"/": http.StatusNotFound,
		"/framlegg.json": http.StatusOK, "/elev.json": http.StatusOK}
	for _, name := range []string{"~../secret", "@../secret",
		"~../gjester/guest", "~", "@", "../data", "~guest\x00", ".."} {
		for route, want := range routes {
			w := ask(s, route+"?spelar="+url.QueryEscape(name))
			body := w.Body.String()
			if w.Code != want || strings.Contains(body, "LØYN") ||
				strings.Contains(body, `"tal":1`) {
				t.Errorf("%s %q: %d %.200s", route, name,
					w.Code, body)
			}
		}
		if _, ok := s.document(name); ok {
			t.Errorf("%q: a document", name)
		}
	}
	for _, query := range []string{"spelar=../ut",
		"spelar=ola&fil=../../ut.json", "spelar=~guest",
		"spelar=ola&fil=svar.jsonl&eining=../ut"} {
		w := httptest.NewRecorder()
		site{s}.routes().ServeHTTP(w, httptest.NewRequest("POST",
			"/svar?"+query, strings.NewReader(soundAnswer)))
		if w.Code != http.StatusBadRequest {
			t.Errorf("POST %s: %d", query, w.Code)
		}
	}
	if made := s.localPlayers(); len(made) > 0 {
		t.Errorf("folders made for what was refused: %q", made)
	}
}

// A log that is too large is refused whole and said so; `hent` sends a
// long one in parts, and tells when something was not taken.
func TestLargeLogs(t *testing.T) {
	s := &store{folder: t.TempDir()}
	server := httptest.NewServer(site{s}.routes())
	defer server.Close()

	var b strings.Builder
	n := 0
	for ; b.Len() <= largestLog+largestLog/4; n++ {
		at := time.Date(2026, 1, 1, 0, 0, n, 0, time.UTC)
		fmt.Fprintf(&b, `{"time":%q,"source":%q}`+"\n",
			at.Format(time.RFC3339), strings.Repeat("x", 100))
	}
	log := []byte(b.String())
	_, err := post(server.URL+"/svar?spelar=ola", log)
	if err == nil || !strings.Contains(err.Error(), "413") {
		t.Errorf("too large: %v, want 413", err)
	}
	if kept := s.localPlayers(); len(kept) > 0 {
		t.Errorf("kept something of it: %q", kept)
	}

	if !send(server.URL, "ola", answersFile, "mac", log) {
		t.Error("not taken in parts")
	}
	if got := len(s.read("ola").answers["ola"]); got != n {
		t.Errorf("in parts: %d answers, want %d", got, n)
	}
	if send(server.URL, "ola", progressFile, "mac", log) {
		t.Error("said to be taken, but was refused")
	}
}

func TestInParts(t *testing.T) {
	for log, want := range map[string][]string{
		"":              {""},
		"a\nb\n":        {"a\nb\n"},
		"aa\nbb\ncc\n":  {"aa\n", "bb\n", "cc\n"},
		"aaaaaaaa\nb\n": {"aaaaaaaa\n", "b\n"},
		"aaaaaaaa":      {"aaaaaaaa"},
	} {
		var got []string
		for _, part := range inParts([]byte(log), 5) {
			got = append(got, string(part))
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", log, got, want)
		}
	}
}

// Any two logs at all: the page comes, whole.
func FuzzPage(f *testing.F) {
	const at = `{"time":"2026-12-01T09:00:00Z",`
	f.Add(soundAnswer, at+`"shape":1,"tone":"fiss","typed":"f",`+
		`"result":"feil","midi":66}`)
	f.Add(at+`"kind":3,"shape":6,"chosen":-1,"style":2,"root":99,`+
		`"midi":[127]}`, "gehoer-packed/1")
	s := guestStore(f, nil)
	f.Fuzz(func(t *testing.T, answers, tones string) {
		writeGuest(t, s.server, "guest", answers, tones)
		for _, path := range []string{"/", "/?spelar=~guest"} {
			if w := ask(s, path); !wholePage(w) {
				t.Errorf("%s: %d", path, w.Code)
			}
		}
		w := ask(s, "/elev.json?spelar=~guest")
		if !json.Valid(w.Body.Bytes()) {
			t.Errorf("/elev.json: %s", w.Body)
		}
	})
}
