// autoplay plays Gehør on the phone (Firefox with USB debugging, and
// `adb forward tcp:6000 localabstract:org.mozilla.firefox/
// firefox-debugger-socket`) and prints every slow frame as it happens.
//
//	go run ./cmd/autoplay [-seconds 60]
//
// The game tells where the right answer is (gehoerFasit,
// internal/game/answerkey_js.go, only once gehoerTest is set); the tap goes through
// adb, as a finger's would. A frame over 20 ms is printed with what
// happened just before it.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

var adb = os.Getenv("HOME") + "/Library/Android/sdk/platform-tools/adb"

type message = map[string]any

// rdp is a connection to Firefox's remote protocol: length:json
type rdp struct {
	c net.Conn
	r *bufio.Reader
}

func (p *rdp) send(m message) {
	b, _ := json.Marshal(m)
	fmt.Fprintf(p.c, "%d:%s", len(b), b)
}

func (p *rdp) read() message {
	n, err := p.r.ReadString(':')
	if err != nil {
		log.Fatal(err)
	}
	l, _ := strconv.Atoi(strings.TrimSuffix(n, ":"))
	b := make([]byte, l)
	if _, err := io.ReadFull(p.r, b); err != nil {
		log.Fatal(err)
	}
	var m message
	json.Unmarshal(b, &m)
	return m
}

// until reads messages until one has the field
func (p *rdp) until(field string) message {
	for {
		if m := p.read(); m[field] != nil {
			return m
		}
	}
}

// køyr evaluates code in the page and gives its value, "" if no string
func (p *rdp) run(console, code string) string {
	p.send(message{"to": console, "type": "evaluateJSAsync",
		"text": code})
	var id any
	for id == nil {
		if m := p.read(); m["resultID"] != nil && m["type"] == nil {
			id = m["resultID"]
		}
	}
	for {
		m := p.read()
		if m["type"] == "evaluationResult" && m["resultID"] == id {
			s, _ := m["result"].(string)
			return s
		}
	}
}

// recording, in the page: every frame timed; the slow ones kept, each with
// the last event marked and whether the game was resting
const recording = `(() => {
  if (globalThis.__opptak) return "alt";
  const o = globalThis.__opptak = { seine: [], hending: "", n: 0 };
  globalThis.__merk = (h) => { o.hending = h; o.t = performance.now(); };
  let last = performance.now();
  function f(t) {
    const d = t - last; last = t; o.n++;
    if (d > 20) o.seine.push([Math.round(t), Math.round(d),
      o.hending, Math.round(t - (o.t ?? t)),
      globalThis.gehoerKvil ? "kvil" : "vaken"]);
    requestAnimationFrame(f);
  }
  requestAnimationFrame(f);
  globalThis.gehoerTest = true;
  return "ok";
})()`

const fetched = `JSON.stringify((() => {
  const o = globalThis.__opptak; const s = o.seine; o.seine = [];
  return [o.n, s]; })())`

const answerKey = "JSON.stringify(globalThis.gehoerFasit?.() ?? null)"

func press(x, y float64) {
	exec.Command(adb, "shell", "input", "tap",
		fmt.Sprint(int(x)), fmt.Sprint(int(y))).Run()
}

func main() {
	seconds := flag.Int("seconds", 60, "how long to play")
	ceiling := flag.Float64("tak", 0,
		"høgst so mange pikslar per CSS-piksel (0: telefonen sine)")
	cushion := flag.Bool("pute", false,
		"putelageret arbeider medan lyd spelar òg (gehoerPuteAlltid)")
	flag.Parse()
	c, err := net.Dial("tcp", "127.0.0.1:6000")
	if err != nil {
		log.Fatal(err)
	}
	p := &rdp{c, bufio.NewReader(c)}
	p.until("applicationType")
	p.send(message{"to": "root", "type": "listTabs"})
	tabs, _ := p.until("tabs")["tabs"].([]any)
	var tab string
	for _, t := range tabs {
		t := t.(message)
		if strings.Contains(fmt.Sprint(t["url"]), "gehoer") {
			tab = t["actor"].(string)
		}
	}
	if tab == "" {
		log.Fatal("inga Gehør-fane")
	}
	p.send(message{"to": tab, "type": "getTarget"})
	frame := p.until("frame")["frame"].(message)
	console := frame["consoleActor"].(string)
	fmt.Println("opptak:", p.run(console, recording))
	p.run(console, fmt.Sprintf("globalThis.gehoerPuteAlltid = %v", *cushion))
	// the cap on pixels per CSS pixel; a resize has the page measure again
	p.run(console, fmt.Sprintf("globalThis.gehoerPikselTak = %v; "+
		`dispatchEvent(new Event("resize"))`, *ceiling))

	start := time.Now()
	end := start.Add(time.Duration(*seconds) * time.Second)
	answers, previous := 0, ""
	n0, n := -1.0, 0.0 // frames in all, from the page's count
	var over [3]int    // frames over 20, 33 and 50 ms
	var goTimes, goCalls []float64
	s0 := state(p, console) // the count before, and its frames dropped
	for time.Now().Before(end) {
		var pos []any
		json.Unmarshal([]byte(p.run(console, answerKey)), &pos)
		if len(pos) == 3 { // answered: on to the next question
			p.run(console, `__merk("neste")`)
			x, _ := pos[0].(float64)
			y, _ := pos[1].(float64)
			press(x, y)
			time.Sleep(500 * time.Millisecond)
		} else if len(pos) == 2 {
			key := fmt.Sprint(pos)
			if key != previous {
				// a player waits for the tones; the game
				// takes no answer before
				time.Sleep(1200 * time.Millisecond)
			}
			answers++
			p.run(console, fmt.Sprintf(`__merk("svar %d")`, answers))
			x, _ := pos[0].(float64)
			y, _ := pos[1].(float64)
			press(x, y)
			previous = key
		}
		var l []json.RawMessage
		json.Unmarshal([]byte(p.run(console, fetched)), &l)
		if len(l) == 2 {
			var seine [][]any
			json.Unmarshal(l[1], &seine)
			json.Unmarshal(l[0], &n)
			if n0 < 0 {
				n0 = n
			}
			for _, r := range seine {
				d, _ := r[1].(float64)
				for i, limit := range []float64{20, 33, 50} {
					if d > limit {
						over[i]++
					}
				}
				t := time.Since(start).Seconds()
				fmt.Printf("%5.1f s  %3v ms  %v (+%v ms) %v\n",
					t, r[1], r[2], r[3], r[4])
			}
		}
		s := state(p, console)
		goTimes = append(goTimes, s.times...)
		goCalls = append(goCalls, s.calls...)
		time.Sleep(250 * time.Millisecond)
	}
	frameCount := n - n0
	s := state(p, console)
	goTimes = append(goTimes, s.times...)
	goCalls = append(goCalls, s.calls...)
	if k := len(goCalls); k > 0 {
		sort.Float64s(goCalls)
		fmt.Printf("kall til raylib per rame: midt %.0f, 95 %% %.0f, "+
			"maks %.0f\n", goCalls[k/2], goCalls[k*95/100],
			goCalls[k-1])
	}
	fmt.Printf("ferdig: %d trykk, %d av %d svar rette; "+
		"%.0f ramer (%.0f/s); "+
		"over 20 ms: %d, over 33 ms: %d, over 50 ms: %d\n",
		answers, s.right-s0.right, s.answers-s0.answers,
		frameCount, frameCount/float64(*seconds), over[0], over[1], over[2])
	// what Go itself took over each frame: the rest of a slow frame is
	// the browser's and the graphics card's
	sort.Float64s(goTimes)
	if k := len(goTimes); k > 0 {
		q := func(f float64) float64 {
			return goTimes[int(f*float64(k-1))]
		}
		over11 := 0
		for _, t := range goTimes {
			if t > 11 {
				over11++
			}
		}
		fmt.Printf("go per rame: midt %.1f ms, 95 %% %.1f ms, "+
			"maks %.1f ms, over 11 ms: %d av %d\n",
			q(0.5), q(0.95), q(1), over11, k)
	}
}

// stoda is the game's own count (gehoerStode, internal/game/answerkey_js.go)
type status struct {
	answers, right int
	times          []float64
	calls          []float64 // calls into raylib each frame
}

func state(p *rdp, console string) status {
	var r []json.RawMessage
	json.Unmarshal([]byte(p.run(console,
		"JSON.stringify(globalThis.gehoerStode?.() ?? null)")), &r)
	var s status
	if len(r) >= 3 {
		json.Unmarshal(r[0], &s.answers)
		json.Unmarshal(r[1], &s.right)
		json.Unmarshal(r[2], &s.times)
	}
	if len(r) >= 4 {
		json.Unmarshal(r[3], &s.calls)
	}
	return s
}
