package main

// A made-up player who has answered much, for -iphone8 -answers: the game
// reads every answer when it opens, so how fast it opens depends on them.
//
// Before the page is timed, a page with nothing but this in it puts the
// log in the browser's localStorage, by the keys and in the parts that
// the game itself uses (internal/files/parts.go, packed.go).

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
	"time"

	"gehoer/internal/files"
)

const (
	answersPage = "/devtools-answers"
	answersKey  = "/gehoer-lagra/gehoer/svar.jsonl"
	// the most a part of a log holds, as the game cuts it
	answersPart = 64 << 10
)

// madeUp is the player asked for on the command line.
type madeUp struct {
	answers int
	packed  bool
}

// lines is the player's log, as random as a real one, and always the
// same: an answer every few minutes, one in five of them wrong.
func (m madeUp) lines() []string {
	r := rand.New(rand.NewPCG(1, 2))
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC).
		Add(-time.Duration(m.answers) * 7 * time.Minute)
	sources := []string{"spel", "spel", "leksjon", "repetisjon"}
	lines := make([]string, m.answers)
	for i := range lines {
		at = at.Add(time.Duration(1+r.Int64N(8e8)) *
			time.Microsecond)
		shape, low := r.IntN(12), 40+r.IntN(30)
		chosen := shape
		if r.IntN(5) == 0 {
			chosen = r.IntN(12)
		}
		lines[i] = fmt.Sprintf(`{"time":%q,"kind":0,"shape":%d,`+
			`"chosen":%d,"style":%d,"root":%d,"millis":%d,`+
			`"replays":%d,"source":%q,"device":"telefon",`+
			`"midi":[%d,%d]}`, at.Format(time.RFC3339Nano),
			shape, chosen, r.IntN(3), 21+r.IntN(14),
			300+r.IntN(9000), r.IntN(8)/7,
			sources[r.IntN(4)], low, low+shape+1)
	}
	return lines
}

func partKey(n int) string { return fmt.Sprint(answersKey, "#", n) }

// entries is the log as it lies in the browser, a part to each entry.
func (m madeUp) entries() map[string]string {
	lines := m.lines()
	if m.packed {
		// a line to each piece, and then the last answers
		log := files.PackLines(slices.Values(lines))
		lines = strings.Split(strings.TrimSuffix(log, "\n"), "\n")
	}
	entries := map[string]string{}
	var part strings.Builder
	end := func() {
		if part.Len() > 0 {
			entries[partKey(len(entries)+1)] = part.String()
			part.Reset()
		}
	}
	for _, line := range lines {
		if part.Len()+len(line) >= answersPart {
			end()
		}
		part.WriteString(line + "\n")
		if files.IsPacked(line) {
			end()
		}
	}
	end()
	return entries
}

// serve answers with the page that puts the log in place. It says so, or
// why not, in its title.
func (m madeUp) serve(w http.ResponseWriter, _ *http.Request) {
	entries, err := json.Marshal(m.entries())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// a browser gone away shows as a page that never says "ready"
	_, _ = io.WriteString(w, `<title></title><script>
try {
  for (const [k, v] of Object.entries(`+string(entries)+`))
    localStorage.setItem(k, v);
  // well after its load is told, or that is taken for the game's page
  onload = () => setTimeout(() => { document.title = "ready"; }, 100);
} catch (e) { document.title = "refused: " + e; }
</script>`)
}

// putInPlace opens that page, at the site of the page to be timed, and
// waits until the log is there.
func (m madeUp) putInPlace(ws *socket, site string) {
	var none struct{}
	ws.call("Page.navigate",
		map[string]any{"url": site + answersPage}, &none)
	for range 200 {
		var r struct{ Result struct{ Value string } }
		ws.call("Runtime.evaluate",
			map[string]any{"expression": "document.title"},
			&r)
		switch r.Result.Value {
		case "ready":
			return
		case "":
			time.Sleep(50 * time.Millisecond)
		default:
			fail(errors.New("the answers: " + r.Result.Value))
		}
	}
	fail(errors.New("the answers were not put in place"))
}
