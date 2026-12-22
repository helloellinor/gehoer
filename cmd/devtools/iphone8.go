package main

// -iphone8: does the page open and the game start, how fast are the
// screens, and is it getting faster (Sak 259). Chrome is started headless
// and silent, with the screen of the phone Gehør is made for, an iPhone
// 8, and its touch.
//
//	go run ./cmd/devtools -iphone8                  build/tinyweb-side,
//	                                                served here
//	go run ./cmd/devtools -iphone8 <folder>         another build
//	go run ./cmd/devtools -iphone8 https://…/prøv/  a published one
//	go run ./cmd/devtools -iphone8 -against <folder> <folder>
//	                                                is the last slower
//	                                                than the first
//	                                                (against.go)
//
// It opens the page three times, each in a new profile. In each it walks
// twice through the screens (walk.go), upright and lying down, by
// touches: the first time around, pictures are made and sounds unpacked,
// so of that only the worst frame is kept, beside the other numbers. It
// writes the first frame's time and the screens' as one line at the end
// of docs/speed.jsonl, and says how that stands against the line before
// it for the same page. The screens are drawn to build/iphone8. It fails
// when the game does not start, the walk gets lost, or the page throws
// an error.
//
// The times are this machine's, and only the page's own work: what the
// graphics card does with a frame is not in them. Chrome's own slowdown
// of the processor was tried, to be like the phone's: headless, it held
// for some loads and not others, and the numbers wandered by half. An
// iPhone 8 is about four times slower than an M-series Mac; the trend is
// the same.
//
// The page's reports to the server (where players stop, the progress)
// are blocked, so a test is never counted as a player.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	// to the first frame
	startLimit = 90 * time.Second
	// between the first frame and the walk: the voice is being fetched
	restFirst = time.Second
	speedFile = "docs/speed.jsonl"
	// how many times each page is opened
	loadsEach = 3
)

// a run, as written to docs/speed.jsonl. Lines from before 2026-12-22
// have no screens, but the frames of the home screen alone, as
// frame_mean_ms and so on, and their player had answered nothing.
type run struct {
	Date        string  `json:"date"`
	Commit      string  `json:"commit"`
	Page        string  `json:"page"`
	Machine     string  `json:"machine"`
	LoadAverage float64 `json:"load_average"`
	FirstFrame  int     `json:"first_frame_ms"`
	Errors      int     `json:"errors"`
	// the player's log (answers.go)
	Answers int  `json:"answers,omitempty"`
	Packed  bool `json:"packed,omitempty"`
	// by the screen's name and how the phone is held (spot)
	Screens map[string]timing `json:"screens,omitempty"`
}

func iphone8(target string, player madeUp) {
	page := target
	if !strings.HasPrefix(target, "http") {
		page = "local"
		target = serve(target, player)
	} else {
		// nothing can be laid in a published page's storage
		player = madeUp{}
	}
	var all []loaded
	for i := range loadsEach {
		fmt.Fprintf(os.Stderr, "load %d of %d …\n", i+1, loadsEach)
		all = append(all, load(target, player, i == 0))
	}
	r := run{
		Date: time.Now().Format("2006-01-02 15:04"),
		Page: page, Machine: machine(), LoadAverage: loadAverage(),
		// now and then a load meets something slow in Chrome itself:
		// the fastest is the steadiest
		FirstFrame: int(slices.Min(firstFrames(all)) + 0.5),
		Errors:     errorsIn(all),
		Answers:    player.answers, Packed: player.packed,
		Screens: map[string]timing{},
	}
	for _, s := range spots() {
		t := middleOf(all, s)
		r.Screens[s.String()] = timing{round(t.Mean), round(t.P95),
			round(t.Worst), round(t.First)}
	}
	if page == "local" {
		// a published page is whatever was laid out there, not this
		r.Commit = commit()
	}

	before, _ := lastRun(r)
	line, _ := json.Marshal(r)
	f, err := os.OpenFile(speedFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0o644)
	if err != nil {
		fail(err)
	}
	if _, err := f.Write(append(line, '\n')); err != nil {
		fail(err)
	}
	if err := f.Close(); err != nil {
		fail(err)
	}
	report(r, before)
	fmt.Println(collections(all))
	printNoise(all)
	if r.Errors > 0 {
		os.Exit(1)
	}
}

func firstFrames(loads []loaded) []float64 {
	var v []float64
	for _, l := range loads {
		v = append(v, l.firstFrame)
	}
	return v
}

func errorsIn(loads []loaded) int {
	n := 0
	for _, l := range loads {
		n += l.errors
	}
	return n
}

// load opens the page once, in a browser of its own, walks through the
// screens twice and says what it saw. With pictures, each screen is
// drawn to a file.
func load(target string, player madeUp, pictures bool) loaded {
	startBrowser()
	defer closeBrowser()
	p := openPage(target, player)
	first, ok := p.waitFor("first frame", 0, startLimit)
	if !ok {
		p.lost(fmt.Sprint("the game did not draw its first frame in ",
			startLimit))
	}
	p.waitWayIn()
	time.Sleep(restFirst)
	visit, later := p.lap(false), p.lap(pictures)
	l := loaded{firstFrame: first.At, screens: map[spot]timing{}}
	for _, s := range spots() {
		l.screens[s] = timingOf(visit[s], later[s])
	}
	l.collections = p.collections()
	for _, e := range p.errors() {
		fmt.Fprintln(os.Stderr, "error in the page:", e)
		l.errors++
	}
	return l
}

// report says what was seen, and how it stands against the last run of
// the same page.
func report(r, before run) {
	fmt.Printf("The page opens and the game starts (%s, %s).\n",
		r.Page, r.Commit)
	fmt.Printf("The machine's load: %.1f (%s).\n\n",
		r.LoadAverage, r.Machine)
	fmt.Printf("first frame %d ms%s\n\n", r.FirstFrame,
		change(float64(before.FirstFrame), float64(r.FirstFrame)))
	fmt.Printf("%-21s", "a frame, ms")
	for _, m := range measures {
		fmt.Printf("%13s", m.name)
	}
	fmt.Println()
	for _, s := range spots() {
		t := r.Screens[s.String()]
		fmt.Printf("%-21s", s)
		for _, m := range measures {
			fmt.Printf("%13.2f", m.of(t))
		}
		fmt.Println(change(before.Screens[s.String()].Mean, t.Mean))
	}
	fmt.Println("\npictures: build/iphone8; the line: " + speedFile)
}

// change is how a time stands against the one before: lower is faster.
// The Mac may have been busier then: -against compares fairly.
func change(was, now float64) string {
	if was == 0 {
		return ""
	}
	p := (now - was) / was * 100
	switch {
	case p < -10:
		return fmt.Sprintf("   %.0f %% faster than %s", -p, trim(was))
	case p > 10:
		return fmt.Sprintf("   %.0f %% slower than %s", p, trim(was))
	}
	return "   as before"
}

// lastRun is the last line in docs/speed.jsonl for the same page and
// player as now, made on the same kind of machine: the times are the
// machine's.
func lastRun(now run) (run, bool) {
	f, err := os.Open(speedFile)
	if err != nil {
		return run{}, false
	}
	defer f.Close()
	var last run
	found := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var r run
		if json.Unmarshal(sc.Bytes(), &r) == nil &&
			r.Page == now.Page && r.Machine == now.Machine &&
			r.Answers == now.Answers && r.Packed == now.Packed &&
			r.FirstFrame > 0 {
			last, found = r, true
		}
	}
	return last, found
}

// loadAverage is how busy the machine was over the last minute: how
// many programs on average wanted a core.
func loadAverage() float64 {
	out, err := exec.Command("sysctl", "-n", "vm.loadavg").Output()
	if err != nil {
		return 0
	}
	f := strings.Fields(strings.Trim(string(out), "{} \n"))
	if len(f) == 0 {
		return 0
	}
	v, _ := strconv.ParseFloat(f[0], 64)
	return v
}

// machine is the kind of processor the times were taken on.
func machine() string {
	out, err := exec.Command("sysctl", "-n",
		"machdep.cpu.brand_string").Output()
	if err != nil {
		return "?"
	}
	return strings.TrimSpace(string(out))
}

// serve lays the folder out on a port of this machine, with the two
// headers without which the page may not share memory between threads
// (README), and gives its address.
func serve(dir string, player madeUp) string {
	if _, err := os.Stat(filepath.Join(dir, "index.html")); err != nil {
		fail(fmt.Errorf("no page in %s: build it with "+
			"scripts/package-web.sh, or give an address", dir))
	}
	l, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		fail(err)
	}
	files := http.FileServer(http.Dir(dir))
	serve := http.HandlerFunc(func(w http.ResponseWriter,
		q *http.Request) {
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("Cross-Origin-Embedder-Policy", "require-corp")
		if q.URL.Path == answersPage {
			player.serve(w, q)
			return
		}
		files.ServeHTTP(w, q)
	})
	// it serves until the program ends; a page it fails to serve shows
	// as no first frame
	go func() { _ = http.Serve(l, serve) }()
	return "http://" + l.Addr().String() + "/"
}

// firstPage is the WebSocket address of Chromium's one page.
func firstPage() string {
	res, err := http.Get("http://" + addr + "/json")
	if err != nil {
		fail(err)
	}
	defer res.Body.Close()
	var tabs []struct{ Type, WebSocketDebuggerURL string }
	if err := json.NewDecoder(res.Body).Decode(&tabs); err != nil {
		fail(err)
	}
	for _, t := range tabs {
		if t.Type == "page" {
			return t.WebSocketDebuggerURL
		}
	}
	fail(fmt.Errorf("no page open in Chromium"))
	return ""
}

// commit is the commit checked out, and whether the files differ from it.
func commit() string {
	out, err := exec.Command("git", "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		return "?"
	}
	c := strings.TrimSpace(string(out))
	// its own lines do not count as a change to the game
	if exec.Command("git", "diff", "--quiet", "HEAD", "--", ".",
		":!"+speedFile).Run() != nil {
		c += "+changes"
	}
	return c
}

func mean(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	sum := 0.0
	for _, x := range v {
		sum += x
	}
	return sum / float64(len(v))
}

// round keeps a thousandth of a millisecond: the page's clock tells no
// less than five.
func round(ms float64) float64 {
	return float64(int(ms*1000+0.5)) / 1000
}

func trim(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }
