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

func (x tester) do(method, path, token string, body any) *httptest.ResponseRecorder {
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
	var c struct{ Utfordring string }
	json.NewDecoder(x.do("POST", "/gehoer-lagring/utfordring", "", nil).Body).Decode(&c)
	return c.Utfordring
}

func clientData(kind, challenge, origin string) []byte {
	b, _ := json.Marshal(map[string]string{"type": kind, "challenge": challenge, "origin": origin})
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

func newTester(t *testing.T) tester {
	s, err := newServer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return tester{t, s}
}

func TestPasskeyAndProgress(t *testing.T) {
	x := newTester(t)
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	spki, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
	konto, credID := b64([]byte("a player of gehor!")), b64([]byte("credential-number-one"))
	origin := "https://" + rpID

	// a new passkey
	reg := map[string]any{"konto": konto, "id": credID, "key": b64(spki), "alg": -7,
		"clientDataJSON": b64(clientData("webauthn.create", x.challenge(), origin))}
	w := x.do("POST", "/gehoer-lagring/registrer", "", reg)
	if w.Code != 200 {
		t.Fatalf("register: %d %s", w.Code, w.Body)
	}
	var sess struct{ Okt string }
	json.NewDecoder(w.Body).Decode(&sess)

	// progress kept and given back
	if w := x.do("PUT", "/gehoer-lagring/framgang", sess.Okt, `{"filer":{"a":"b"}}`); w.Code != http.StatusNoContent {
		t.Fatalf("put: %d %s", w.Code, w.Body)
	}
	if w := x.do("GET", "/gehoer-lagring/framgang", sess.Okt, nil); w.Code != 200 || !strings.Contains(w.Body.String(), `"a":"b"`) {
		t.Fatalf("get: %d %s", w.Code, w.Body)
	}
	if w := x.do("GET", "/gehoer-lagring/framgang", "", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("without a session: %d", w.Code)
	}

	// signing in again, as on a new device
	signIn := func(site, origin string, challenge string, signer *ecdsa.PrivateKey) *httptest.ResponseRecorder {
		ad, cd := authData(site), clientData("webauthn.get", challenge, origin)
		return x.do("POST", "/gehoer-lagring/logg-inn", "", map[string]string{"id": credID, "konto": konto,
			"clientDataJSON": b64(cd), "authenticatorData": b64(ad), "signature": b64(sign(signer, ad, cd))})
	}
	w = signIn(rpID, origin, x.challenge(), key)
	if w.Code != 200 {
		t.Fatalf("sign in: %d %s", w.Code, w.Body)
	}
	var again struct{ Okt string }
	json.NewDecoder(w.Body).Decode(&again)
	if w := x.do("GET", "/gehoer-lagring/framgang", again.Okt, nil); w.Code != 200 {
		t.Fatalf("get after sign in: %d", w.Code)
	}

	// what must fail
	other, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if w := signIn(rpID, origin, x.challenge(), other); w.Code != http.StatusUnauthorized {
		t.Errorf("another key signed: %d", w.Code)
	}
	if w := signIn(rpID, "https://evil.example", x.challenge(), key); w.Code != http.StatusUnauthorized {
		t.Errorf("another page: %d", w.Code)
	}
	if w := signIn("evil.example", origin, x.challenge(), key); w.Code != http.StatusUnauthorized {
		t.Errorf("another site in authData: %d", w.Code)
	}
	if w := signIn(rpID, origin, "never-handed-out-challenge-xyz", key); w.Code != http.StatusUnauthorized {
		t.Errorf("a made-up challenge: %d", w.Code)
	}
	c := x.challenge()
	signIn(rpID, origin, c, key)
	if w := signIn(rpID, origin, c, key); w.Code != http.StatusUnauthorized {
		t.Errorf("a challenge used twice: %d", w.Code)
	}
	reg["clientDataJSON"] = b64(clientData("webauthn.create", x.challenge(), origin))
	if w := x.do("POST", "/gehoer-lagring/registrer", "", reg); w.Code != http.StatusConflict {
		t.Errorf("the same account twice: %d", w.Code)
	}
}

func TestCode(t *testing.T) {
	x := newTester(t)
	w := x.do("POST", "/gehoer-lagring/ny-kode", "", nil)
	var made struct{ Kode, Okt string }
	json.NewDecoder(w.Body).Decode(&made)
	if w.Code != 200 || len(made.Kode) != 19 {
		t.Fatalf("new code: %d %q", w.Code, made.Kode)
	}
	x.do("PUT", "/gehoer-lagring/framgang", made.Okt, `{"filer":{"x":"y"}}`)
	// typed back in capitals, without the dashes
	typed := strings.ToUpper(strings.ReplaceAll(made.Kode, "-", ""))
	w = x.do("POST", "/gehoer-lagring/kode", "", map[string]string{"kode": typed})
	var sess struct{ Okt string }
	json.NewDecoder(w.Body).Decode(&sess)
	if w.Code != 200 {
		t.Fatalf("code: %d %s", w.Code, w.Body)
	}
	if w := x.do("GET", "/gehoer-lagring/framgang", sess.Okt, nil); !strings.Contains(w.Body.String(), `"x":"y"`) {
		t.Fatalf("progress by code: %s", w.Body)
	}
	if w := x.do("POST", "/gehoer-lagring/kode", "", map[string]string{"kode": "aaaa-bbbb-cccc-dddd"}); w.Code != http.StatusNotFound {
		t.Errorf("a wrong code: %d", w.Code)
	}
}

func TestGuest(t *testing.T) {
	x := newTester(t)
	id := "gjestAbcdefghijklmnop"
	if w := x.do("PUT", "/gehoer-lagring/gjest/"+id, "", `{"filer":{"x":"y"}}`); w.Code != http.StatusNoContent {
		t.Fatalf("guest: %d %s", w.Code, w.Body)
	}
	data, err := os.ReadFile(filepath.Join(x.s.dir, "gjester", id+".json"))
	if err != nil || !strings.Contains(string(data), `"x":"y"`) {
		t.Fatalf("guest file: %v %s", err, data)
	}
	for _, bad := range []string{"kort", "../../kontoar/xxxxxxxxxxxxxxxx", "a/b"} {
		if w := x.do("PUT", "/gehoer-lagring/gjest/"+bad, "", `{}`); w.Code == http.StatusNoContent {
			t.Errorf("guest id %q let through", bad)
		}
	}
	if w := x.do("PUT", "/gehoer-lagring/gjest/"+id, "", `ikkje json`); w.Code != http.StatusBadRequest {
		t.Errorf("not JSON: %d", w.Code)
	}
	if w := x.do("PUT", "/gehoer-lagring/gjest/"+id, "", `"`+strings.Repeat("a", maxGuestSize)+`"`); w.Code != http.StatusBadRequest {
		t.Errorf("too big: %d", w.Code)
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
	if w := x.do("POST", "/gehoer-lagring/ny-kode", "", nil); w.Code != http.StatusTooManyRequests {
		t.Errorf("limit: %d", w.Code)
	}
}

func TestAccountCodePasskeySignOut(t *testing.T) {
	x := newTester(t)
	var made struct{ Kode, Okt string }
	json.NewDecoder(x.do("POST", "/gehoer-lagring/ny-kode", "", nil).Body).Decode(&made)
	info := func() (m map[string]any) {
		w := x.do("GET", "/gehoer-lagring/konto", made.Okt, nil)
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
	x.do("PUT", "/gehoer-lagring/framgang", made.Okt, `{"filer":{}}`)
	if info()["lagra"] == nil {
		t.Fatal("no time of the last save")
	}

	// a passkey added to the code account
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	spki, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
	add := map[string]any{"id": b64([]byte("credential-number-two")), "key": b64(spki), "alg": -7,
		"clientDataJSON": b64(clientData("webauthn.create", x.challenge(), "https://"+rpID))}
	if w := x.do("POST", "/gehoer-lagring/passkey", made.Okt, add); w.Code != http.StatusNoContent {
		t.Fatalf("passkey: %d %s", w.Code, w.Body)
	}
	if info()["passkeyar"] != 1.0 {
		t.Fatal("passkey not kept")
	}

	// a new code: the old one no longer works
	var ny struct{ Kode string }
	json.NewDecoder(x.do("POST", "/gehoer-lagring/byt-kode", made.Okt, nil).Body).Decode(&ny)
	if ny.Kode == "" || ny.Kode == made.Kode {
		t.Fatal("no new code")
	}
	if w := x.do("POST", "/gehoer-lagring/kode", "", map[string]string{"kode": made.Kode}); w.Code != http.StatusNotFound {
		t.Fatalf("old code still works: %d", w.Code)
	}
	if w := x.do("POST", "/gehoer-lagring/kode", "", map[string]string{"kode": ny.Kode}); w.Code != 200 {
		t.Fatalf("new code: %d", w.Code)
	}

	// signed out: the session is gone
	x.do("POST", "/gehoer-lagring/logg-ut", made.Okt, nil)
	if w := x.do("GET", "/gehoer-lagring/konto", made.Okt, nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("after sign-out: %d", w.Code)
	}
}
