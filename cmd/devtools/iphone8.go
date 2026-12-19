package main

// -iphone8: does the page open and the game start, and is it getting
// faster (Sak 259). Chrome is started headless with the screen of the
// phone Gehør is made for, an iPhone 8, and its touch.
//
//	go run ./cmd/devtools -iphone8                  build/tinyweb-side,
//	                                                served here
//	go run ./cmd/devtools -iphone8 <folder>         another build
//	go run ./cmd/devtools -iphone8 https://…/prøv/  a published one
//
// It presses «Spel i nettlesaren» as a player does, waits for the
// game's first frame, then reads the game's own lines about its frames
// (web/wasm/glue.c) for a while. It does this five times and keeps the
// fastest of each measure, which is the steadiest: now and then a load
// meets something slow in Chrome itself. It writes what it kept as one
// line at the end of docs/speed.jsonl, and says how that stands against
// the line before it for the same page. The page is drawn to
// build/iphone8.png. It fails when the game does not start, or the page
// throws an error.
//
// The times are this machine's. Chrome's own slowdown of the processor
// was tried, to be like the phone's: headless, it held for some loads
// and not others, and the numbers wandered by half. An iPhone 8 is
// about four times slower than an M-series Mac; the trend is the same.
//
// The page's reports to the server (where players stop, the progress)
// are blocked, so a test is never counted as a player.

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	// to the first frame
	startLimit = 90 * time.Second
	// the frames after it
	watchFor  = 10 * time.Second
	speedFile = "docs/speed.jsonl"
	// the page is opened this many times; the fastest values are kept
	loads = 5
)

// a run, as written to docs/speed.jsonl
type run struct {
	Date        string  `json:"date"`
	Commit      string  `json:"commit"`
	Page        string  `json:"page"`
	Machine     string  `json:"machine"`
	LoadAverage float64 `json:"load_average"`
	FirstFrame  int     `json:"first_frame_ms"`
	FrameMean   float64 `json:"frame_mean_ms"`
	FrameWorst  float64 `json:"frame_worst_ms"`
	PerSecond   float64 `json:"frames_a_second"`
	SlowFrames  int     `json:"slow_frames"`
	Errors      int     `json:"errors"`
}

// written into the page before its own scripts: the moment the game
// says its first frame is drawn (Module.gameReady, web/wasm/start.js),
// as a line on the console
const firstFrameHook = `
Object.defineProperty(globalThis, "Module", {
  configurable: true,
  set(m) {
    const ready = m.gameReady;
    m.gameReady = (...a) => {
      console.log("devtools: first frame " + Math.round(performance.now()));
      return ready?.(...a);
    };
    Object.defineProperty(globalThis, "Module", {
      value: m, writable: true, configurable: true,
    });
  },
});`

var (
	framesLine = regexp.MustCompile(`frames: mean ([0-9.]+) ms, ` +
		`worst ([0-9.]+) ms, ([0-9.]+) a second`)
	firstLine = regexp.MustCompile(`devtools: first frame ([0-9]+)`)
)

func iphone8(target string) {
	page := target
	if !strings.HasPrefix(target, "http") {
		page = "local"
		target = serve(target)
	}
	// one load says little: the fastest of five, each in a new profile
	var all []run
	for i := 0; i < loads; i++ {
		fmt.Fprintf(os.Stderr, "load %d of %d …\n", i+1, loads)
		all = append(all, load(target))
	}
	r := fastest(all)
	r.Date = time.Now().Format("2006-01-02 15:04")
	r.Page = page
	r.Machine = machine()
	r.LoadAverage = loadAverage()
	if page == "local" {
		// a published page is whatever was laid out there, not this
		r.Commit = commit()
	}

	before, hadBefore := lastRun(page, r.Machine)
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
	report(r, before, hadBefore)
	if r.FirstFrame == 0 || r.Errors > 0 {
		os.Exit(1)
	}
}

// fastest is each measure's best value over the loads; errors are all
// of them, and a load where the game did not start makes it 0.
func fastest(all []run) run {
	var r run
	values := func(get func(run) float64) []float64 {
		var v []float64
		for _, x := range all {
			v = append(v, get(x))
		}
		return v
	}
	r.FirstFrame = int(slices.Min(values(func(x run) float64 {
		return float64(x.FirstFrame)
	})))
	r.FrameMean = slices.Min(values(func(x run) float64 {
		return x.FrameMean
	}))
	r.FrameWorst = slices.Min(values(func(x run) float64 {
		return x.FrameWorst
	}))
	r.PerSecond = slices.Max(values(func(x run) float64 {
		return x.PerSecond
	}))
	r.SlowFrames = int(slices.Min(values(func(x run) float64 {
		return float64(x.SlowFrames)
	})))
	for _, x := range all {
		r.Errors += x.Errors
		if x.FirstFrame == 0 {
			r.FirstFrame = 0
		}
	}
	return r
}

// load opens the page once, in a Chromium of its own, and says what it
// saw; the page is drawn to build/iphone8.png.
func load(target string) run {
	stop := startChromium()
	defer stop()
	ws, err := dial(firstPage())
	if err != nil {
		fail(err)
	}
	var none struct{}
	ws.call("Emulation.setDeviceMetricsOverride", map[string]any{
		"width": 375, "height": 667, "deviceScaleFactor": 2,
		"mobile": true,
	}, &none)
	ws.call("Emulation.setTouchEmulationEnabled", map[string]any{
		"enabled": true, "maxTouchPoints": 5,
	}, &none)
	ws.call("Emulation.setEmitTouchEventsForMouse", map[string]any{
		"enabled": true, "configuration": "mobile",
	}, &none)
	ws.call("Network.enable", map[string]any{}, &none)
	ws.call("Network.setBlockedURLs", map[string]any{
		"urls": []string{"*gehoer-lagring*", "*/report*"},
	}, &none)
	ws.call("Runtime.enable", map[string]any{}, &none)
	ws.call("Page.enable", map[string]any{}, &none)
	ws.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{
		"source": firstFrameHook,
	}, &none)
	ws.call("Page.navigate", map[string]any{"url": target}, &none)

	r := watch(ws)
	var shot struct{ Data string }
	ws.call("Page.captureScreenshot", map[string]any{}, &shot)
	png, _ := base64.StdEncoding.DecodeString(shot.Data)
	if err := os.MkdirAll("build", 0o755); err != nil {
		fail(err)
	}
	if err := os.WriteFile("build/iphone8.png", png, 0o644); err != nil {
		fail(err)
	}
	return r
}

// watch reads what the page says until the frames have been watched for
// a while after the first, or the first does not come in time.
func watch(ws *socket) run {
	var r run
	var means, worsts, rates []float64
	pressed := false
	end := time.Now().Add(startLimit)
	for time.Now().Before(end) {
		// fails only on a closed socket, and then the read does too
		_ = ws.c.SetDeadline(end)
		b, err := ws.read()
		if err != nil {
			break
		}
		var ev struct {
			Method string
			Params struct {
				Type string
				Args []struct {
					Value any
				}
				ExceptionDetails struct {
					Text      string
					Exception struct{ Description string }
				}
			}
		}
		if json.Unmarshal(b, &ev) != nil {
			continue
		}
		switch ev.Method {
		case "Page.loadEventFired":
			// the way in is open: press «Spel i nettlesaren», as a
			// player does (web/index.html, #play), once
			if !pressed {
				pressed = true
				press(ws)
			}
		case "Runtime.exceptionThrown":
			r.Errors++
			d := ev.Params.ExceptionDetails
			fmt.Fprintln(os.Stderr, "error in the page:", d.Text,
				firstLineOf(d.Exception.Description))
		case "Runtime.consoleAPICalled":
			var text []string
			for _, a := range ev.Params.Args {
				text = append(text, fmt.Sprint(a.Value))
			}
			s := strings.Join(text, " ")
			if ev.Params.Type == "error" {
				r.Errors++
				fmt.Fprintln(os.Stderr, "error in the page:", s)
			}
			if m := firstLine.FindStringSubmatch(s); m != nil {
				r.FirstFrame, _ = strconv.Atoi(m[1])
				end = time.Now().Add(watchFor)
			}
			if strings.HasPrefix(s, "slow frame:") {
				r.SlowFrames++
			}
			if m := framesLine.FindStringSubmatch(s); m != nil {
				means = append(means, number(m[1]))
				worsts = append(worsts, number(m[2]))
				rates = append(rates, number(m[3]))
			}
		}
	}
	// fails only on a closed socket, and then the next call does too
	_ = ws.c.SetDeadline(time.Now().Add(20 * time.Second))
	if r.FirstFrame == 0 {
		fmt.Fprintln(os.Stderr,
			"the game did not draw its first frame in", startLimit)
	}
	r.FrameMean = round(mean(means))
	for _, w := range worsts {
		r.FrameWorst = max(r.FrameWorst, w)
	}
	// the first line's rate counts from nothing: left out
	if len(rates) > 1 {
		rates = rates[1:]
	}
	r.PerSecond = round(mean(rates))
	return r
}

// the way in's button (web/index.html)
const pressPlay = `document.getElementById("play")?.click()`

// press clicks the way in's button as a press of the player's own, so
// the page may start the sound.
func press(ws *socket) {
	send(ws, "Runtime.evaluate", map[string]any{
		"expression": pressPlay, "userGesture": true,
	})
}

// send sends a command and does not wait for its answer: call would pass
// over the page's events meanwhile, and the caller reads them.
func send(ws *socket, method string, params any) {
	ws.id++
	msg, _ := json.Marshal(map[string]any{
		"id": ws.id, "method": method, "params": params,
	})
	if err := ws.write(msg); err != nil {
		fail(err)
	}
}

// report says what was seen, and how it stands against the last run of
// the same page.
func report(r, before run, had bool) {
	if r.FirstFrame == 0 {
		fmt.Println("The game did not start.")
		return
	}
	fmt.Printf("The page opens and the game starts (%s, %s).\n",
		r.Page, r.Commit)
	fmt.Printf("  first frame   %6d ms%s\n", r.FirstFrame,
		change(float64(before.FirstFrame), float64(r.FirstFrame),
			had))
	fmt.Printf("  frame, mean   %6.1f ms%s\n", r.FrameMean,
		change(before.FrameMean, r.FrameMean, had))
	fmt.Printf("  frame, worst  %6.1f ms%s\n", r.FrameWorst,
		change(before.FrameWorst, r.FrameWorst, had))
	fmt.Printf("  a second      %6.1f\n", r.PerSecond)
	fmt.Printf("  slow frames   %6d\n", r.SlowFrames)
	fmt.Printf("  errors        %6d\n", r.Errors)
	fmt.Println("  picture: build/iphone8.png; the line: " + speedFile)
}

// change is how a time stands against the one before: lower is faster.
func change(was, now float64, had bool) string {
	if !had || was == 0 {
		return ""
	}
	p := (now - was) / was * 100
	switch {
	case p < -5:
		return fmt.Sprintf("   %.0f %% faster than %s", -p, trim(was))
	case p > 5:
		return fmt.Sprintf("   %.0f %% slower than %s", p, trim(was))
	}
	return "   as before"
}

// lastRun is the last line in docs/speed.jsonl for the same page, made
// on the same kind of machine: the times are the machine's.
func lastRun(page, mach string) (run, bool) {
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
		if json.Unmarshal(sc.Bytes(), &r) == nil && r.Page == page &&
			r.Machine == mach && r.FirstFrame > 0 {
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
	return round(number(f[0]))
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
func serve(dir string) string {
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
		files.ServeHTTP(w, q)
	})
	// it serves until the program ends; a page it fails to serve shows
	// as no first frame
	go func() { _ = http.Serve(l, serve) }()
	return "http://" + l.Addr().String() + "/"
}

// startChromium starts Chromium, or Chrome, headless with its debugging
// socket at addr, in a profile of its own that is thrown away after.
func startChromium() (stop func()) {
	bin := ""
	for _, b := range []string{
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	} {
		if _, err := os.Stat(b); err == nil {
			bin = b
			break
		}
	}
	if bin == "" {
		fail(fmt.Errorf("found neither Chromium nor Chrome"))
	}
	profile, err := os.MkdirTemp("", "gehoer-iphone8-")
	if err != nil {
		fail(err)
	}
	// not 9222, which may be the phone's; Chromium listens on IPv4 only
	addr = "127.0.0.1:9333"
	cmd := exec.Command(bin, "--headless=new",
		"--remote-debugging-port=9333",
		"--user-data-dir="+profile,
		"--no-first-run", "--no-default-browser-check",
		"--autoplay-policy=no-user-gesture-required",
		// the sound still runs, as on the phone, but not out loud:
		// the user may be playing on this Mac (Sak 269)
		"--mute-audio",
		"about:blank")
	if err := cmd.Start(); err != nil {
		fail(err)
	}
	version := "http://" + addr + "/json/version"
	for i := 0; i < 100; i++ {
		if res, err := http.Get(version); err == nil {
			res.Body.Close()
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	return func() {
		// a Chromium already gone is as good as stopped, and Wait
		// reports the kill itself
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		os.RemoveAll(profile)
	}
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

func number(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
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

func round(f float64) float64 { return float64(int(f*10+0.5)) / 10 }

func trim(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

func firstLineOf(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
