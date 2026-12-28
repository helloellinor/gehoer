//go:build !tinyweb && !android

package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// memorySecrets is a secretStore for a test.
type memorySecrets struct {
	mu    sync.Mutex
	kept  map[string]string
	fails bool // writing does
}

func (m *memorySecrets) read(name string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.kept[name], nil
}

func (m *memorySecrets) write(name, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fails && name == secretSession {
		return errors.New("full")
	}
	if value == "" {
		delete(m.kept, name)
	} else {
		m.kept[name] = value
	}
	return nil
}

// signInTest is an app, and a server that lets in what the browser let in.
type signInTest struct {
	*signIn
	secrets *memorySecrets
	page    url.Values // what the page was opened with
	mu      sync.Mutex
	ended   []string // tokens
	noNet   bool     // signing out does not come through
	tokens  int
}

func newSignIn(t *testing.T) *signInTest {
	x := &signInTest{secrets: &memorySecrets{kept: map[string]string{}}}
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter, r *http.Request) {
		x.mu.Lock()
		defer x.mu.Unlock()
		switch r.URL.Path {
		case "/app/token":
			var in struct{ Code, Verifier string }
			_ = json.NewDecoder(r.Body).Decode(&in)
			h := sha256.Sum256([]byte(in.Verifier))
			if in.Code != "good" || x.page.Get("challenge") !=
				base64.RawURLEncoding.EncodeToString(h[:]) {
				w.WriteHeader(400)
				return
			}
			x.tokens++
			_, _ = io.WriteString(w, `{"token":"token-`+
				string(rune('0'+x.tokens))+`","account":"anna"}`)
		case "/app/sign-out":
			if x.noNet {
				w.WriteHeader(502)
				return
			}
			x.ended = append(x.ended, strings.TrimPrefix(
				r.Header.Get("Authorization"), "Bearer "))
			w.WriteHeader(204)
		}
	}))
	t.Cleanup(server.Close)
	x.signIn = &signIn{server: server.URL + "/", app: "android",
		machine: "here", secrets: x.secrets,
		device: func() string { return "Test & phone" },
		open: func(address string) error {
			u, err := url.Parse(address)
			if err != nil || u.RawQuery != "" {
				t.Errorf("the server is told: %s, %v", address, err)
			}
			x.page, _ = url.ParseQuery(u.EscapedFragment())
			return nil
		}}
	return x
}

func (x *signInTest) back(code string) url.Values {
	return url.Values{"code": {code}, "state": {x.page.Get("state")}}
}

func (x *signInTest) signedInAs() string {
	if a := x.account(); a != nil {
		return a.ID()
	}
	return ""
}

func (x *signInTest) endedNow() []string {
	x.mu.Lock()
	defer x.mu.Unlock()
	return append([]string{}, x.ended...)
}

func TestSignInAndOut(t *testing.T) {
	x := newSignIn(t)
	if err := x.begin("nn"); err != nil {
		t.Fatal(err)
	}
	if x.page.Get("device") != "Test & phone" ||
		x.page.Get("lang") != "nn" || x.page.Get("app") != "android" {
		t.Errorf("the page is asked with %v", x.page)
	}
	for name, v := range x.secrets.kept {
		if strings.Contains(v, x.page.Get("challenge")) {
			t.Errorf("%s holds the hash, and not the secret", name)
		}
	}
	if err := x.finish(x.back("good")); err != nil ||
		x.signedInAs() != "anna" {
		t.Fatalf("signed in as %q, %v", x.signedInAs(), err)
	}
	device := x.account().Device()

	// at the next start
	again := &signIn{server: x.server, app: x.app, machine: "here",
		secrets: x.secrets}
	if err := again.load(); err != nil || again.account() == nil ||
		again.account().Device() != device {
		t.Errorf("at the next start: %v, %v", again.account(), err)
	}
	// and on another machine that all was moved to
	moved := &signIn{server: x.server, app: x.app, machine: "there",
		secrets: x.secrets}
	if err := moved.load(); err != nil || moved.account() != nil {
		t.Errorf("moved, it is signed in still: %v", err)
	}

	x.set(nil)
	if err := x.signOut(); err != nil {
		t.Error(err)
	}
	if got := x.endedNow(); len(got) != 1 || got[0] != "token-1" {
		t.Errorf("the server ended %v", got)
	}
	left := maps.Clone(x.secrets.kept)
	delete(left, secretDevice)
	if len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
	if _, err := x.token(); err == nil {
		t.Error("the token is here still")
	}
}

// What comes back without the state, or twice, or late, does nothing.
func TestSignInNotAsked(t *testing.T) {
	x := newSignIn(t)
	if err := x.finish(url.Values{"code": {"good"},
		"state": {""}}); !errors.Is(err, errNotAsked) {
		t.Errorf("nothing was asked: %v", err)
	}
	_ = x.begin("nn")
	if err := x.finish(url.Values{"code": {"good"},
		"state": {"a guess"}}); !errors.Is(err, errNotAsked) {
		t.Errorf("a wrong state: %v", err)
	}
	first := x.back("good")
	_ = x.begin("nn") // begun again: the first is void
	if err := x.finish(first); !errors.Is(err, errNotAsked) {
		t.Errorf("the one before: %v", err)
	}
	good := x.back("good")
	if err := x.finish(good); err != nil {
		t.Errorf("the right one after them: %v", err)
	}
	if err := x.finish(good); !errors.Is(err, errNotAsked) ||
		x.tokens != 1 {
		t.Errorf("twice: %v, %d tokens", err, x.tokens)
	}
	_ = x.begin("nn")
	late, _ := json.Marshal(asking{State: x.page.Get("state"),
		Verifier: "v", Until: time.Now().Add(-time.Second)})
	x.secrets.kept[secretAsking] = string(late)
	if err := x.finish(x.back("good")); !errors.Is(err, errNotAsked) {
		t.Errorf("late: %v", err)
	}
}

func TestSignInRefused(t *testing.T) {
	x := newSignIn(t)
	_ = x.begin("nn")
	err := x.finish(x.back("a-bad-code"))
	if err == nil || x.signedInAs() != "" {
		t.Errorf("signed in as %q, %v", x.signedInAs(), err)
	}
	for _, secret := range []string{"a-bad-code", x.page.Get("state"),
		x.server} {
		if strings.Contains(err.Error(), secret) {
			t.Errorf("the log is told %q", err)
		}
	}
	// a token that can't be kept is ended
	x.secrets.fails = true
	_ = x.begin("nn")
	if err := x.finish(x.back("good")); err == nil ||
		x.signedInAs() != "" || len(x.endedNow()) != 1 {
		t.Errorf("not kept: %v, ended %v", err, x.ended)
	}
}

// Signed out without net, the server is asked at the next start.
func TestSignOutWithoutNet(t *testing.T) {
	x := newSignIn(t)
	_ = x.begin("nn")
	if err := x.finish(x.back("good")); err != nil {
		t.Fatal(err)
	}
	x.mu.Lock()
	x.noNet = true
	x.mu.Unlock()
	x.set(nil)
	if err := x.signOut(); err == nil {
		t.Error("it says that the server was told")
	}
	if err := x.load(); err != nil || x.signedInAs() != "" {
		t.Errorf("still signed in here: %v", err)
	}
	x.mu.Lock()
	x.noNet = false
	x.mu.Unlock()
	if err := x.endOld(); err != nil || len(x.endedNow()) != 1 {
		t.Errorf("at the next start: %v, %v", x.endedNow(), err)
	}
	if x.secrets.kept[secretEnding] != "" {
		t.Error("it is asked for ever")
	}
}

// While the server thinks about an old session, for as long as it likes,
// the player can sign out here, and is not signed in at the next start.
func TestSignOutWhileTheServerThinks(t *testing.T) {
	x := newSignIn(t)
	_ = x.begin("nn")
	if err := x.finish(x.back("good")); err != nil {
		t.Fatal(err)
	}
	x.keeping.Lock()
	err := x.toEnd("an-old-token")
	x.keeping.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	x.mu.Lock() // the server answers nothing from here
	var both sync.WaitGroup
	both.Go(func() { _ = x.endOld() })
	time.Sleep(50 * time.Millisecond) // it has asked by now
	both.Go(func() { _ = x.signOut() })
	gone := false
	for range 100 {
		if text, _ := x.secrets.read(secretSession); text == "" {
			gone = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	x.mu.Unlock()
	both.Wait()
	if !gone {
		t.Error("it waited for the server")
	}
	ended := x.endedNow()
	slices.Sort(ended)
	if !slices.Equal(ended, []string{"an-old-token", "token-1"}) {
		t.Errorf("ended: %q", ended)
	}
	if text, _ := x.secrets.read(secretEnding); text != "" {
		t.Error("some are asked about for ever")
	}
}

// Asked by the game and by the sign-in at once, the device has one name.
func TestOneNameForTheDevice(t *testing.T) {
	x := newSignIn(t)
	names := make([]string, 20)
	var all sync.WaitGroup
	for i := range names {
		all.Go(func() { names[i], _ = x.deviceName() })
	}
	all.Wait()
	if names[0] == "" || len(slices.Compact(names)) != 1 {
		t.Errorf("the names: %q", names)
	}
}

// The token goes to nobody but the server, and only by https.
func TestSignInNeedsHTTPS(t *testing.T) {
	x := newSignIn(t)
	x.server = "http://gehoer.example.org/"
	if err := x.end("token"); !errors.Is(err, errNotSecure) {
		t.Errorf("sent in the open: %v", err)
	}
}
