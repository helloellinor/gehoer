package main

// The page as -iphone8 sees it: opened with the screen of an iPhone 8,
// pressed by touches sent through Chrome, and listened to by a script
// laid in it before its own (pageHook). Nothing in the game knows of it,
// so an older build is timed in the same way as a new one.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// pageHook runs before the page's own scripts. It keeps, in
// globalThis.devtools:
//
//	frames  when each frame began, how long the page worked on it, and
//	        whether the game collected its memory in it
//	marks   what the game tells the page as it is played: each screen
//	        as it opens, each answer and whether it was right
//	        (internal/funnel), and here also its first frame
//	errors  what went wrong
//
// and it makes every load alike: the same random numbers, the same
// clock, nynorsk, and a processor kept awake. Safari on an iPhone has no
// full screen; here neither.
const pageHook = `
(() => {
  if (typeof window === "undefined") return;
  const kept = { frames: [], marks: [], errors: [] };
  globalThis.devtools = kept;
  const mark = (event, value) =>
    kept.marks.push({ at: performance.now(), event, value });

  // mulberry32: small, and even enough for a game
  let seed = 1;
  Math.random = () => {
    seed = seed + 0x6D2B79F5 | 0;
    let t = Math.imul(seed ^ seed >>> 15, 1 | seed);
    t = t + Math.imul(t ^ t >>> 7, 61 | t) ^ t;
    return ((t ^ t >>> 14) >>> 0) / 4294967296;
  };
  const opened = Date.UTC(2026, 11, 1, 10);
  Date.now = () => Math.floor(opened + performance.now());
  Object.defineProperty(navigator, "languages", { value: ["nn-NO"] });
  delete Element.prototype.requestFullscreen;
  delete Element.prototype.webkitRequestFullscreen;

  const next = requestAnimationFrame.bind(globalThis);
  let drawn = 0, started = false, collections = 0;
  globalThis.requestAnimationFrame = (draw) => next((t) => {
    const at = performance.now();
    draw(t);
    const ms = performance.now() - at;
    // more than one asked for the same frame: one frame, all its work
    if (t === drawn) kept.frames.at(-1).ms += ms;
    else kept.frames.push({ at, ms, collected: false });
    drawn = t;
    if (!started) return;
    // the game counts its own (internal/game/loop_tinyweb.go)
    const now = globalThis.Module?._gehoer_gc?.() ?? 0;
    if (now > collections) kept.frames.at(-1).collected = true;
    collections = now;
  });

  // The page never sleeps between two frames: it looks at the clock for
  // half a millisecond, over and over, and a frame or a touch comes in
  // between. The game has little to do in a frame, and on a Mac with
  // little else to do the processor slowed down for so light a job, or
  // moved it to a slow core: home took 0.4 to 1.0 ms a frame from one
  // load to the next. Kept awake it takes 0.18 to 0.22 (2026-12-22, M3).
  const stayAwake = () => {
    const again = new MessageChannel();
    again.port1.onmessage = () => {
      const end = performance.now() + 0.5;
      while (performance.now() < end);
      again.port2.postMessage(0);
    };
    again.port2.postMessage(0);
  };

  // the published page has a listener of its own (web/wasm/funnel.js)
  let own = null;
  Object.defineProperty(globalThis, "gehoerFunnel", {
    configurable: true,
    get: () => (event, value) => { mark(event, value); own?.(event, value); },
    set: (f) => { own = f; },
  });
  // the game says its first frame is drawn (web/wasm/glue.c)
  Object.defineProperty(globalThis, "Module", {
    configurable: true,
    set(m) {
      const ready = m.gameReady;
      m.gameReady = (...a) => {
        mark("first frame", 0);
        // what the loading collected is not counted
        collections = m._gehoer_gc?.() ?? 0;
        started = true;
        stayAwake();
        return ready?.(...a);
      };
      Object.defineProperty(globalThis, "Module", {
        value: m, writable: true, configurable: true,
      });
    },
  });

  const wrong = (e) => kept.errors.push(String(e?.stack ?? e));
  addEventListener("error", (e) => {
    // a picture or a script not found has no message
    if (e.message) wrong(e.error ?? e.message);
  });
  addEventListener("unhandledrejection", (e) => wrong(e.reason));
  const say = console.error;
  console.error = (...a) => { wrong(a.join(" ")); say(...a); };

  // the way in is open: press «Spel i nettlesaren», as a player does
  // (web/index.html); a build with no way in begins by itself
  addEventListener("load", () => document.getElementById("play")?.click());
})();`

// page is the game's page, open in our browser.
type page struct{ ws *socket }

// mark is one thing the game told the page, and when, in milliseconds
// since the page was opened.
type mark struct {
	At    float64
	Event string
	Value float64
}

// openPage opens target in our browser, as an iPhone 8 held upright
// would, with the player's answers in place.
func openPage(target string, player madeUp) *page {
	p := emptyPage()
	p.asPhone()
	p.visit(target, player)
	return p
}

// emptyPage is our browser's one page, before it is sent anywhere.
func emptyPage() *page {
	ws, err := dial(findPage(""))
	if err != nil {
		fail(err)
	}
	return &page{ws: ws}
}

// asPhone gives the page an iPhone 8's screen, held upright, and touch.
func (p *page) asPhone() {
	p.turn(true)
	p.do("Emulation.setTouchEmulationEnabled", map[string]any{
		"enabled": true, "maxTouchPoints": 5,
	})
}

// visit opens target, with the player's answers in place.
func (p *page) visit(target string, player madeUp) {
	// light, whatever this Mac is set to
	p.do("Emulation.setEmulatedMedia", map[string]any{
		"features": []map[string]string{
			{"name": "prefers-color-scheme", "value": "light"},
		},
	})
	p.do("Network.enable", map[string]any{})
	p.do("Network.setBlockedURLs", map[string]any{
		"urls": []string{"*gehoer-lagring*", "*/report*"},
	})
	if player.answers > 0 {
		player.putInPlace(p.ws, strings.TrimSuffix(target, "/"))
	}
	p.do("Page.enable", map[string]any{})
	p.do("Page.addScriptToEvaluateOnNewDocument", map[string]any{
		"source": pageHook,
	})
	p.do("Page.navigate", map[string]any{"url": target})
}

// do sends a command whose answer says nothing.
func (p *page) do(method string, params map[string]any) {
	var none struct{}
	p.ws.call(method, params, &none)
}

// ask evaluates an expression in the page and reads its value into v.
func (p *page) ask(expression string, v any) {
	var r struct {
		Result           struct{ Value json.RawMessage }
		ExceptionDetails json.RawMessage
	}
	p.ws.call("Runtime.evaluate", map[string]any{
		"expression": expression, "returnByValue": true,
	}, &r)
	if r.ExceptionDetails != nil {
		fail(fmt.Errorf("%s: %s", expression, r.ExceptionDetails))
	}
	if err := json.Unmarshal(r.Result.Value, v); err != nil {
		fail(fmt.Errorf("%s: %v", expression, err))
	}
}

// now is the page's clock, the one marks and frames are timed by.
func (p *page) now() float64 {
	var t float64
	p.ask("performance.now()", &t)
	return t
}

// turn holds the phone upright, or lying down.
func (p *page) turn(upright bool) {
	w, h := 375, 667
	if !upright {
		w, h = h, w
	}
	p.do("Emulation.setDeviceMetricsOverride", map[string]any{
		"width": w, "height": h, "deviceScaleFactor": 2,
		"mobile": true, "screenWidth": w, "screenHeight": h,
	})
}

// a point on the phone's screen, in the page's points
type point struct{ x, y int }

// tap lays a finger on the screen and lifts it.
func (p *page) tap(at point) {
	p.do("Input.dispatchTouchEvent", map[string]any{
		"type":        "touchStart",
		"touchPoints": []map[string]int{{"x": at.x, "y": at.y}},
	})
	time.Sleep(50 * time.Millisecond)
	p.do("Input.dispatchTouchEvent", map[string]any{
		"type": "touchEnd", "touchPoints": []map[string]int{},
	})
}

// waitFor waits until the game has told of event after the time since,
// and gives the first such mark; false when it has not come in time.
func (p *page) waitFor(event string, since float64,
	limit time.Duration) (mark, bool) {
	name, _ := json.Marshal(event)
	first := fmt.Sprintf(`globalThis.devtools?.marks.find(
		(m) => m.event === %s && m.at >= %f) ?? null`, name, since)
	for end := time.Now().Add(limit); time.Now().Before(end); {
		var m *mark
		p.ask(first, &m)
		if m != nil {
			return *m, true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return mark{}, false
}

// waitWayIn waits until the published page has taken its loading picture
// away (web/index.html): it lies over the game and would take the
// touches. A build with no way in has none.
func (p *page) waitWayIn() {
	for end := time.Now().Add(openLimit); time.Now().Before(end); {
		var gone bool
		p.ask(`document.getElementById("loading")
			?.classList.contains("gone") ?? true`, &gone)
		if gone {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	p.lost("the loading picture did not go")
}

// framesFrom waits until the page's clock is at the end of a span and
// gives how long the page worked on each frame that ended in it.
func (p *page) framesFrom(from float64, span time.Duration) []float64 {
	to := from + float64(span.Milliseconds())
	if left := to - p.now(); left > 0 {
		time.Sleep(time.Duration(left * float64(time.Millisecond)))
	}
	var frames []float64
	p.ask(fmt.Sprintf(`devtools.frames.filter((f) =>
		f.at + f.ms >= %f && f.at < %f).map((f) => f.ms)`,
		from, to), &frames)
	return frames
}

// collections are the times of the frames so far, after the first, in
// which the game collected its memory.
func (p *page) collections() []float64 {
	var frames []float64
	p.ask(`devtools.frames.filter((f) => f.collected).map((f) => f.ms)`,
		&frames)
	return frames
}

// errors are what has gone wrong in the page so far.
func (p *page) errors() []string {
	var all []string
	p.ask("globalThis.devtools?.errors ?? []", &all)
	return all
}

// picture draws the page to a file.
func (p *page) picture(file string) {
	var shot struct{ Data []byte }
	p.ws.call("Page.captureScreenshot", map[string]any{}, &shot)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		fail(err)
	}
	if err := os.WriteFile(file, shot.Data, 0o644); err != nil {
		fail(err)
	}
}
