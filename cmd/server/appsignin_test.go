package main

import (
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const root = "/gehoer-lagring/"

var (
	verifier  = strings.Repeat("made-up-", 8)
	challenge = func() string {
		h := sha256.Sum256([]byte(verifier))
		return b64(h[:])
	}()
)

// proving sends a request with a proof, and a session when there is one.
func (x tester) proving(method, path, proof, session, body string) (
	w *httptest.ResponseRecorder) {
	r := httptest.NewRequest(method, root+path, strings.NewReader(body))
	r.Header.Set("Gehoer-Proof", proof)
	if session != "" {
		r.Header.Set("Authorization", "Bearer "+session)
	}
	w = httptest.NewRecorder()
	x.s.ServeHTTP(w, r)
	return w
}

func field(t *testing.T, w *httptest.ResponseRecorder, name string) string {
	t.Helper()
	var all map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &all); w.Code != 200 ||
		err != nil || all[name] == "" {
		t.Fatalf("%d %s: no %s", w.Code, w.Body, name)
	}
	return all[name]
}

// player is a new account with a code, and a browser's session.
func (x tester) player() (code, session string) {
	x.t.Helper()
	w := x.do("POST", root+"ny-kode", "", nil)
	var all map[string]string
	if json.Unmarshal(w.Body.Bytes(), &all) != nil || all["okt"] == "" {
		x.t.Fatalf("%d %s", w.Code, w.Body)
	}
	return all["kode"], all["okt"]
}

func (x tester) proof(code string) string {
	x.t.Helper()
	x.s.hits = map[string][]time.Time{} // as a minute later
	return field(x.t, x.do("POST", root+"app/proof", "",
		map[string]string{"kode": code}), "proof")
}

func yesTo(app, device string, port int) string {
	b, _ := json.Marshal(map[string]any{"app": app, "device": device,
		"port": port, "challenge": challenge,
		"state": "state-of-the-app-itself"})
	return string(b)
}

// yes is a browser saying yes to a Mac: the one-time code.
func (x tester) yes(code string) string {
	x.t.Helper()
	back, err := url.Parse(field(x.t, x.proving("POST", "app/allow",
		x.proof(code), "", yesTo("mac", "Test Mac", 50123)), "back"))
	if err != nil || back.Host != "127.0.0.1:50123" ||
		back.Query().Get("state") != "state-of-the-app-itself" {
		x.t.Fatalf("back to %v, %v", back, err)
	}
	return back.Query().Get("code")
}

func (x tester) trade(code, verifier string) *httptest.ResponseRecorder {
	return x.do("POST", root+"app/token", "", map[string]string{
		"code": code, "verifier": verifier})
}

// app signs an app in, and gives its token.
func (x tester) app(code string) string {
	x.t.Helper()
	return field(x.t, x.trade(x.yes(code), verifier), "token")
}

func (x tester) reads(token string) int {
	return x.do("GET", root+"progress/marks", token, nil).Code
}

func TestAppSignsInWithPasskey(t *testing.T) {
	x := newTester(t)
	p := x.registered()
	proof := field(t, x.do("POST", root+"app/proof", "",
		p.assertion(x.challenge())), "proof")
	before, _ := os.ReadDir(filepath.Join(x.s.dir, "okter"))
	back := field(t, x.proving("POST", "app/allow", proof, "",
		yesTo("android", "Phone", 0)), "back")
	if !strings.HasPrefix(back, "no.gehoer:/signed-in?") {
		t.Errorf("back to %s", back)
	}
	u, _ := url.Parse(back)
	token := field(t, x.trade(u.Query().Get("code"), verifier), "token")
	if c := x.reads(token); c != 200 {
		t.Errorf("the app's token: %d", c)
	}
	after, _ := os.ReadDir(filepath.Join(x.s.dir, "okter"))
	if len(before) != len(after) {
		t.Error("the app's sign-in made a browser's session")
	}
	if w := x.proving("POST", "app/allow", proof, "",
		yesTo("android", "Phone", 0)); w.Code != 401 {
		t.Errorf("the same proof let in two apps: %d", w.Code)
	}
}

// The app shares its progress with the browsers of the account.
func TestAppAndBrowserShareProgress(t *testing.T) {
	x := newTester(t)
	code, session := x.player()
	token := x.app(code)
	doc := `{"filer":{"x":"1"}}`
	if w := x.do("PUT", root+"framgang", token, doc); w.Code/100 != 2 {
		t.Fatalf("the app keeps: %d %s", w.Code, w.Body)
	}
	if w := x.do("GET", root+"framgang", session, nil); w.Code != 200 ||
		!strings.Contains(w.Body.String(), `"x"`) {
		t.Errorf("the browser reads: %d %s", w.Code, w.Body)
	}
}

// An app's token opens the progress and its own end, and nothing else.
func TestAppTokenReachesOnlyProgress(t *testing.T) {
	x := newTester(t)
	code, session := x.player()
	token := x.app(code)
	for _, route := range []string{"GET konto", "POST passkey",
		"POST byt-kode", "GET klassar", "POST klasse", "POST bli-med",
		"POST forlat", "GET devices", "POST devices/end",
		"POST devices/end-others", "POST app/allow"} {
		method, path, _ := strings.Cut(route, " ")
		body := "{}"
		if path == "app/allow" {
			body = yesTo("mac", "", 50123)
		}
		w := x.do(method, root+path, token, body)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s: %d", route, w.Code)
		}
	}
	x.do("POST", root+"logg-ut", token, nil)
	if x.reads(token) != 200 || x.reads(session) != 200 {
		t.Error("logg-ut is the browsers', and ended something")
	}
	// and a browser's session is no proof
	if w := x.proving("GET", "devices", session, session,
		""); w.Code != 401 {
		t.Errorf("a session lists the devices: %d", w.Code)
	}
	if w := x.do("POST", root+"app/sign-out", token,
		nil); w.Code != 204 {
		t.Errorf("sign out: %d", w.Code)
	}
	if x.reads(token) != 401 || x.reads(session) != 200 {
		t.Error("signing out the app ended the wrong one")
	}
}

func TestCodeWithoutTheSecret(t *testing.T) {
	x := newTester(t)
	code, _ := x.player()
	caught := x.yes(code)
	for _, v := range []string{strings.Repeat("another-", 8), "",
		challenge} {
		if w := x.trade(caught, v); w.Code != 400 {
			t.Errorf("without the secret: %d", w.Code)
		}
	}
	if w := x.trade(caught, verifier); w.Code != 400 {
		t.Errorf("a code tried wrongly is good still: %d", w.Code)
	}
}

// A code used twice is in the hands of two: neither is signed in.
func TestCodeTwice(t *testing.T) {
	x := newTester(t)
	code, _ := x.player()
	once := x.yes(code)
	token := field(t, x.trade(once, verifier), "token")
	if w := x.trade(once, verifier); w.Code != 400 {
		t.Errorf("the second time: %d", w.Code)
	}
	if c := x.reads(token); c != 401 {
		t.Errorf("the session from the first time: %d", c)
	}
}

func TestSignInLapses(t *testing.T) {
	x := newTester(t)
	code, _ := x.player()
	past := time.Now().Add(-time.Second)

	once := x.yes(code)
	x.s.appCodes[hashName(once)].until = past
	if w := x.trade(once, verifier); w.Code != 400 {
		t.Errorf("an old code: %d", w.Code)
	}
	proof := x.proof(code)
	p := x.s.proofs[hashName(proof)]
	p.until = past
	x.s.proofs[hashName(proof)] = p
	if w := x.proving("GET", "devices", proof, "", ""); w.Code != 401 {
		t.Errorf("an old proof: %d", w.Code)
	}

	token := x.app(code)
	file := x.s.appSessionFile(token)
	nearly := time.Now().Add(-appIdle + time.Hour)
	os.Chtimes(file, nearly, nearly)
	if c := x.reads(token); c != 200 {
		t.Errorf("before it lapses: %d", c)
	}
	if info, err := os.Stat(file); err != nil ||
		time.Since(info.ModTime()) > time.Minute {
		t.Error("its use was not noted")
	}
	late := time.Now().Add(-appIdle - time.Hour)
	os.Chtimes(file, late, late)
	if c := x.reads(token); c != 401 {
		t.Errorf("idle too long: %d", c)
	}
	if _, err := os.Stat(file); err == nil {
		t.Error("the idle session lies there still")
	}
}

// Nothing in the request chooses where the code goes.
func TestCodeGoesOnlyToTheDevice(t *testing.T) {
	x := newTester(t)
	code, _ := x.player()
	proof := x.proof(code)
	good := yesTo("mac", "d", 50123)
	for _, body := range []string{
		yesTo("web", "d", 50123), yesTo("mac", "d", 80),
		yesTo("mac", "d", 70000), yesTo("android", "d", 50123),
		strings.Replace(good, `50123`, `"1@evil.example"`, 1),
		strings.Replace(good, challenge, "short", 1),
		strings.Replace(good, "state-of-the-app-itself", "a&code=x", 1),
	} {
		if w := x.proving("POST", "app/allow", proof, "",
			body); w.Code != 400 {
			t.Errorf("%s: %d %s", body, w.Code, w.Body)
		}
	}
	if w := x.proving("POST", "app/allow", proof, "",
		good); w.Code != 200 {
		t.Errorf("the good one after them: %d", w.Code)
	}
}

func TestDeviceName(t *testing.T) {
	for in, want := range map[string]string{
		"Test Mac":                "Test Mac",
		" two\n lines\t":          "two lines",
		"a\u202eb\u200bc\x00":     "abc", // turned round, hidden
		strings.Repeat("å", 50):   strings.Repeat("å", 40),
		"<script>alert</script>x": "<script>alert</script>x", // as text
	} {
		if got := deviceName(in); got != want {
			t.Errorf("%q: %q, not %q", in, got, want)
		}
	}
}

func TestSignInTooOften(t *testing.T) {
	x := newTester(t)
	code, session := x.player()
	for _, path := range []string{"app/proof", "app/allow", "app/token"} {
		x.s.hits = map[string][]time.Time{}
		last := 0
		for range signInsPerMin + 1 {
			last = x.do("POST", root+path, "",
				map[string]string{"kode": "wrong"}).Code
		}
		if last != 429 {
			t.Errorf("%s: %d", path, last)
		}
	}
	// and the progress has a count of its own
	if w := x.do("PUT", root+"framgang", session,
		`{"filer":{}}`); w.Code == 429 {
		t.Error("signing in too often stopped the progress")
	}
	_ = code
}

type listed struct {
	Devices []signedInDevice `json:"devices"`
}

func (x tester) devices(proof, session string) (all []signedInDevice) {
	x.t.Helper()
	w := x.proving("GET", "devices", proof, session, "")
	var l listed
	if err := json.Unmarshal(w.Body.Bytes(), &l); err != nil {
		x.t.Fatalf("%d %s", w.Code, w.Body)
	}
	return l.Devices
}

func TestLostPhone(t *testing.T) {
	x := newTester(t)
	code, session := x.player()
	phone, mac := x.app(code), x.app(code)
	otherCode, otherSession := x.player()
	other := x.app(otherCode)

	proof := x.proof(code)
	all := x.devices(proof, session)
	if len(all) != 3 {
		t.Fatalf("the devices: %+v", all)
	}
	var lost string
	name := filepath.Base(x.s.appSessionFile(phone))
	for _, d := range all {
		if d.Here != (d.App == "browser") {
			t.Errorf("which is here: %+v", d)
		}
		if d.ID == hashName("device " + name)[:24] {
			lost = d.ID
		}
		if x.reads(d.ID) != 401 {
			t.Error("an id opens the progress")
		}
	}
	// another account's proof ends nothing here, nor does a made-up id
	for proof, id := range map[string]string{x.proof(otherCode): lost,
		proof: "0123456789abcdef01234567"} {
		x.proving("POST", "devices/end", proof, "", `{"id":"`+id+`"}`)
	}
	if x.reads(phone) != 200 {
		t.Fatal("a stranger ended the phone's session")
	}
	x.proving("POST", "devices/end", proof, session, `{"id":"`+lost+`"}`)
	if x.reads(phone) != 401 || x.reads(mac) != 200 {
		t.Error("not only the lost phone was signed out")
	}

	// all the others, and what is on its way in
	coming := x.yes(code)
	second := x.proof(code)
	w := x.proving("POST", "devices/end-others", proof, session, "")
	if w.Code != 204 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if x.reads(mac) != 401 || x.reads(session) != 200 {
		t.Error("the others: not all, or this one too")
	}
	if x.trade(coming, verifier).Code != 400 ||
		x.proving("GET", "devices", second, "", "").Code != 401 {
		t.Error("one on its way in came in after all")
	}
	if x.reads(other) != 200 || x.reads(otherSession) != 200 {
		t.Error("another account was signed out")
	}
}

// Nothing that opens anything is told to the log, or kept as it is.
func TestSecretsStaySecret(t *testing.T) {
	x := newTester(t)
	log := logged(t)
	code, session := x.player()
	proof := x.proof(code)
	once := x.yes(code)
	token := field(t, x.trade(once, verifier), "token")
	unlock := x.lockFolder("appsessions")
	x.do("POST", root+"app/sign-out", token, nil)
	unlock()
	x.trade(once, verifier) // twice, and told in the log
	x.app(code)
	kept := log.String()
	if kept == "" {
		t.Error("the log was told nothing")
	}
	filepath.Walk(x.s.dir, func(p string, i os.FileInfo, _ error) error {
		kept += p + "\n"
		if data, err := os.ReadFile(p); err == nil {
			kept += string(data) + "\n"
		}
		if !i.IsDir() && i.Mode().Perm()&0o077 != 0 {
			t.Errorf("others may read %s", i.Name())
		}
		return nil
	})
	for what, secret := range map[string]string{"code": code,
		"session": session, "proof": proof, "one-time code": once,
		"token": token, "secret": verifier} {
		if strings.Contains(kept, secret) {
			t.Errorf("the %s is there to be read", what)
		}
	}
}

func TestAppPage(t *testing.T) {
	x := newTester(t)
	for _, path := range []string{"app/sign-in", "app/devices",
		"app/done", "app/page.js", "app/page.css"} {
		w := x.do("GET", root+path, "", nil)
		h := w.Header()
		if w.Code != 200 || w.Body.Len() == 0 ||
			h.Get("X-Frame-Options") != "DENY" ||
			!strings.Contains(h.Get("Content-Security-Policy"),
				"frame-ancestors 'none'") ||
			h.Get("Referrer-Policy") != "no-referrer" {
			t.Errorf("%s: %d %v", path, w.Code, h)
		}
	}
	if w := x.do("GET", root+"app/page.html", "", nil); w.Code != 404 {
		t.Errorf("another file: %d", w.Code)
	}
}
