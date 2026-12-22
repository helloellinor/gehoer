package main

// A contract test pins what a program promises to someone outside it. An
// ordinary test asks whether the code does its work, and is rewritten
// along with the code. This one asks whether the outside still looks the
// same: the paths, the methods, the statuses and the JSON keys. It fails
// when a promise is changed, however well the new code works.
//
// Those who depend on these routes:
//
//   - the studio's reader, at /bibliotek on the same domain. It signs
//     people in with their Gehør passkey, and asks GET konto over
//     127.0.0.1 whether a session is good. It lives in another
//     repository (målvevet, cmd/tenar), so nothing here fails to build
//     when its login breaks.
//   - Gehør's own page, web/account.js.
//
// To change a route, a key or a status here, first agree it with the
// reader's side. Then change the server, this test and the reader
// together. If this test is red and nobody has agreed anything, it is
// the server that should be put back.
//
// The names are written out as plain strings on purpose. Taken from the
// server's own constants or structs, they would follow a rename, and the
// test would stay green while the reader broke.
//
// The text of an error is not promised, only its status.

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"
)

// shape is the keys an answer has, each with its JSON type: "string",
// "number" or "bool".
type shape map[string]string

func jsonType(v any) string {
	switch v.(type) {
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "bool"
	}
	return "something else"
}

// wantAnswer checks that w is a 200 with exactly the keys of want, and
// gives the answer back.
//
// An extra key fails too. The reader would not mind one, but these
// answers are about a person's account and go out on the open net:
// whatever is added should be added knowingly, by a line in this file.
func (x tester) wantAnswer(what string, w *httptest.ResponseRecorder,
	want shape) map[string]any {
	x.t.Helper()
	if w.Code != 200 {
		x.t.Fatalf("%s: status %d, want 200: %s", what, w.Code, w.Body)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		x.t.Errorf("%s: Content-Type %q", what, ct)
	}
	if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
		x.t.Errorf("%s: Cache-Control %q, want no-store", what, cc)
	}
	// the session goes in the answer's body, never in a cookie
	if c := w.Header().Get("Set-Cookie"); c != "" {
		x.t.Errorf("%s: sets a cookie", what)
	}
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		x.t.Fatalf("%s: not a JSON object: %v", what, err)
	}
	for key, typ := range want {
		v, ok := got[key]
		if !ok {
			x.t.Errorf("%s: the key %q is gone", what, key)
		} else if jsonType(v) != typ {
			x.t.Errorf("%s: %q is %s, want %s", what, key,
				jsonType(v), typ)
		}
	}
	for key := range got {
		if _, ok := want[key]; !ok {
			x.t.Errorf("%s: a key not agreed on: %q", what, key)
		}
	}
	return got
}

// wantSession is wantAnswer for the three routes that sign in: the
// answer is a session and nothing else, and the session works.
func (x tester) wantSession(what string,
	w *httptest.ResponseRecorder) string {
	x.t.Helper()
	got := x.wantAnswer(what, w, shape{"okt": "string"})
	session, _ := got["okt"].(string)
	if session == "" {
		x.t.Fatalf("%s: no session", what)
	}
	w = x.do("GET", "/gehoer-lagring/konto", session, nil)
	x.wantStatus(what+", then konto", w, 200)
	var info map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &info) // no JSON: no konto
	account, _ := info["konto"].(string)
	if !readerRE.MatchString(session) || !readerRE.MatchString(account) {
		x.t.Errorf("%s: the reader refuses okt %q or konto %q", what,
			session, account)
	}
	return session
}

// readerRE is the letters and the length the reader lets through, in an
// okt and in a konto: it makes file names of them, and turns away
// anything else as signed out.
var readerRE = regexp.MustCompile(`^[A-Za-z0-9_-]{16,200}$`)

func (x tester) wantStatus(what string, w *httptest.ResponseRecorder,
	want int) {
	x.t.Helper()
	if w.Code != want {
		x.t.Errorf("%s: status %d, want %d: %s", what, w.Code, want,
			w.Body)
	}
}

// testPasskey is a passkey as a browser would hold it, made for the test.
type testPasskey struct {
	key         *ecdsa.PrivateKey
	account, id string
}

func newTestPasskey(t *testing.T) testPasskey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	account, id := make([]byte, 32), make([]byte, 32)
	rand.Read(account)
	rand.Read(id)
	return testPasskey{key, b64(account), b64(id)}
}

// registration is what a browser sends to registrer.
func (p testPasskey) registration(t *testing.T,
	challenge string) map[string]any {
	t.Helper()
	spki, err := x509.MarshalPKIXPublicKey(&p.key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	cd := clientData("webauthn.create", challenge, "https://"+testDomain)
	return map[string]any{
		"konto":          p.account,
		"id":             p.id,
		"key":            b64(spki),
		"alg":            -7,
		"clientDataJSON": b64(cd),
	}
}

// assertion is what a browser sends to logg-inn.
func (p testPasskey) assertion(challenge string) map[string]any {
	ad := authData(testDomain)
	cd := clientData("webauthn.get", challenge, "https://"+testDomain)
	return map[string]any{
		"konto":             p.account,
		"id":                p.id,
		"clientDataJSON":    b64(cd),
		"authenticatorData": b64(ad),
		"signature":         b64(sign(p.key, ad, cd)),
	}
}

// registered gives a passkey the server knows. It looks at the status
// only, so that a changed answer fails in registrer's own test.
func (x tester) registered() testPasskey {
	x.t.Helper()
	p := newTestPasskey(x.t)
	w := x.do("POST", "/gehoer-lagring/registrer", "",
		p.registration(x.t, x.challenge()))
	if w.Code != 200 {
		x.t.Fatalf("registrer: %d %s", w.Code, w.Body)
	}
	return p
}

// signIn signs in with p and gives the session.
func (x tester) signIn(p testPasskey) string {
	x.t.Helper()
	return x.wantSession("logg-inn", x.do("POST",
		"/gehoer-lagring/logg-inn", "", p.assertion(x.challenge())))
}

// POST utfordring: no body, no session; a challenge to sign.
func TestContractChallenge(t *testing.T) {
	x := newTester(t)
	seen := map[string]bool{}
	for range 2 {
		got := x.wantAnswer("utfordring",
			x.do("POST", "/gehoer-lagring/utfordring", "", nil),
			shape{"utfordring": "string"})
		c, _ := got["utfordring"].(string)
		// the browser wants bytes: base64url without padding
		raw, err := base64.RawURLEncoding.DecodeString(c)
		if err != nil || len(raw) < 16 {
			t.Errorf("utfordring %q: %d bytes, %v", c,
				len(raw), err)
		}
		if seen[c] {
			t.Error("the same challenge twice")
		}
		seen[c] = true
	}
}

// POST registrer: a new passkey; the account is made, and a session.
func TestContractRegister(t *testing.T) {
	x := newTester(t)
	const path = "/gehoer-lagring/registrer"
	p := newTestPasskey(t)
	challenge := x.challenge()
	x.wantSession("registrer",
		x.do("POST", path, "", p.registration(t, challenge)))

	x.wantStatus("an account that exists",
		x.do("POST", path, "", p.registration(t, x.challenge())), 409)
	x.wantStatus("a challenge used before", x.do("POST", path, "",
		newTestPasskey(t).registration(t, challenge)), 400)
	x.wantStatus("not JSON", x.do("POST", path, "", "ikkje json"), 400)

	without := func(field string) *httptest.ResponseRecorder {
		in := newTestPasskey(t).registration(t, x.challenge())
		delete(in, field)
		return x.do("POST", path, "", in)
	}
	x.wantStatus("without konto", without("konto"), 400)
	x.wantStatus("without id", without("id"), 400)
	for _, field := range []string{"konto", "id"} {
		in := newTestPasskey(t).registration(t, x.challenge())
		in[field] = "kort" // too short to be one
		x.wantStatus("a bad "+field, x.do("POST", path, "", in), 400)
	}
	x.wantStatus("without key", without("key"), 400)
	x.wantStatus("without clientDataJSON",
		without("clientDataJSON"), 400)
	// alg is kept but not needed: the key itself says what kind it is
	x.wantSession("without alg", without("alg"))
}

// POST logg-inn: a challenge signed with a known passkey; a session.
func TestContractSignIn(t *testing.T) {
	x := newTester(t)
	const path = "/gehoer-lagring/logg-inn"
	p := x.registered()
	challenge := x.challenge()
	x.wantSession("logg-inn",
		x.do("POST", path, "", p.assertion(challenge)))

	x.wantStatus("a challenge used before",
		x.do("POST", path, "", p.assertion(challenge)), 401)
	x.wantStatus("an account not known", x.do("POST", path, "",
		newTestPasskey(t).assertion(x.challenge())), 404)
	forged := p
	forged.key = newTestPasskey(t).key
	x.wantStatus("signed with another key",
		x.do("POST", path, "", forged.assertion(x.challenge())), 401)
	other := p
	other.id = newTestPasskey(t).id
	x.wantStatus("a passkey the account does not have",
		x.do("POST", path, "", other.assertion(x.challenge())), 400)
	x.wantStatus("not JSON", x.do("POST", path, "", "ikkje json"), 400)

	without := func(field string) *httptest.ResponseRecorder {
		in := p.assertion(x.challenge())
		delete(in, field)
		return x.do("POST", path, "", in)
	}
	x.wantStatus("without konto", without("konto"), 400)
	bad := p.assertion(x.challenge())
	bad["konto"] = "kort" // too short to be one
	x.wantStatus("a bad konto", x.do("POST", path, "", bad), 400)
	x.wantStatus("without id", without("id"), 400)
	for _, field := range []string{"clientDataJSON",
		"authenticatorData", "signature"} {
		x.wantStatus("without "+field, without(field), 401)
	}
}

// POST kode: the code of an account made without a passkey; a session.
func TestContractCode(t *testing.T) {
	x := newTester(t)
	const path = "/gehoer-lagring/kode"
	var made map[string]string
	w := x.do("POST", "/gehoer-lagring/ny-kode", "", nil)
	if err := json.Unmarshal(w.Body.Bytes(), &made); err != nil {
		t.Fatal(err)
	}
	code := made["kode"]
	x.wantSession("kode",
		x.do("POST", path, "", map[string]string{"kode": code}))
	// as a person may type it
	typed := strings.ToUpper(strings.ReplaceAll(code, "-", " "))
	x.wantSession("kode in capitals, with spaces",
		x.do("POST", path, "", map[string]string{"kode": typed}))

	wrong := map[string]string{"kode": "aaaa-bbbb-cccc-dddd"}
	x.wantStatus("a wrong code", x.do("POST", path, "", wrong), 404)
	x.wantStatus("without kode",
		x.do("POST", path, "", map[string]string{}), 404)
	x.wantStatus("not JSON", x.do("POST", path, "", "ikkje json"), 400)

	// guessing is slow: thirty tries a minute from one address, and then
	// even the right code has to wait
	for range 30 {
		x.do("POST", path, "", wrong)
	}
	x.wantStatus("too many tries", x.do("POST", path, "",
		map[string]string{"kode": code}), 429)
}

// GET konto: what the session's account has.
func TestContractAccount(t *testing.T) {
	x := newTester(t)
	const path = "/gehoer-lagring/konto"
	p := x.registered()
	session := x.signIn(p)

	fields := shape{"konto": "string", "passkeyar": "number",
		"kode": "bool"}
	got := x.wantAnswer("konto", x.do("GET", path, session, nil), fields)
	if got["konto"] != p.account {
		t.Errorf("konto is %v, want the account registered, %s",
			got["konto"], p.account)
	}
	if got["passkeyar"] != 1.0 || got["kode"] != false {
		t.Errorf("an account of one passkey and no code: %v", got)
	}

	// lagra is there only once progress is kept, so a reader must do
	// without it
	x.do("PUT", "/gehoer-lagring/framgang", session, `{"filer":{}}`)
	fields["lagra"] = "string"
	got = x.wantAnswer("konto with progress",
		x.do("GET", path, session, nil), fields)
	lagra, _ := got["lagra"].(string)
	if _, err := time.Parse("2006-01-02T15:04:05Z", lagra); err != nil {
		t.Errorf("lagra: %v", err)
	}
}

// How a session is sent: in the header Authorization, as "Bearer " and
// the okt from signing in. The reader's server asks konto whose session
// it is and then ends it with logg-ut, both over 127.0.0.1, past the
// public address. So every case is tried from outside and through a real
// connection on 127.0.0.1. Being near gives no right.
//
// 401 promises that the session is no good: not sent, never one, or
// ended. When the server can't read it, the answer is 500, and the
// session may well be good: whoever asks should try later, and must not
// sign the person out.
func TestContractSession(t *testing.T) {
	x := newTester(t)
	near := httptest.NewServer(x.s) // a port of its own on 127.0.0.1
	defer near.Close()
	if !strings.HasPrefix(near.URL, "http://127.0.0.1:") {
		t.Fatalf("the test's server is at %s", near.URL)
	}

	// each gives the status for an Authorization header; "": none
	outside := func(method, path, authorization string) int {
		r := httptest.NewRequest(method, path, nil)
		if authorization != "" {
			r.Header.Set("Authorization", authorization)
		}
		w := httptest.NewRecorder()
		x.s.ServeHTTP(w, r)
		return w.Code
	}
	loopback := func(method, path, authorization string) int {
		r, err := http.NewRequest(method, near.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if authorization != "" {
			r.Header.Set("Authorization", authorization)
		}
		res, err := near.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		_, _ = io.Copy(io.Discard, res.Body)
		return res.StatusCode
	}
	unknown := b64(make([]byte, 32))
	for from, ask := range map[string]func(_, _, _ string) int{
		"from outside":   outside,
		"from 127.0.0.1": loopback,
	} {
		check := func(what, authorization string, want int) {
			t.Helper()
			got := ask("GET", "/gehoer-lagring/konto",
				authorization)
			if got != want {
				t.Errorf("%s, %s: status %d, want %d",
					what, from, got, want)
			}
		}
		session := x.codeAccount()
		check("a good session", "Bearer "+session, 200)
		check("no session", "", 401)
		check("an empty session", "Bearer ", 401)
		check("an unknown session", "Bearer "+unknown, 401)
		check("a session without Bearer", session, 401)

		// all the reader's logins come from the one address
		// 127.0.0.1: konto, unlike kode, has no limit a minute
		for range 40 {
			check("asked often", "Bearer "+session, 200)
		}

		unlock := x.lockFile(x.sessionPath(session))
		check("a session not read", "Bearer "+session, 500)
		unlock()
		check("the same, read again", "Bearer "+session, 200)

		if got := ask("POST", "/gehoer-lagring/logg-ut",
			"Bearer "+session); got != 204 {
			t.Errorf("logg-ut, %s: status %d, want 204", from, got)
		}
		check("a session logged out", "Bearer "+session, 401)
	}
}

// POST logg-ut: the session sent ends, and no other. 204 promises that it
// is over: ended now, gone before, or never one. When the server could
// not end it the answer is 500, and the session is still good; the
// reader then tries once more, and tells the person.
func TestContractSignOut(t *testing.T) {
	x := newTester(t)
	const path = "/gehoer-lagring/logg-ut"
	p := x.registered()
	here, there := x.signIn(p), x.signIn(p)
	konto := func(session string) *httptest.ResponseRecorder {
		return x.do("GET", "/gehoer-lagring/konto", session, nil)
	}

	for _, c := range []struct{ what, session string }{
		{"no session", ""},
		{"an unknown session", b64(make([]byte, 32))},
		{"a good session", here},
		{"the same session again", here},
	} {
		w := x.do("POST", path, c.session, nil)
		x.wantStatus("logg-ut, "+c.what, w, 204)
		if w.Body.Len() != 0 {
			t.Errorf("logg-ut, %s: a body: %s", c.what, w.Body)
		}
	}
	x.wantStatus("konto after logg-ut", konto(here), 401)
	x.wantStatus("konto on the other device", konto(there), 200)

	// the delete fails, for real: nothing in the folder can be deleted
	out := logged(t)
	unlock := x.lockFolder("okter")
	x.wantStatus("logg-ut that fails", x.do("POST", path, there, nil), 500)
	x.wantStatus("konto after it failed", konto(there), 200)
	x.wantStatus("logg-ut, gone before", x.do("POST", path, here, nil), 204)
	x.wantStatus("logg-ut, none sent", x.do("POST", path, "", nil), 204)
	h := sha256.Sum256([]byte(there))
	if s := out.String(); s == "" || strings.Contains(s, there) ||
		strings.Contains(s, hex.EncodeToString(h[:])) {
		t.Errorf("want the cause logged, and no session: %q", s)
	}
	unlock()
	x.wantStatus("logg-ut again", x.do("POST", path, there, nil), 204)
	x.wantStatus("konto then", konto(there), 401)
}

// Only a session sent the right way is ended: as "Bearer " and the okt.
func TestContractSignOutBearer(t *testing.T) {
	x := newTester(t)
	session := x.codeAccount()
	r := httptest.NewRequest("POST", "/gehoer-lagring/logg-ut", nil)
	r.Header.Set("Authorization", session)
	w := httptest.NewRecorder()
	x.s.ServeHTTP(w, r)
	x.wantStatus("logg-ut without Bearer", w, 204)
	x.wantStatus("konto after it",
		x.do("GET", "/gehoer-lagring/konto", session, nil), 200)
}

// Each route answers one method. Any other gets 404, the same as a path
// that does not exist (and not 405), and does nothing.
func TestContractMethods(t *testing.T) {
	x := newTester(t)
	session := x.codeAccount()
	for path, method := range map[string]string{
		"/gehoer-lagring/utfordring": "POST",
		"/gehoer-lagring/registrer":  "POST",
		"/gehoer-lagring/logg-inn":   "POST",
		"/gehoer-lagring/kode":       "POST",
		"/gehoer-lagring/konto":      "GET",
		"/gehoer-lagring/logg-ut":    "POST",
	} {
		for _, other := range []string{"GET", "HEAD", "POST", "PUT",
			"PATCH", "DELETE", "OPTIONS"} {
			if other == method {
				continue
			}
			x.wantStatus(other+" "+path,
				x.do(other, path, session, nil), 404)
		}
	}
	x.wantStatus("the session after all that",
		x.do("GET", "/gehoer-lagring/konto", session, nil), 200)
}
