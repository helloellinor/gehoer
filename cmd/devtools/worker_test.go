package main

// The offline worker (web/sw.js) and the page round it, in Firefox: the
// real page, worker and start.js, with a stand-in for the game itself,
// whose threads sleep as the game's do. That sleep is what hung a first
// visit when the worker claimed the page (Sak 396).

import (
	"fmt"
	"hash/crc32"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"gehoer/internal/splash"
)

// standIn is index.js of a build: it starts threads that never answer,
// notes which build each part is of, and says that the game is ready.
const standIn = `if (typeof window === "undefined") {
  onmessage = (e) => Atomics.wait(new Int32Array(e.data), 0, 0);
} else {
  const sleep = new SharedArrayBuffer(4);
  for (let i = 0; i < 3; i++)
    new Worker(document.currentScript.src).postMessage(sleep);
  const text = (b) => new TextDecoder().decode(b);
  Module.instantiateWasm({}, (instance, module) => {
    globalThis.parts = [document.querySelector(
      "meta[name=gehoer-versjon]").content, "BUILD",
      text(WebAssembly.Module.customSections(module, "build")[0]),
      text(Module.getPreloadedPackage())];
    setTimeout(Module.gameReady, 200);
  });
}`

// program is a whole wasm module that does nothing but tell its build.
func program(build string) string {
	const name = "build"
	return "\x00asm\x01\x00\x00\x00\x00" +
		string([]byte{byte(1 + len(name) + len(build)), byte(len(name))}) +
		name + build
}

// oldPage is what the page did before Sak 396: the worker came at once.
const oldPage = `<!doctype html>
<meta name="gehoer-versjon" content="old"><p>old</p>
<script>navigator.serviceWorker.register("./sw.js");
navigator.serviceWorker.register("../sw-topp.js", { scope: "../" })</script>`

// topPage is the page above, the link people share.
const topPage = `<!doctype html><script>location.replace("spel/")</script>`

// site serves a build, and can be changed for another or cut off.
type site struct {
	*httptest.Server
	mu    sync.Mutex
	files map[string]string
	held  chan struct{} // while set, the last recording waits for it
	cut   bool
	asked []string
	plain bool // the program is sent as any other file
}

const heldFile = "stemme/last.mp3"

func (s *site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/spel/")
	if name == "" {
		name = "index.html"
	}
	s.mu.Lock()
	body, ok := s.files[name]
	held, cut := s.held, s.cut
	s.asked = append(s.asked, name)
	s.mu.Unlock()
	if cut {
		panic(http.ErrAbortHandler) // no answer at all: no net
	}
	if held != nil && name == heldFile {
		select {
		case <-held:
		case <-r.Context().Done():
			return
		}
	}
	h := w.Header()
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Embedder-Policy", "require-corp")
	if !ok {
		http.NotFound(w, r)
		return
	}
	if s.plain && strings.HasSuffix(name, ".wasm") {
		h.Set("Content-Type", "application/octet-stream")
	}
	h.Set("ETag", fmt.Sprintf(`"%x"`, crc32.ChecksumIEEE([]byte(body))))
	http.ServeContent(w, r, name, time.Time{}, strings.NewReader(body))
}

// set changes the site under its lock.
func (s *site) set(change func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	change()
}

// askedFor tells whether a file has been asked for.
func (s *site) askedFor(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Contains(s.asked, name)
}

// timesAsked is how many times a file has been asked for.
func (s *site) timesAsked(name string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, asked := range s.asked {
		if asked == name {
			n++
		}
	}
	return n
}

// newSite serves files until the test is over.
func newSite(t *testing.T, files map[string]string) *site {
	s := &site{files: files}
	s.Server = httptest.NewUnstartedServer(s)
	s.Config.ErrorLog = nil
	s.StartTLS()
	t.Cleanup(func() {
		s.CloseClientConnections()
		s.Close()
	})
	return s
}

// read gives a file of the repository.
func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("../..", path))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// worker fills in a worker's build and files, as package-web.sh does.
func worker(source, build string, files map[string]string) string {
	var names []string
	for name := range files {
		if name[0] == '/' { // outside the game's own folder
			continue
		}
		switch filepath.Ext(name) {
		case ".html":
			if name == "index.html" {
				continue
			}
		case ".js", ".wasm", ".data":
			name += "?v=" + build
		}
		names = append(names, fmt.Sprintf("%q", "./"+name))
	}
	slices.Sort(names)
	return strings.NewReplacer("__VERSION__", build,
		"__FILES__", "["+strings.Join(names, ",")+"]").Replace(source)
}

// topWorker tells whether the top page's worker is there.
const topWorker = `navigator.serviceWorker.getRegistration("/")
	.then((r) => r?.active?.state === "activated")`

// buildOf is a build of the page as it is now.
func buildOf(t *testing.T, build string) map[string]string {
	t.Helper()
	page := exec.Command("go", "run", "./cmd/webpage", build)
	page.Dir = "../.."
	page.Stdin = strings.NewReader(read(t, "web/index.html"))
	html, err := page.Output()
	if err != nil {
		t.Fatal(err)
	}
	named := func(path string) string { // as package-web.sh names them
		source := strings.NewReplacer("__V__", build,
			"__SIZES__", "{}", "__RUN_STEP__",
			fmt.Sprint(splash.RunStep)).Replace(read(t, path))
		return regexp.MustCompile(`"\./(loading|funnel|puff-worker)\.js"`).
			ReplaceAllString(source, `"./$1.js?v=`+build+`"`)
	}
	files := map[string]string{
		"index.html":     string(html),
		"teacher.html":   "<!doctype html><p>teacher</p>",
		"loading.js":     named("web/loading.js"),
		"puff-worker.js": read(t, "web/puff-worker.js"),
		"account.js":     read(t, "web/account.js"),
		"funnel.js":      read(t, "web/wasm/funnel.js"),
		"start.js":       named("web/wasm/start.js"),
		"manifest.json":  read(t, "web/manifest.json"),
		"Leland.otf":     read(t, "assets/fonts/Leland/Leland.otf"),
		"Ubuntu-M.ttf":   read(t, "assets/fonts/hus/Ubuntu-M.ttf"),
		"index.data":     build,
		heldFile:         build,
		"/":              topPage,
		"/sw-topp.js":    read(t, "web/sw-topp.js"),
	}
	for _, dir := range []string{"mus/", "finger/"} {
		files[dir+"index.wasm"] = program(build)
		files[dir+"index.js"] = strings.ReplaceAll(standIn, "BUILD", build)
	}
	files["sw.js"] = worker(read(t, "web/sw.js"), build, files)
	return files
}

// oldBuild is a build with the page and the worker from before Sak 396.
func oldBuild(t *testing.T) map[string]string {
	t.Helper()
	files := map[string]string{"index.html": oldPage, heldFile: "old",
		"manifest.json": "{}", "/": topPage,
		"/sw-topp.js": read(t, "cmd/devtools/testdata/old-sw-topp.js")}
	files["sw.js"] = worker(read(t,
		"cmd/devtools/testdata/old-sw.js"), "old", files)
	return files
}

// visitor is a player's browser on the site.
type visitor struct {
	*firefox
	t *testing.T
	s *site
}

func newVisitor(t *testing.T, files map[string]string) visitor {
	t.Helper()
	if testing.Short() {
		t.Skip("opens Firefox")
	}
	t.Parallel()
	s := newSite(t, files)
	return visitor{startFirefox(t), t, s}
}

// enter opens the way in.
func (v visitor) enter() {
	v.t.Helper()
	v.open(v.s.URL + "/spel/")
}

// until waits for an expression in the page to be true.
func (v visitor) until(what, expression string) {
	v.t.Helper()
	for end := time.Now().Add(40 * time.Second); time.Now().Before(end); {
		var is bool
		v.ask(v.t, expression, &is)
		if is {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	var state any
	v.ask(v.t, workerState, &state)
	v.t.Fatalf("%s: not in 40 s. The workers and stores: %v", what, state)
}

// press presses «Spel».
func (v visitor) press() {
	v.t.Helper()
	v.until("the way in", `!!document.getElementById("play")`)
	var none any
	v.ask(v.t, `document.getElementById("play").click() ?? 0`, &none)
}

// play presses «Spel» and wants the game up, every part of one build.
func (v visitor) play(build string) {
	v.t.Helper()
	v.press()
	v.up(build)
}

// up waits for the game, and wants every part of it of one build.
func (v visitor) up(build string) {
	v.t.Helper()
	v.until("the game", `document.getElementById("loading")
		.classList.contains("gone")`)
	var parts []string
	v.ask(v.t, `parts`, &parts)
	for _, part := range parts {
		if part != build {
			v.t.Fatalf("parts of builds %v, want all %s", parts, build)
		}
	}
}

// workerState is the state of every worker, and what each store holds.
const workerState = `(async () => {
	const all = await navigator.serviceWorker.getRegistrations();
	const stores = {};
	for (const k of await caches.keys())
		stores[k] = (await (await caches.open(k)).keys()).length;
	return { page: navigator.serviceWorker.controller?.state ?? "free",
		workers: all.map((r) => [r.installing, r.waiting, r.active]
		.map((w) => w?.state ?? "-")), stores };
})()`

// answered wants the page's own fetches answered: a hung worker does not.
func (v visitor) answered() {
	v.t.Helper()
	v.until("an answer to the page", `Promise.race([
		fetch("manifest.json").then((r) => r.ok),
		new Promise((r) => setTimeout(r, 3000, false))])`)
}

// kept waits until the build is on the device and is the only one.
func (v visitor) kept(build string) {
	v.t.Helper()
	v.until("build "+build+" kept", `(async () => {
		const r = await navigator.serviceWorker.getRegistration();
		const stores = (await caches.keys())
			.filter((k) => k !== "gehoer-topp");
		return r?.active?.state === "activated" && !r.installing &&
			stores.join() === "gehoer-`+build+`";
	})()`)
	v.answered()
}

func TestFirstVisit(t *testing.T) {
	v := newVisitor(t, buildOf(t, "one"))
	v.enter()
	v.until("the game's files ahead of the press",
		`document.querySelectorAll("link[href*=index]").length === 3`)
	v.play("one")
	if v.s.askedFor("sw.js") {
		t.Error("the worker was fetched before the game ran")
	}
	if n := v.s.timesAsked("finger/index.wasm") +
		v.s.timesAsked("mus/index.wasm"); n != 1 {
		t.Errorf("the program was asked for %d times", n)
	}
	v.kept("one")
}

// A server that does not call the program wasm: compiled when it is here.
func TestProgramOfAnotherType(t *testing.T) {
	v := newVisitor(t, buildOf(t, "one"))
	v.s.set(func() { v.s.plain = true })
	v.enter()
	v.play("one")
}

func TestBackBeforeTheWorkerIsDone(t *testing.T) {
	v := newVisitor(t, buildOf(t, "one"))
	held := make(chan struct{})
	v.s.set(func() { v.s.held = held })
	v.enter()
	v.play("one")
	v.until("the worker at work", `navigator.serviceWorker
		.getRegistration().then((r) => !!r?.installing)`)
	v.enter()
	v.play("one")
	v.answered()
	close(held)
	v.kept("one")
}

func TestUpdateFromTheOldWorker(t *testing.T) {
	v := newVisitor(t, oldBuild(t))
	v.enter()
	v.kept("old")
	var none any
	v.ask(t, `localStorage.setItem("/gehoer-lagra/x", "kept") ?? 0`, &none)
	v.s.set(func() { v.s.files = buildOf(t, "two") })
	v.enter()
	v.play("two")
	v.kept("two")
	var progress string
	v.ask(t, `localStorage.getItem("/gehoer-lagra/x")`, &progress)
	if progress != "kept" {
		t.Errorf("the progress is %q", progress)
	}
	v.enter()
	v.play("two")
}

func TestUpdateFromAHalfFilledStore(t *testing.T) {
	v := newVisitor(t, oldBuild(t))
	held := make(chan struct{})
	v.s.set(func() { v.s.held = held })
	v.enter()
	v.until("the old worker at work", `navigator.serviceWorker
		.getRegistration().then((r) => !!r?.installing)`)
	v.until("the top page's worker", topWorker)
	files := buildOf(t, "two")
	v.s.set(func() { v.s.files = files })
	v.enter()
	v.press()
	time.Sleep(2 * time.Second)
	var parts []string
	v.ask(t, `globalThis.parts ?? []`, &parts)
	if len(parts) > 0 {
		t.Error("the game started while the old worker could claim it")
	}
	close(held)
	v.up("two")
	v.kept("two")
}

func TestOffline(t *testing.T) {
	v := newVisitor(t, buildOf(t, "one"))
	v.enter()
	v.play("one")
	v.kept("one")
	v.until("the top page's worker", topWorker)
	v.open(v.s.URL + "/spel/teacher.html")
	v.s.set(func() { v.s.cut = true })
	v.enter()
	v.play("one")
}

func TestUpdateWaitsForTheGame(t *testing.T) {
	v := newVisitor(t, buildOf(t, "one"))
	v.enter()
	v.play("one")
	v.kept("one")
	files := buildOf(t, "two")
	v.s.set(func() { v.s.files = files; v.s.asked = nil })
	v.enter()
	v.until("the way in", `!!document.getElementById("play")`)
	time.Sleep(2 * time.Second)
	if v.s.askedFor(heldFile) {
		t.Error("the store was being filled with no game running")
	}
	v.play("two")
	v.kept("two")
}
