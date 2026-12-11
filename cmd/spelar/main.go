// Spelar plays Gehør on the phone (Firefox with USB debugging, and
// `adb forward tcp:6000 localabstract:org.mozilla.firefox/
// firefox-debugger-socket`) and prints every slow frame as it happens.
//
//	go run ./cmd/spelar [-sek 60]
//
// The game tells where the right answer is (gehoerFasit,
// game/fasit_js.go, only once gehoerTest is set); the tap goes through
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

type melding = map[string]any

// rdp is a connection to Firefox's remote protocol: length:json
type rdp struct {
	c net.Conn
	r *bufio.Reader
}

func (p *rdp) send(m melding) {
	b, _ := json.Marshal(m)
	fmt.Fprintf(p.c, "%d:%s", len(b), b)
}

func (p *rdp) read() melding {
	n, err := p.r.ReadString(':')
	if err != nil {
		log.Fatal(err)
	}
	l, _ := strconv.Atoi(strings.TrimSuffix(n, ":"))
	b := make([]byte, l)
	if _, err := io.ReadFull(p.r, b); err != nil {
		log.Fatal(err)
	}
	var m melding
	json.Unmarshal(b, &m)
	return m
}

// until reads messages until one has the field
func (p *rdp) until(felt string) melding {
	for {
		if m := p.read(); m[felt] != nil {
			return m
		}
	}
}

// køyr evaluates code in the page and gives its value, "" if no string
func (p *rdp) køyr(konsoll, code string) string {
	p.send(melding{"to": konsoll, "type": "evaluateJSAsync",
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

// opptak, in the page: every frame timed; the slow ones kept, each with
// the last event marked and whether the game was resting
const opptak = `(() => {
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

const henta = `JSON.stringify((() => {
  const o = globalThis.__opptak; const s = o.seine; o.seine = [];
  return [o.n, s]; })())`

const fasit = "JSON.stringify(globalThis.gehoerFasit?.() ?? null)"

func trykk(x, y float64) {
	exec.Command(adb, "shell", "input", "tap",
		fmt.Sprint(int(x)), fmt.Sprint(int(y))).Run()
}

func main() {
	sek := flag.Int("sek", 60, "kor lenge det skal spelast")
	tak := flag.Float64("tak", 0,
		"høgst so mange pikslar per CSS-piksel (0: telefonen sine)")
	pute := flag.Bool("pute", false,
		"putelageret arbeider medan lyd spelar òg (gehoerPuteAlltid)")
	profil := flag.String("profil", "",
		"tek ein profil med Gecko-profileraren medan det vert spela, "+
			"og legg han i denne fila")
	flag.Parse()
	c, err := net.Dial("tcp", "127.0.0.1:6000")
	if err != nil {
		log.Fatal(err)
	}
	p := &rdp{c, bufio.NewReader(c)}
	p.until("applicationType")
	var perf string
	if *profil != "" {
		p.send(melding{"to": "root", "type": "getRoot"})
		perf, _ = p.until("perfActor")["perfActor"].(string)
		p.send(melding{"to": perf, "type": "startProfiler",
			"options": melding{"entries": 1 << 24, "interval": 1,
				"features": []string{"js", "stackwalk", "cpu"},
				"threads": []string{"GeckoMain", "Renderer",
					"GraphRunner", "DOM Worker"}}})
		p.until("from")
	}
	p.send(melding{"to": "root", "type": "listTabs"})
	tabs, _ := p.until("tabs")["tabs"].([]any)
	var fane string
	for _, t := range tabs {
		t := t.(melding)
		if strings.Contains(fmt.Sprint(t["url"]), "gehoer") {
			fane = t["actor"].(string)
		}
	}
	if fane == "" {
		log.Fatal("inga Gehør-fane")
	}
	p.send(melding{"to": fane, "type": "getTarget"})
	ramme := p.until("frame")["frame"].(melding)
	konsoll := ramme["consoleActor"].(string)
	fmt.Println("opptak:", p.køyr(konsoll, opptak))
	p.køyr(konsoll, fmt.Sprintf("globalThis.gehoerPuteAlltid = %v", *pute))
	// the cap on pixels per CSS pixel; a resize has the page measure again
	p.køyr(konsoll, fmt.Sprintf("globalThis.gehoerPikselTak = %v; "+
		`dispatchEvent(new Event("resize"))`, *tak))

	start := time.Now()
	slutt := start.Add(time.Duration(*sek) * time.Second)
	svar, førre := 0, ""
	n0, n := -1.0, 0.0 // frames in all, from the page's count
	var over [3]int    // frames over 20, 33 and 50 ms
	var goTider, goKall []float64
	s0 := stode(p, konsoll) // the count before, and its frames dropped
	for time.Now().Before(slutt) {
		var pos []any
		json.Unmarshal([]byte(p.køyr(konsoll, fasit)), &pos)
		if len(pos) == 3 { // answered: on to the next question
			p.køyr(konsoll, `__merk("neste")`)
			x, _ := pos[0].(float64)
			y, _ := pos[1].(float64)
			trykk(x, y)
			time.Sleep(500 * time.Millisecond)
		} else if len(pos) == 2 {
			nøkkel := fmt.Sprint(pos)
			if nøkkel != førre {
				// a player waits for the tones; the game
				// takes no answer before
				time.Sleep(1200 * time.Millisecond)
			}
			svar++
			p.køyr(konsoll, fmt.Sprintf(`__merk("svar %d")`, svar))
			x, _ := pos[0].(float64)
			y, _ := pos[1].(float64)
			trykk(x, y)
			førre = nøkkel
		}
		var l []json.RawMessage
		json.Unmarshal([]byte(p.køyr(konsoll, henta)), &l)
		if len(l) == 2 {
			var seine [][]any
			json.Unmarshal(l[1], &seine)
			json.Unmarshal(l[0], &n)
			if n0 < 0 {
				n0 = n
			}
			for _, r := range seine {
				d, _ := r[1].(float64)
				for i, grense := range []float64{20, 33, 50} {
					if d > grense {
						over[i]++
					}
				}
				t := time.Since(start).Seconds()
				fmt.Printf("%5.1f s  %3v ms  %v (+%v ms) %v\n",
					t, r[1], r[2], r[3], r[4])
			}
		}
		s := stode(p, konsoll)
		goTider = append(goTider, s.tider...)
		goKall = append(goKall, s.kall...)
		time.Sleep(250 * time.Millisecond)
	}
	ramer := n - n0
	if perf != "" {
		p.send(melding{"to": perf, "type": "getProfileAndStopProfiler"})
		m := p.until("profile")
		b, _ := json.Marshal(m["profile"])
		if err := os.WriteFile(*profil, b, 0o644); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("profil: %s (%d kB)\n", *profil, len(b)/1024)
	}
	s := stode(p, konsoll)
	goTider = append(goTider, s.tider...)
	goKall = append(goKall, s.kall...)
	if k := len(goKall); k > 0 {
		sort.Float64s(goKall)
		fmt.Printf("kall til raylib per rame: midt %.0f, 95 %% %.0f, "+
			"maks %.0f\n", goKall[k/2], goKall[k*95/100],
			goKall[k-1])
	}
	fmt.Printf("ferdig: %d trykk, %d av %d svar rette; "+
		"%.0f ramer (%.0f/s); "+
		"over 20 ms: %d, over 33 ms: %d, over 50 ms: %d\n",
		svar, s.rett-s0.rett, s.svar-s0.svar,
		ramer, ramer/float64(*sek), over[0], over[1], over[2])
	// what Go itself took over each frame: the rest of a slow frame is
	// the browser's and the graphics card's
	sort.Float64s(goTider)
	if k := len(goTider); k > 0 {
		q := func(f float64) float64 {
			return goTider[int(f*float64(k-1))]
		}
		over11 := 0
		for _, t := range goTider {
			if t > 11 {
				over11++
			}
		}
		fmt.Printf("go per rame: midt %.1f ms, 95 %% %.1f ms, "+
			"maks %.1f ms, over 11 ms: %d av %d\n",
			q(0.5), q(0.95), q(1), over11, k)
	}
}

// stoda is the game's own count (gehoerStode, game/fasit_js.go)
type stoda struct {
	svar, rett int
	tider      []float64
	kall       []float64 // calls into raylib each frame
}

func stode(p *rdp, konsoll string) stoda {
	var r []json.RawMessage
	json.Unmarshal([]byte(p.køyr(konsoll,
		"JSON.stringify(globalThis.gehoerStode?.() ?? null)")), &r)
	var s stoda
	if len(r) >= 3 {
		json.Unmarshal(r[0], &s.svar)
		json.Unmarshal(r[1], &s.rett)
		json.Unmarshal(r[2], &s.tider)
	}
	if len(r) == 4 {
		json.Unmarshal(r[3], &s.kall)
	}
	return s
}
