package main

// How much memory the server takes at the worst, and how soon it then
// says that it runs. It is for one who asks, and not for every day:
//
//	GEHOER_MEASURE=36000 go test ./cmd/server -run TestMeasureLoad -v
//
// The number is how many answers each account has; 36000 is some 8 MB, all
// that there is room for. GOMEMLIMIT is handed on to the server.
// Never against a server that anyone uses: it starts one of its own.

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"gehoer/internal/drill"
	saved "gehoer/internal/files"
)

// nextBegins is how long there is between two that begin to ask.
const nextBegins = 3 * time.Millisecond

// load is what the many who ask have in common.
type load struct {
	t       *testing.T
	at      string
	ctx     context.Context
	client  *http.Client
	all     sync.WaitGroup
	mu      sync.Mutex
	answers map[string]int // how many of each kind and status
}

// ask sends one request from the address, and takes the answer as slowly
// as slow says.
func (l *load) ask(kind, from, method, path, session string, body io.Reader,
	slow time.Duration) {
	r, err := http.NewRequestWithContext(l.ctx, method,
		"http://"+l.at+pathRoot+"/"+path, body)
	if err != nil {
		l.t.Error(err)
		return
	}
	if session != "" {
		r.Header.Set("Authorization", "Bearer "+session)
	}
	if from != "" { // else it is from the machine itself
		r.Header.Set("X-Forwarded-For", from)
	}
	res, err := l.client.Do(r)
	status := 0
	if err != nil {
		l.failed(err)
	} else {
		status = res.StatusCode
		piece := make([]byte, 1024)
		for err == nil && slow > 0 && l.ctx.Err() == nil {
			_, err = res.Body.Read(piece)
			time.Sleep(slow)
		}
		_, _ = io.Copy(io.Discard, res.Body)
		_ = res.Body.Close()
	}
	if l.ctx.Err() != nil {
		return // it is over
	}
	l.mu.Lock()
	l.answers[fmt.Sprint(kind, " ", status)]++
	l.mu.Unlock()
}

// failed counts an error by its innermost cause: the machine that asks
// may run out of ports before the server has too much to do.
func (l *load) failed(err error) {
	if l.ctx.Err() != nil {
		return // it is over
	}
	for errors.Unwrap(err) != nil {
		err = errors.Unwrap(err)
	}
	l.mu.Lock()
	l.answers["error: "+err.Error()]++
	l.mu.Unlock()
}

// many has n of them ask, over and over until it is over.
func (l *load) many(n int, ask func(who, time int)) {
	for who := range n {
		l.all.Go(func() {
			// a Mac lets no more than 128 wait to be let in, and
			// turns the next away before the server knows of it
			time.Sleep(time.Duration(who) * nextBegins)
			for i := 0; l.ctx.Err() == nil; i++ {
				ask(who, i)
			}
		})
	}
}

// drip is a body of which a little comes now and then.
type drip struct{ ctx context.Context }

func (d drip) Read(p []byte) (int, error) {
	select {
	case <-d.ctx.Done():
		return 0, io.EOF
	case <-time.After(time.Second):
		p[0] = ' '
		return 1, nil
	}
}

func TestMeasureLoad(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("GEHOER_MEASURE"))
	if n <= 0 {
		t.Skip("only for one who asks: GEHOER_MEASURE")
	}
	lasts := 60 * time.Second
	if text := os.Getenv("GEHOER_MEASURE_TIME"); text != "" {
		var err error
		if lasts, err = time.ParseDuration(text); err != nil {
			t.Fatal(err)
		}
	}
	x, _ := newMerger(t)
	const accounts, crowd = 6, 12
	log := func(who string, n int) string {
		var out strings.Builder
		for i := range n {
			fmt.Fprintf(&out, `{"time":"2026-%02d-%02dT%02d:%02d:%02d`+
				`+01:00","shape":%d,"chosen":%d,"root":%d,"ms":1234,`+
				`"level":7,"up":true,"kind":"interval","who":"%s",`+
				`"n":%d}`+"\n", 1+i/40000%12, 1+i/1440%28, i/60%24,
				i%60, i%59, i%12, i%11, 40+i%30, who, i)
		}
		return out.String()
	}
	document := func(who string, n int) []byte {
		cards := map[string]any{}
		for i := range n / 12 {
			cards[fmt.Sprint("card-", i)] = map[string]any{
				"lastReview": "2026-12-01T10:00:00+01:00",
				"due":        "2026-12-09T10:00:00+01:00",
				"stability":  3.5, "difficulty": 4.5}
		}
		return []byte(asJSON(t, map[string]any{"versjon": 1,
			"filer": map[string]string{
				progressKey: fmt.Sprintf(`{"xp":%d}`, n*10),
				cardsKey:    asJSON(t, map[string]any{"cards": cards}),
				answersKey:  log(who, n)}}))
	}
	gz := func(data []byte) []byte {
		var out bytes.Buffer
		z := gzip.NewWriter(&out)
		_, _ = z.Write(data)
		_ = z.Close()
		return out.Bytes()
	}

	// three devices for each account, that have gone apart
	devices := make([][3]string, accounts)
	bodies := [3][]byte{document("a", n), document("b", n/2),
		document("c", n/4)}
	added := [3][]byte{}
	for i, body := range bodies {
		added[i] = gz([]byte(asJSON(t, map[string]any{
			"document": json.RawMessage(body)})))
	}
	x.s.hits = nil
	for i := range devices {
		x.s.hits = map[string][]time.Time{}
		first := x.codeAccount()
		devices[i] = [3]string{first, x.oneMore(first), x.oneMore(first)}
		// so that there is something large to fetch from the start
		if w := x.do("PUT", "/gehoer-lagring/framgang", first,
			bodies[0]); w.Code >= 300 {
			t.Fatalf("the first progress: %d", w.Code)
		}
	}
	for i := range 1000 { // the codes of a thousand others
		if err := os.WriteFile(filepath.Join(x.s.dir, "kodar",
			fmt.Sprintf("other%d", i)), []byte("another"),
			0o600); err != nil {
			t.Fatal(err)
		}
	}
	// what is small to send and large to work on
	much := gz([]byte(asJSON(t, map[string]any{"document": json.RawMessage(
		document("much", n*4))})))
	packed := []byte(asJSON(t, map[string]any{"versjon": 1,
		"filer": map[string]string{progressKey: `{"xp":1}`,
			answersKey: saved.PackLines(func(y func(string) bool) {
				line := strings.Repeat("a", 500)
				for i := range n * 10 {
					if !y(fmt.Sprintf(`{"n":%d,"a":"%s"}`, i, line)) {
						return
					}
				}
			})}}))
	t.Logf("sent: %.1f, %.1f and %.1f MB plain; %.2f MB that is much "+
		"larger unpacked, and %.2f MB in packed logs", mb(bodies[0]),
		mb(bodies[1]), mb(bodies[2]), mb(much), mb(packed))

	at, pid, kill := runServer(t, x.s.dir)
	defer kill()
	quiet := rss(t, pid)
	ctx, stop := context.WithTimeout(context.Background(), lasts)
	defer stop()
	started := time.Now()
	l := &load{t: t, at: at, ctx: ctx, answers: map[string]int{},
		client: &http.Client{Transport: &http.Transport{
			MaxIdleConnsPerHost: 2000, DisableCompression: true}}}
	from := func(who, i int) string { // another each time: no rate limit
		return fmt.Sprintf("10.%d.%d.%d", who%250, i/250%250, i%250)
	}

	for d := range 3 {
		l.many(accounts, func(who, i int) {
			l.ask("whole", from(who+10*d, i), "PUT", "framgang",
				devices[who][d], bytes.NewReader(bodies[d]), 0)
		})
		l.many(accounts, func(who, i int) {
			l.ask("added", from(who+10*d+30, i), "PUT",
				"progress/added", devices[who][d],
				bytes.NewReader(added[d]), 0)
		})
	}
	l.many(accounts, func(who, i int) {
		l.ask("much", from(who+60, i), "PUT", "progress/added",
			devices[who][0], bytes.NewReader(much), 0)
		l.ask("packed", from(who+70, i), "PUT", "framgang",
			devices[who][0], bytes.NewReader(packed), 0)
	})
	l.many(crowd, func(who, i int) {
		l.ask("marks", from(who+80, i), "GET", "progress/marks",
			devices[who%accounts][1], nil, 0)
	})
	l.many(300, func(who, i int) {
		l.ask("konto", from(who, 40000+i), "GET", "konto",
			devices[who%accounts][1], nil, 0)
	})
	l.many(crowd, func(who, i int) {
		l.ask("utfordring", from(who+120, i), "POST", "utfordring", "",
			nil, 0)
	})
	// those who fetch slowly, and those who send slowly
	l.many(100, func(who, i int) {
		l.ask("fetched", from(who, 60000+i), "GET", "framgang",
			devices[who%accounts][1], nil, 100*time.Millisecond)
	})
	l.many(300, func(who, i int) {
		l.ask("dripping", from(who, 50000+i+who), "PUT", "framgang",
			devices[who%accounts][2], drip{ctx}, 0)
		time.Sleep(100 * time.Millisecond)
	})
	// and those who say nothing at all
	for range 300 {
		if c, err := net.Dial("tcp", at); err == nil {
			defer c.Close()
		}
		time.Sleep(nextBegins)
	}

	// Målsjefen's reader waits five seconds for this
	var slowestKonto atomic.Int64
	l.all.Go(func() {
		for ctx.Err() == nil {
			begun := time.Now()
			l.ask("the reader's konto", "", "GET", "konto",
				devices[0][1], nil, 0)
			slowestKonto.Store(max(slowestKonto.Load(),
				int64(time.Since(begun))))
			time.Sleep(50 * time.Millisecond)
		}
	})
	var slowest atomic.Int64
	var asked, dead atomic.Int64
	l.all.Go(func() { // as the watch does, but far more often
		watch := &http.Client{Timeout: 8 * time.Second}
		for ctx.Err() == nil {
			begun := time.Now()
			res, err := watch.Get("http://" + at + pathRoot + "/")
			if err != nil {
				t.Logf("the watch got no answer after %v: %v",
					time.Since(started).Round(time.Millisecond), err)
				// this machine may be the one that has no more room,
				// and then the server was never asked
				if !errors.Is(err, syscall.ENOBUFS) {
					dead.Add(1)
				}
			} else if res.StatusCode != 200 {
				dead.Add(1)
			}
			if err == nil {
				_ = res.Body.Close()
			}
			slowest.Store(max(slowest.Load(), int64(time.Since(begun))))
			asked.Add(1)
			time.Sleep(50 * time.Millisecond)
		}
	})
	var sizes []int
	for ctx.Err() == nil {
		sizes = append(sizes, rss(t, pid))
		time.Sleep(100 * time.Millisecond)
	}
	l.all.Wait()
	time.Sleep(5 * time.Second)
	after := rss(t, pid)
	most := slices.Max(sizes)
	slices.Sort(sizes)
	t.Logf("memory (RSS), MB: %d quiet, %d half of the time, %d at the "+
		"most, %d five seconds after; GOMEMLIMIT %q", quiet>>10,
		sizes[len(sizes)/2]>>10, most>>10, after>>10,
		os.Getenv("GOMEMLIMIT"))
	t.Logf("asked %d times whether it runs: %v at the slowest, %d "+
		"without an answer", asked.Load(),
		time.Duration(slowest.Load()).Round(time.Millisecond), dead.Load())
	t.Logf("GET konto: %v at the slowest, with %d codes",
		time.Duration(slowestKonto.Load()).Round(time.Millisecond),
		1000+3*accounts)
	for _, k := range slices.Sorted(func(yield func(string) bool) {
		for k := range l.answers {
			if !yield(k) {
				return
			}
		}
	}) {
		t.Logf("%6d × %s", l.answers[k], k)
	}
	if dead.Load() > 0 || slowest.Load() > int64(4*time.Second) {
		t.Error("the watch would come near to killing it")
	}
	var marks drill.Marks
	w := x.do("GET", "/gehoer-lagring/progress/marks", devices[0][0], nil)
	if json.Unmarshal(w.Body.Bytes(), &marks) != nil {
		t.Errorf("what is kept can't be read afterwards: %d", w.Code)
	}
}

// rss is how much memory the process has just now, in kB.
func rss(t *testing.T, pid int) int {
	out, err := exec.Command("ps", "-o", "rss=", "-p",
		strconv.Itoa(pid)).Output()
	size, bad := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || bad != nil {
		t.Fatalf("the server is gone: %v", err)
	}
	return size
}
