package main

// The page uploads all it has, in place of all the server holds. So it
// must first have read what the server holds, or it writes over it.

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// signInScript signs in with a code while reading the progress fails,
// lets the page upload, then lets the reading work and does it again.
// Its arguments: the server, the code, a session to look at the
// server's side with, and what goes wrong.
const signInScript = `
const [base, code, session, fault] = args;
kept.set(PROGRESS, "browser");
const page = await import("./account.mjs");
// only a server that never answers is given up soon: a slow machine is
// waited for
let patience = fault === "timeout" ? 700 : 20000;
const upload = () => Promise.race([page.send(), sleep(patience)]);
const sides = async () => ({ browser: kept.get(PROGRESS),
  server: await held(session) });
await net(base + "/fault/" + fault);
await Promise.race([page.signInWithCode(code).catch(() => {}),
  sleep(patience)]);
await upload();
await upload();
const during = await sides();
await net(base + "/fault/none");
patience = 20000;
await upload();
await upload();
print({ during, after: await sides() });
`

// playingScript signs in while the game is open in the tab, and the game
// saves what it has in memory.
const playingScript = `
const [base, code, session] = args;
kept.set(PROGRESS, "browser");
const page = await import("./account.mjs");
dispatchEvent(new Event("gehoer-spel"));
await page.signInWithCode(code);
kept.set(PROGRESS, "game");
await page.send();
print({ browser: kept.get(PROGRESS), server: await held(session) });
`

// makeScript makes an account in a browser with progress of its own.
const makeScript = `
kept.set(PROGRESS, "browser");
const page = await import("./account.mjs");
await page.makeCode();
print({ browser: kept.get(PROGRESS),
  server: await held(kept.get("gehoer-okt")) });
`

// sides is what each side has for its progress.
type sides struct {
	Browser string `json:"browser"`
	Server  string `json:"server"`
}

type signInResult struct {
	During sides `json:"during"`
	After  sides `json:"after"`
}

// faulty is the server's code, with GET framgang going wrong as the last
// /fault/<name> said. /held is the same request, never going wrong.
func (x tester) faulty() *httptest.Server {
	var fault atomic.Value
	fault.Store("none")
	mux := http.NewServeMux()
	mux.Handle("/", x.s)
	mux.HandleFunc("/fault/{name}", func(_ http.ResponseWriter,
		r *http.Request) {
		fault.Store(r.PathValue("name"))
	})
	const path = "/gehoer-lagring/framgang"
	mux.HandleFunc("/held", func(w http.ResponseWriter,
		r *http.Request) {
		r.URL.Path = path
		x.s.ServeHTTP(w, r)
	})
	mux.HandleFunc("GET "+path, func(w http.ResponseWriter,
		r *http.Request) {
		switch fault.Load() {
		case "500":
			http.Error(w, "could not read", 500)
		case "404": // from something in front of the server
			http.Error(w, "not found", 404)
		case "cut":
			_, _ = w.Write([]byte(`{"versjon":1,"filer":{"/g`))
		case "odd":
			_, _ = w.Write([]byte(`{"versjon":1}`))
		case "no-net":
			panic(http.ErrAbortHandler)
		case "timeout":
			for fault.Load() == "timeout" {
				time.Sleep(10 * time.Millisecond)
			}
			panic(http.ErrAbortHandler)
		default:
			x.s.ServeHTTP(w, r)
		}
	})
	web := httptest.NewServer(mux)
	x.t.Cleanup(web.Close)
	return web
}

// oldAccount is an account that has kept progress from another device,
// or none when progress is "".
func (x tester) oldAccount(progress string) codeAnswer {
	made := answer[codeAnswer](x,
		x.do("POST", "/gehoer-lagring/ny-kode", "", nil))
	if progress != "" {
		files := map[string]string{progressKey: progress}
		w := x.do("PUT", "/gehoer-lagring/framgang", made.Session,
			map[string]any{"filer": files})
		x.wantStatus("framgang", w, 204)
	}
	return made
}

// Signing in while the progress can't be read must not cost the account
// its progress: nothing is uploaded until it has been read, and the
// browser's own stays as it is meanwhile.
func TestPageReadsBeforeUpload(t *testing.T) {
	for _, fault := range []string{"none", "500", "404", "cut", "odd",
		"no-net", "timeout"} {
		x := newTester(t)
		logged(t)
		made := x.oldAccount("server")
		got := runPage[signInResult](t, signInScript, x.faulty().URL,
			made.Code, made.Session, fault)
		want := signInResult{sides{"browser", "server"},
			sides{"server", "server"}}
		if fault == "none" {
			want.During.Browser = "server"
		}
		if got != want {
			t.Errorf("%s: %+v, want %+v", fault, got, want)
		}
	}
}

// An account with nothing kept takes the browser's progress. That there
// is nothing must be said by the server, and no fault taken for it.
func TestPageUploadsToEmptyAccount(t *testing.T) {
	for _, c := range []struct{ fault, during string }{
		{"none", "browser"}, {"500", ""}} {
		x := newTester(t)
		logged(t)
		made := x.oldAccount("")
		got := runPage[signInResult](t, signInScript, x.faulty().URL,
			made.Code, made.Session, c.fault)
		want := signInResult{sides{"browser", c.during},
			sides{"browser", "browser"}}
		if got != want {
			t.Errorf("%s: %+v, want %+v", c.fault, got, want)
		}
	}
}

// An open game saves over what is put in the browser, so nothing is put
// there, and nothing uploaded, before it is closed; unless the server
// holds nothing to lose.
func TestPageGameOpen(t *testing.T) {
	for _, c := range []struct{ held, want string }{
		{"server", "server"}, {"", "game"}} {
		x := newTester(t)
		made := x.oldAccount(c.held)
		got := runPage[sides](t, playingScript, x.faulty().URL,
			made.Code, made.Session)
		if want := (sides{"game", c.want}); got != want {
			t.Errorf("held %q: %+v, want %+v", c.held, got, want)
		}
	}
}

// A new account has nothing to read: the progress goes up at once.
func TestPageNewAccountUploads(t *testing.T) {
	x := newTester(t)
	got := runPage[sides](t, makeScript, x.faulty().URL)
	if want := (sides{"browser", "browser"}); got != want {
		t.Errorf("%+v, want %+v", got, want)
	}
}
