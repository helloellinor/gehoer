package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var b64 = base64.RawURLEncoding.EncodeToString

type tester struct {
	t *testing.T
	s *server
}

func (x tester) do(method, path, token string,
	body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if s, ok := body.(string); ok {
		buf.WriteString(s)
	} else if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	r := httptest.NewRequest(method, path, &buf)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	x.s.ServeHTTP(w, r)
	return w
}

func (x tester) challenge() string {
	var c struct {
		Challenge string `json:"utfordring"`
	}
	json.NewDecoder(x.do("POST", "/gehoer-lagring/utfordring", "",
		nil).Body).Decode(&c)
	return c.Challenge
}

func clientData(kind, challenge, origin string) []byte {
	b, _ := json.Marshal(map[string]string{"type": kind,
		"challenge": challenge, "origin": origin})
	return b
}

// authData is what an authenticator signs over: the site's hash, the
// flags (user present), and a zero counter.
func authData(site string) []byte {
	h := sha256.Sum256([]byte(site))
	return append(h[:], 0x01, 0, 0, 0, 0)
}

func sign(key *ecdsa.PrivateKey, ad, cd []byte) []byte {
	cdHash := sha256.Sum256(cd)
	digest := sha256.Sum256(append(append([]byte{}, ad...), cdHash[:]...))
	sig, _ := ecdsa.SignASN1(rand.Reader, key, digest[:])
	return sig
}

// testDomain stands for the domain the page is served from
const testDomain = "gehoer.example.org"

func newTester(t *testing.T) tester {
	s, err := newServer(t.TempDir(), testDomain)
	if err != nil {
		t.Fatal(err)
	}
	return tester{t, s}
}

func TestPasskeyAndProgress(t *testing.T) {
	x := newTester(t)
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	spki, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
	accountID, credID := b64([]byte("a player of gehor!")),
		b64([]byte("credential-number-one"))
	origin := "https://" + testDomain

	// a new passkey
	reg := map[string]any{"konto": accountID, "id": credID,
		"key": b64(spki), "alg": -7,
		"clientDataJSON": b64(clientData("webauthn.create",
			x.challenge(), origin))}
	w := x.do("POST", "/gehoer-lagring/registrer", "", reg)
	if w.Code != 200 {
		t.Fatalf("register: %d %s", w.Code, w.Body)
	}
	var sess struct {
		Session string `json:"okt"`
	}
	json.NewDecoder(w.Body).Decode(&sess)

	// progress kept and given back
	if w := x.do("PUT", "/gehoer-lagring/framgang", sess.Session,
		`{"filer":{"a":"b"}}`); w.Code != http.StatusNoContent {
		t.Fatalf("put: %d %s", w.Code, w.Body)
	}
	if w := x.do("GET", "/gehoer-lagring/framgang", sess.Session,
		nil); w.Code != 200 ||
		!strings.Contains(w.Body.String(), `"a":"b"`) {
		t.Fatalf("get: %d %s", w.Code, w.Body)
	}
	if w := x.do("GET", "/gehoer-lagring/framgang", "",
		nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("without a session: %d", w.Code)
	}

	// signing in again, as on a new device
	signIn := func(site, origin string, challenge string,
		signer *ecdsa.PrivateKey) *httptest.ResponseRecorder {
		ad, cd := authData(site),
			clientData("webauthn.get", challenge, origin)
		return x.do("POST", "/gehoer-lagring/logg-inn", "",
			map[string]string{
				"id":                credID,
				"konto":             accountID,
				"clientDataJSON":    b64(cd),
				"authenticatorData": b64(ad),
				"signature":         b64(sign(signer, ad, cd)),
			})
	}
	w = signIn(testDomain, origin, x.challenge(), key)
	if w.Code != 200 {
		t.Fatalf("sign in: %d %s", w.Code, w.Body)
	}
	var again struct {
		Session string `json:"okt"`
	}
	json.NewDecoder(w.Body).Decode(&again)
	if w := x.do("GET", "/gehoer-lagring/framgang", again.Session,
		nil); w.Code != 200 {
		t.Fatalf("get after sign in: %d", w.Code)
	}

	// what must fail
	other, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	no := http.StatusUnauthorized
	w = signIn(testDomain, origin, x.challenge(), other)
	if w.Code != no {
		t.Errorf("another key signed: %d", w.Code)
	}
	w = signIn(testDomain, "https://evil.example", x.challenge(), key)
	if w.Code != no {
		t.Errorf("another page: %d", w.Code)
	}
	if w := signIn("evil.example", origin, x.challenge(),
		key); w.Code != http.StatusUnauthorized {
		t.Errorf("another site in authData: %d", w.Code)
	}
	w = signIn(testDomain, origin, "never-handed-out-challenge-xyz", key)
	if w.Code != no {
		t.Errorf("a made-up challenge: %d", w.Code)
	}
	c := x.challenge()
	signIn(testDomain, origin, c, key)
	if w := signIn(testDomain, origin, c, key); w.Code != no {
		t.Errorf("a challenge used twice: %d", w.Code)
	}
	reg["clientDataJSON"] = b64(clientData("webauthn.create",
		x.challenge(), origin))
	if w := x.do("POST", "/gehoer-lagring/registrer", "",
		reg); w.Code != http.StatusConflict {
		t.Errorf("the same account twice: %d", w.Code)
	}
}

func TestCode(t *testing.T) {
	x := newTester(t)
	w := x.do("POST", "/gehoer-lagring/ny-kode", "", nil)
	var made struct {
		Code    string `json:"kode"`
		Session string `json:"okt"`
	}
	json.NewDecoder(w.Body).Decode(&made)
	if w.Code != 200 || len(made.Code) != 19 {
		t.Fatalf("new code: %d %q", w.Code, made.Code)
	}
	x.do("PUT", "/gehoer-lagring/framgang", made.Session, `{"filer":{"x":"y"}}`)
	// typed back in capitals, without the dashes
	typed := strings.ToUpper(strings.ReplaceAll(made.Code, "-", ""))
	w = x.do("POST", "/gehoer-lagring/kode", "",
		map[string]string{"kode": typed})
	var sess struct {
		Session string `json:"okt"`
	}
	json.NewDecoder(w.Body).Decode(&sess)
	if w.Code != 200 {
		t.Fatalf("code: %d %s", w.Code, w.Body)
	}
	if w := x.do("GET", "/gehoer-lagring/framgang", sess.Session,
		nil); !strings.Contains(w.Body.String(), `"x":"y"`) {
		t.Fatalf("progress by code: %s", w.Body)
	}
	if w := x.do("POST", "/gehoer-lagring/kode", "",
		map[string]string{"kode": "aaaa-bbbb-cccc-dddd"},
	); w.Code != http.StatusNotFound {
		t.Errorf("a wrong code: %d", w.Code)
	}
}

func TestGuest(t *testing.T) {
	x := newTester(t)
	id := "gjestAbcdefghijklmnop"
	if w := x.do("PUT", "/gehoer-lagring/gjest/"+id, "",
		`{"filer":{"x":"y"}}`); w.Code != http.StatusNoContent {
		t.Fatalf("guest: %d %s", w.Code, w.Body)
	}
	data, err := os.ReadFile(filepath.Join(x.s.dir, "gjester", id+".json"))
	if err != nil || !strings.Contains(string(data), `"x":"y"`) {
		t.Fatalf("guest file: %v %s", err, data)
	}
	for _, bad := range []string{"kort",
		"../../kontoar/xxxxxxxxxxxxxxxx", "a/b"} {
		if w := x.do("PUT", "/gehoer-lagring/gjest/"+bad, "",
			`{}`); w.Code == http.StatusNoContent {
			t.Errorf("guest id %q let through", bad)
		}
	}
	if w := x.do("PUT", "/gehoer-lagring/gjest/"+id, "",
		`ikkje json`); w.Code != http.StatusBadRequest {
		t.Errorf("not JSON: %d", w.Code)
	}
	if w := x.do("PUT", "/gehoer-lagring/gjest/"+id, "",
		`"`+strings.Repeat("a", maxGuestSize)+`"`,
	); w.Code != http.StatusBadRequest {
		t.Errorf("too big: %d", w.Code)
	}
}

// A new guest is refused when the guests can't be counted, so the limit
// holds.
func TestGuestLimitFailsClosed(t *testing.T) {
	x := newTester(t)
	// the folder can be written to but not listed
	guests := filepath.Join(x.s.dir, "gjester")
	if err := os.Chmod(guests, 0o300); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(guests, 0o700) }) // for TempDir
	if _, err := os.ReadDir(guests); err == nil {
		t.Skip("the folder is listed all the same (as root?)")
	}
	path := "/gehoer-lagring/gjest/gjestAbcdefghijklmnop"
	w := x.do("PUT", path, "", `{"filer":{"x":"y"}}`)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("guests not counted, yet: %d %s", w.Code, w.Body)
	}
}

func TestHealthAndLimit(t *testing.T) {
	x := newTester(t)
	if w := x.do("GET", "/gehoer-lagring/", "", nil); w.Code != 200 {
		t.Fatalf("health: %d", w.Code)
	}
	if w := x.do("GET", "/", "", nil); w.Code != 200 {
		t.Fatalf("health without the mount point: %d", w.Code)
	}
	for i := 0; i < perMin; i++ {
		x.do("POST", "/gehoer-lagring/ny-kode", "", nil)
	}
	if w := x.do("POST", "/gehoer-lagring/ny-kode", "",
		nil); w.Code != http.StatusTooManyRequests {
		t.Errorf("limit: %d", w.Code)
	}
}

func TestAccountCodePasskeySignOut(t *testing.T) {
	x := newTester(t)
	var made struct {
		Code    string `json:"kode"`
		Session string `json:"okt"`
	}
	json.NewDecoder(x.do("POST", "/gehoer-lagring/ny-kode", "",
		nil).Body).Decode(&made)
	info := func() (m map[string]any) {
		w := x.do("GET", "/gehoer-lagring/konto", made.Session, nil)
		if w.Code != 200 {
			t.Fatalf("konto: %d", w.Code)
		}
		json.NewDecoder(w.Body).Decode(&m)
		return
	}
	m := info()
	if m["kode"] != true || m["passkeyar"] != 0.0 || m["lagra"] != nil {
		t.Fatalf("new code account: %v", m)
	}
	x.do("PUT", "/gehoer-lagring/framgang", made.Session, `{"filer":{}}`)
	if info()["lagra"] == nil {
		t.Fatal("no time of the last save")
	}

	// a passkey added to the code account
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	spki, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
	add := map[string]any{"id": b64([]byte("credential-number-two")),
		"key": b64(spki), "alg": -7,
		"clientDataJSON": b64(clientData("webauthn.create",
			x.challenge(), "https://"+testDomain))}
	if w := x.do("POST", "/gehoer-lagring/passkey", made.Session,
		add); w.Code != http.StatusNoContent {
		t.Fatalf("passkey: %d %s", w.Code, w.Body)
	}
	if info()["passkeyar"] != 1.0 {
		t.Fatal("passkey not kept")
	}

	// a new code: the old one no longer works
	var ny struct {
		Code string `json:"kode"`
	}
	json.NewDecoder(x.do("POST", "/gehoer-lagring/byt-kode", made.Session,
		nil).Body).Decode(&ny)
	if ny.Code == "" || ny.Code == made.Code {
		t.Fatal("no new code")
	}
	if w := x.do("POST", "/gehoer-lagring/kode", "",
		map[string]string{"kode": made.Code},
	); w.Code != http.StatusNotFound {
		t.Fatalf("old code still works: %d", w.Code)
	}
	if w := x.do("POST", "/gehoer-lagring/kode", "",
		map[string]string{"kode": ny.Code}); w.Code != 200 {
		t.Fatalf("new code: %d", w.Code)
	}

	// signed out: the session is gone
	x.do("POST", "/gehoer-lagring/logg-ut", made.Session, nil)
	if w := x.do("GET", "/gehoer-lagring/konto", made.Session,
		nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("after sign-out: %d", w.Code)
	}
}

// A request that names no proper konto or id is told so, with the same
// 400 as one that is not JSON, and told once.
func TestBadRequestAnswered(t *testing.T) {
	x := newTester(t)
	session := x.codeAccount()
	for _, route := range []string{"registrer", "logg-inn", "passkey"} {
		path := "/gehoer-lagring/" + route
		for _, body := range []string{"ikkje json", `{}`,
			`{"konto":"kort","id":"kort"}`} {
			w := x.do("POST", path, session, body)
			if w.Code != 400 || w.Body.String() != "invalid\n" {
				t.Errorf("%s, sent %s: %d %q, want 400 "+
					"and invalid once", route, body,
					w.Code, w.Body)
			}
		}
	}
}

// codeAccount makes an account with a code and gives its session.
func (x tester) codeAccount() string {
	var out struct {
		Session string `json:"okt"`
	}
	w := x.do("POST", "/gehoer-lagring/ny-kode", "", nil)
	json.NewDecoder(w.Body).Decode(&out)
	if out.Session == "" {
		x.t.Fatalf("ingen økt: %d %s", w.Code, w.Body)
	}
	return out.Session
}

func TestClasses(t *testing.T) {
	x := newTester(t)
	teacher, pupil, other := x.codeAccount(), x.codeAccount(), x.codeAccount()

	// the pupil's progress, as the page sends it
	doc := map[string]any{"versjon": 1, "namn": "Kari",
		"filer": map[string]string{
			progressKey: `{"xp":120,"bestLevel":4,` +
				`"streakDays":3,"streakLast":"2026-12-12",` +
				`"stars":2,"scores":{"fri":40}}`}}
	if w := x.do("PUT", "/gehoer-lagring/framgang", pupil, doc); w.Code != 204 {
		t.Fatalf("framgang: %d %s", w.Code, w.Body)
	}

	var made struct {
		ID   string `json:"id"`
		Name string `json:"namn"`
		Code string `json:"kode"`
	}
	w := x.do("POST", "/gehoer-lagring/klasse", teacher,
		map[string]string{"namn": "8B musikk"})
	json.NewDecoder(w.Body).Decode(&made)
	if w.Code != 200 || !classCodeRE.MatchString(made.Code) {
		t.Fatalf("ny klasse: %d %s", w.Code, w.Body)
	}
	if w := x.do("POST", "/gehoer-lagring/klasse", "",
		map[string]string{"namn": "x"}); w.Code != 401 {
		t.Fatalf("klasse utan økt: %d", w.Code)
	}

	// a wrong code is no class; the right one typed a child's way is
	if w := x.do("POST", "/gehoer-lagring/bli-med", pupil,
		map[string]string{"kode": "ZZZZZZ"}); w.Code != 404 {
		t.Fatalf("feil kode: %d", w.Code)
	}
	typed := strings.ToLower(made.Code[:3]) + "-" + made.Code[3:]
	for range 2 { // twice is once
		if w := x.do("POST", "/gehoer-lagring/bli-med", pupil,
			map[string]string{"kode": typed}); w.Code != 200 {
			t.Fatalf("bli med: %d %s", w.Code, w.Body)
		}
	}

	var seen struct {
		Name   string     `json:"namn"`
		Code   string     `json:"kode"`
		Pupils []pupilRow `json:"elevar"`
	}
	w = x.do("GET", "/gehoer-lagring/klasse/"+made.ID, teacher, nil)
	json.NewDecoder(w.Body).Decode(&seen)
	if w.Code != 200 || len(seen.Pupils) != 1 {
		t.Fatalf("klassa: %d %s", w.Code, w.Body)
	}
	if e := seen.Pupils[0]; e.Name != "Kari" || e.Level != 4 ||
		e.Points != 120 || e.Days != 3 || e.Lessons["fri"] != 40 {
		t.Fatalf("eleven: %+v", e)
	}
	// no one but the teacher sees the class: not the pupil, not another
	for _, who := range []string{pupil, other, ""} {
		w := x.do("GET", "/gehoer-lagring/klasse/"+made.ID, who, nil)
		if w.Code == 200 {
			t.Fatalf("klassa synt til ein annan: %s", w.Body)
		}
	}

	var mine struct {
		Teacher []struct {
			ID     string `json:"id"`
			Code   string `json:"kode"`
			Pupils int    `json:"elevar"`
		} `json:"laerar"`
		Pupil []struct {
			ID   string `json:"id"`
			Name string `json:"namn"`
			Code string `json:"kode"`
		} `json:"elev"`
	}
	json.NewDecoder(x.do("GET", "/gehoer-lagring/klassar", teacher,
		nil).Body).Decode(&mine)
	if len(mine.Teacher) != 1 || mine.Teacher[0].Pupils != 1 ||
		len(mine.Pupil) != 0 {
		t.Fatalf("læraren sine: %+v", mine)
	}
	json.NewDecoder(x.do("GET", "/gehoer-lagring/klassar", pupil,
		nil).Body).Decode(&mine)
	if len(mine.Pupil) != 1 || mine.Pupil[0].Name != "8B musikk" ||
		mine.Pupil[0].Code != "" {
		t.Fatalf("eleven sine: %+v", mine)
	}

	// the pupil leaves; another may not take the class away; the teacher may
	if w := x.do("POST", "/gehoer-lagring/forlat", pupil,
		map[string]string{"id": made.ID}); w.Code != 204 {
		t.Fatalf("forlat: %d", w.Code)
	}
	w = x.do("GET", "/gehoer-lagring/klasse/"+made.ID, teacher, nil)
	seen.Pupils = nil
	json.NewDecoder(w.Body).Decode(&seen)
	if len(seen.Pupils) != 0 {
		t.Fatalf("eleven er der enno: %s", w.Body)
	}
	if w := x.do("DELETE", "/gehoer-lagring/klasse/"+made.ID, other,
		nil); w.Code != 404 {
		t.Fatalf("ein annan sletta klassa: %d", w.Code)
	}
	if w := x.do("DELETE", "/gehoer-lagring/klasse/"+made.ID, teacher,
		nil); w.Code != 204 {
		t.Fatalf("slett: %d", w.Code)
	}
	if w := x.do("POST", "/gehoer-lagring/bli-med", pupil,
		map[string]string{"kode": made.Code}); w.Code != 404 {
		t.Fatalf("koden lever etter klassa: %d", w.Code)
	}
}

type pupilRow struct {
	Name    string         `json:"namn"`
	Level   int            `json:"nivaa"`
	Points  int            `json:"poeng"`
	Days    int            `json:"dagar"`
	Lessons map[string]int `json:"leksjonar"`
}
