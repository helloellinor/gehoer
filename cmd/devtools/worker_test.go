package main

// The offline worker (web/sw.js) and the page round it, in Firefox: the
// real page, worker and start.js, with a stand-in for the game itself,
// whose threads sleep as the game's do. That sleep is what hung a first
// visit when the worker claimed the page (Sak 396).

import (
	"crypto/sha256"
	"encoding/json"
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
	plain bool   // the program is sent as any other file
	stuck string // a file that is never answered
}

const heldFile = "piano/last.mp3"

func (s *site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/spel/")
	if name == "" {
		name = "index.html"
	}
	s.mu.Lock()
	body, ok := s.files[name]
	held, cut, stuck := s.held, s.cut, s.stuck
	s.asked = append(s.asked, name)
	s.mu.Unlock()
	if cut {
		panic(http.ErrAbortHandler) // no answer at all: no net
	}
	if stuck != "" && name == stuck {
		<-r.Context().Done()
		return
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

// keeper fills in the build and the sums of its files, as package-web.sh
// does.
func keeper(source, build string, files map[string]string) string {
	sums := map[string]string{}
	for name, body := range files {
		if name[0] == '/' || name == "index.html" {
			continue
		}
		switch filepath.Ext(name) {
		case ".js", ".wasm", ".data":
			name += "?v=" + build
		}
		sums["./"+name] = fmt.Sprintf("%x", sha256.Sum256([]byte(body)))[:16]
	}
	list, _ := json.Marshal(sums)
	return strings.NewReplacer("__V__", build,
		"__FILES__", string(list)).Replace(source)
}

// worker fills in an old worker's build and files, as was done then.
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
	for name := range voices {
		files["stemme/"+name] = build + name
	}
	files["keep.js"] = keeper(read(t, "web/keep.js"), build, files)
	files["sw.js"] = strings.ReplaceAll(read(t, "web/sw.js"),
		"__VERSION__", build)
	return files
}

// voices are recordings, and the languages they are said in.
var voices = map[string][]string{
	"bra.mp3":     {"nynorsk", "bokmål"},
	"bm-bra.mp3":  {"bokmål"},
	"en-good.mp3": {"english"},
	"fr-bien.mp3": {"français"},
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

// The game comes up though the loading picture cannot be drawn: a font
// that is not there, or one whose answer never comes.
func TestGameWithoutItsPicture(t *testing.T) {
	for _, c := range []struct {
		name  string
		spoil func(s *site)
	}{
		{"no font for the name", func(s *site) {
			delete(s.files, "Ubuntu-M.ttf")
		}},
		{"no answer for the name's font", func(s *site) {
			s.stuck = "Ubuntu-M.ttf"
		}},
		{"no font for the staff", func(s *site) {
			delete(s.files, "Leland.otf")
		}},
		{"no answer for the staff's font", func(s *site) {
			s.stuck = "Leland.otf"
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			v := newVisitor(t, buildOf(t, "one"))
			v.s.set(func() { c.spoil(v.s) })
			v.do("script.addPreloadScript", map[string]any{
				"functionDeclaration": `() => {
	globalThis.uncaught = [];
	// this site has no tones for the scale, and they are left out
	addEventListener("unhandledrejection", (e) =>
		e.reason?.name === "EncodingError" ||
			uncaught.push(String(e.reason)));
}`}, &struct{}{})
			v.enter()
			v.play("one")
			var uncaught []string
			v.ask(t, `uncaught`, &uncaught)
			if len(uncaught) > 0 {
				t.Errorf("nobody caught %q", uncaught)
			}
		})
	}
}

// A server that does not call the program wasm: compiled when it is here.
func TestProgramOfAnotherType(t *testing.T) {
	v := newVisitor(t, buildOf(t, "one"))
	v.s.set(func() { v.s.plain = true })
	v.enter()
	v.play("one")
}

// Back before the copy is whole: the game starts, and the copy goes on.
func TestBackBeforeTheCopyIsWhole(t *testing.T) {
	v := newVisitor(t, buildOf(t, "one"))
	held := make(chan struct{})
	v.s.set(func() { v.s.held = held })
	v.enter()
	v.play("one")
	v.copyHas("one", 5)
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

// speak chooses a language, as the game does and tells the page.
func (v visitor) speak(language string) {
	v.t.Helper()
	var none any
	v.ask(v.t, fmt.Sprintf(`(() => {
		localStorage.setItem("/gehoer-lagra/gehoer/framgang.json",
			JSON.stringify({ lang: %q }));
		dispatchEvent(new Event("gehoer-voice"));
		return 0;
	})()`, language), &none)
}

// inCopy tells whether a file is in a build's copy, with the right words.
func (v visitor) inCopy(build, name string) bool {
	v.t.Helper()
	var body string
	v.ask(v.t, fmt.Sprintf(`caches.open("gehoer-%s")
		.then((s) => s.match(%q)).then((r) => r ? r.text() : "")`,
		build, name), &body)
	return body != "" && body == v.s.files[name]
}

// copyHas waits until so many files are in a build's copy.
func (v visitor) copyHas(build string, atLeast int) {
	v.t.Helper()
	v.until("files in the copy", fmt.Sprintf(`caches.open("gehoer-%s")
		.then((s) => s.keys()).then((k) => k.length >= %d)`,
		build, atLeast))
}

// A copy cut off again and again goes on where it was, is not taken for
// whole on the way, and then opens without net.
func TestCopyCutOff(t *testing.T) {
	v := newVisitor(t, buildOf(t, "one"))
	v.s.set(func() { v.s.held = make(chan struct{}) })
	for i := range 3 {
		v.enter()
		v.play("one")
		v.copyHas("one", 4+3*i) // of the 11 before the one held
	}
	v.until("no worker of a copy that is not whole", `navigator.serviceWorker
		.getRegistrations().then((all) => all.length === 0)`)
	v.s.set(func() { close(v.s.held); v.s.held = nil })
	v.enter()
	v.play("one")
	v.kept("one")
	if n := v.s.timesAsked("teacher.html"); n != 1 {
		t.Errorf("a file of the copy was fetched %d times", n)
	}
	v.s.set(func() { v.s.cut = true })
	v.enter()
	v.play("one")
}

// The old copy opens without net until the new one is whole.
func TestOldCopyStaysTillTheNewIsWhole(t *testing.T) {
	v := newVisitor(t, buildOf(t, "one"))
	v.enter()
	v.play("one")
	v.kept("one")
	files := buildOf(t, "two")
	files[heldFile] = "two" // not in the old copy
	held := make(chan struct{})
	v.s.set(func() { v.s.files, v.s.held = files, held })
	v.enter()
	v.play("two")
	v.copyHas("two", 5)
	v.s.set(func() { v.s.cut = true })
	v.enter()
	v.play("one")
	v.s.set(func() { v.s.cut = false })
	close(held)
	v.enter()
	v.play("two")
	v.kept("two")
	v.s.set(func() { v.s.cut = true })
	v.enter()
	v.play("two")
}

// The new build's page may still be asking for its files, in another tab or
// as it is left, when the net goes and the old copy is opened.
func TestOldCopyWhileTheNewPageAsks(t *testing.T) {
	v := newVisitor(t, buildOf(t, "one"))
	v.enter()
	v.play("one")
	v.kept("one")
	v.s.set(func() { v.s.cut = true })
	v.enter()
	v.until("the way in", `!!document.getElementById("play")`)
	// from a page of its own, as the new build's
	v.until("the other page's request", `new Promise((done) => {
		const other = document.createElement("iframe");
		other.src = "teacher.html";
		other.onload = () => other.contentWindow
			.fetch("manifest.json?v=two").catch(() => {})
			.then(() => done(true));
		document.body.append(other);
	})`)
	v.play("one")
}

// A file of another build is not kept, and the copy is not whole.
func TestFileOfAnotherBuild(t *testing.T) {
	files := buildOf(t, "one")
	right := files["teacher.html"]
	files["teacher.html"] = "of another build"
	v := newVisitor(t, files)
	v.enter()
	v.play("one")
	v.copyHas("one", 5)
	time.Sleep(3 * time.Second)
	if v.inCopy("one", "teacher.html") {
		t.Error("the file of another build was kept")
	}
	var workers int
	v.ask(t, `navigator.serviceWorker.getRegistrations()
		.then((all) => all.length)`, &workers)
	if workers != 0 {
		t.Error("the worker took a copy that is not whole")
	}
	v.s.set(func() { files["teacher.html"] = right })
	v.kept("one") // it asks again of itself
}

// Only the voice of the language in use is fetched, and another's when it
// is chosen; the game opens without net in both.
func TestVoiceOfTheLanguage(t *testing.T) {
	v := newVisitor(t, buildOf(t, "one"))
	v.enter()
	chosen := map[string]bool{}
	for i, language := range []string{"français", "bokmål", "english"} {
		v.speak(language)
		if i == 0 {
			v.play("one")
		}
		chosen[language] = true
		for name, spoken := range voices {
			if slices.Contains(spoken, language) {
				v.until(name, fmt.Sprintf(`caches.open("gehoer-one")
					.then((s) => s.match(%q)).then((r) => !!r)`,
					"stemme/"+name))
			}
		}
		v.kept("one")
		for name, spoken := range voices {
			want := slices.ContainsFunc(spoken, func(l string) bool {
				return chosen[l]
			})
			if v.s.askedFor("stemme/"+name) != want {
				t.Errorf("%s: %s fetched is %v", language, name, !want)
			}
			if v.inCopy("one", "stemme/"+name) != want {
				t.Errorf("%s: %s kept is %v", language, name, !want)
			}
		}
	}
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
