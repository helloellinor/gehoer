//go:build !tinyweb

package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"gehoer/internal/drill"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Signing in from an app, on the Mac and on Android. The passkey is the
// site's, so it is used in the browser (cmd/server/appsignin.go):
//
//	begin    makes a secret and a word of its own (the state), and opens
//	         the page with the secret's hash
//	finish   is given what the browser came back with, and trades the
//	         code and the secret for the token
//	signOut  forgets the token here, and has the server end it
//
// How the browser comes back, and where secrets are kept, is the system's:
// signin_mac.go and signin_android.go.

// secretStore is where the system keeps what only this app may read.
type secretStore interface {
	// read gives "" when there is none by that name.
	read(name string) (string, error)
	write(name, value string) error // "" takes it away
}

// The names in the store.
const (
	secretSession = "session" // a session, as JSON
	secretAsking  = "asking"  // an asking, as JSON
	secretEnding  = "ending"  // tokens to end, a line for each
	secretDevice  = "device"  // what the points won here go by
)

// session is an app signed in.
type session struct {
	Token   string `json:"token"`
	Account string `json:"account"`
	// Machine is the one it was made on. Moved to a new Mac with all
	// else, it is no session there: the two could not be told apart.
	Machine string `json:"machine"`
}

// asking is a sign-in that is under way in the browser.
type asking struct {
	Verifier string    `json:"verifier"`
	State    string    `json:"state"`
	Until    time.Time `json:"until"`
}

// askingLasts is how long the player has in the browser.
const askingLasts = 15 * time.Minute

var (
	errNotAsked  = errors.New("a sign-in came back that was not asked for")
	errNoSession = errors.New("no session is kept here")
)

// signIn is who is signed in to the app, and how they do it.
type signIn struct {
	server  string // the progress server's address
	app     string // mac or android
	secrets secretStore
	machine string        // tells this machine from another
	device  func() string // what it calls itself, for the player to see
	// open opens a page in the player's browser
	open func(address string) error
	// listen makes ready for the browser to come back, and gives the
	// port it is to come to; nil where it comes back by a link
	listen func(language string) (port int, err error)

	mu  sync.Mutex
	now *serverAccount // who is signed in; nil: nobody
	// keeping is held while secrets are changed, off the drawing
	keeping sync.Mutex
	naming  sync.Mutex // held while the device is given its name
	ending  sync.Mutex // held while the server ends tokens (endOld)
}

func newSecret() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// tellSignIn tells the log of an error. None of them has a token, a code
// or an address in it.
func tellSignIn(err error) {
	if err != nil {
		rl.TraceLog(rl.LogWarning, "%s",
			fmt.Sprintf("GEHOER: signing in: %v", err))
	}
}

func (s *signIn) set(a *serverAccount) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.now = a
}

// account is Platform.Account.
func (s *signIn) account() drill.Account {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.now == nil {
		return nil // and not a nil *serverAccount, which is none
	}
	return s.now
}

func (s *signIn) readJSON(name string, v any) error {
	text, err := s.secrets.read(name)
	if err != nil || text == "" {
		return err
	}
	return json.Unmarshal([]byte(text), v)
}

func (s *signIn) writeJSON(name string, v any) error {
	text, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return s.secrets.write(name, string(text))
}

// load finds who was signed in when the app was last open.
func (s *signIn) load() error {
	s.keeping.Lock()
	defer s.keeping.Unlock()
	return s.loadKept()
}

func (s *signIn) loadKept() error {
	var kept session
	if err := s.readJSON(secretSession, &kept); err != nil {
		return err
	}
	if kept.Token == "" || kept.Machine != s.machine {
		return nil
	}
	device, err := s.deviceName()
	if err != nil {
		return err
	}
	s.set(&serverAccount{id: kept.Account, device: device,
		base: s.server, token: s.token})
	return nil
}

// token is read each time it is used, and kept nowhere else.
func (s *signIn) token() (string, error) {
	var kept session
	if err := s.readJSON(secretSession, &kept); err != nil {
		return "", err
	}
	if kept.Token == "" {
		return "", errNoSession
	}
	return kept.Token, nil
}

// deviceName is what the points won here go by. It is made once, stays
// when the player signs out, and is another on another machine.
func (s *signIn) deviceName() (string, error) {
	s.naming.Lock()
	defer s.naming.Unlock()
	name, err := s.secrets.read(secretDevice)
	if err != nil {
		return "", err
	}
	if name == "" {
		name = newSecret()
		if err := s.secrets.write(secretDevice, name); err != nil {
			return "", err
		}
	}
	h := sha256.Sum256([]byte(name + " " + s.machine))
	return fmt.Sprintf("%s-%x", s.app, h[:8]), nil
}

// begin opens the page where the player says yes. Begun again, the one
// before is void.
func (s *signIn) begin(language string) error {
	s.keeping.Lock()
	defer s.keeping.Unlock()
	port := 0
	if s.listen != nil {
		var err error
		if port, err = s.listen(language); err != nil {
			return err
		}
	}
	a := asking{Verifier: newSecret(), State: newSecret(),
		Until: time.Now().Add(askingLasts)}
	if err := s.writeJSON(secretAsking, a); err != nil {
		return err
	}
	h := sha256.Sum256([]byte(a.Verifier))
	ask := url.Values{"app": {s.app}, "device": {s.device()},
		"lang": {language}, "state": {a.State}, "challenge": {
			base64.RawURLEncoding.EncodeToString(h[:])}}
	if port != 0 {
		ask.Set("port", strconv.Itoa(port))
	}
	// after the #: the browser sends that to no server
	return s.open(s.server + "app/sign-in#" + ask.Encode())
}

// finish takes what the browser came back with. Anyone on the machine may
// send the app something that looks like it, so it is nothing without the
// state; and what was asked for is used up by the first that has it.
func (s *signIn) finish(back url.Values) error {
	s.keeping.Lock()
	defer s.keeping.Unlock()
	var a asking
	if err := s.readJSON(secretAsking, &a); err != nil {
		return err
	}
	if a.State == "" || time.Now().After(a.Until) ||
		subtle.ConstantTimeCompare([]byte(a.State),
			[]byte(back.Get("state"))) != 1 {
		return errNotAsked
	}
	if err := s.secrets.write(secretAsking, ""); err != nil {
		return err
	}
	kept, err := s.trade(back.Get("code"), a.Verifier)
	if err != nil {
		return err
	}
	// the one it takes the place of is ended too
	var old session
	if s.readJSON(secretSession, &old) == nil && old.Token != "" {
		if err := s.toEnd(old.Token); err != nil {
			return err
		}
	}
	if err := s.writeJSON(secretSession, kept); err != nil {
		// not kept, so nobody may have it: the server ends it now
		return errors.Join(err, s.end(kept.Token))
	}
	if err := s.loadKept(); err != nil {
		return err
	}
	if s.account() == nil {
		return errNoSession // written, and yet not to be read
	}
	go func() { tellSignIn(s.endOld()) }()
	return nil
}

// trade gives the server the code and the secret, for a session.
func (s *signIn) trade(code, verifier string) (session, error) {
	body, err := json.Marshal(map[string]string{"code": code,
		"verifier": verifier})
	if err != nil {
		return session{}, err
	}
	status, answer, err := s.post("app/token", "", body)
	if err != nil {
		return session{}, err
	}
	kept := session{Machine: s.machine}
	if status != http.StatusOK ||
		json.Unmarshal(answer, &kept) != nil || kept.Token == "" ||
		kept.Account == "" {
		return session{}, fmt.Errorf("the server answered %d", status)
	}
	kept.Machine = s.machine // whatever the answer said
	return kept, nil
}

// signInClient has less time than progressClient, for little is sent, and
// a player may be waiting for it.
var signInClient = &http.Client{Timeout: 30 * time.Second,
	CheckRedirect: progressClient.CheckRedirect}

func (s *signIn) post(path, token string, body []byte) (int, []byte,
	error) {
	return ask(signInClient, s.server, token, http.MethodPost, path,
		body)
}

// signOut forgets the token here at once. The server is asked to end it,
// and asked again at the next start if there is no net now.
func (s *signIn) signOut() error {
	s.keeping.Lock()
	var kept session
	err := s.readJSON(secretSession, &kept)
	if err == nil && kept.Token != "" {
		err = s.toEnd(kept.Token)
	}
	err = errors.Join(err, s.secrets.write(secretSession, ""))
	s.keeping.Unlock()
	return errors.Join(err, s.endOld())
}

// toEnd notes a token the server is to end. Hold keeping.
func (s *signIn) toEnd(token string) error {
	waiting, err := s.secrets.read(secretEnding)
	if err != nil {
		return err
	}
	return s.secrets.write(secretEnding,
		strings.TrimSpace(waiting+"\n"+token))
}

// endOld has the server end the tokens that are noted. Those it could not
// be asked about stay noted. keeping is not held while the server thinks: a
// player who signs out meanwhile is signed out here at once.
func (s *signIn) endOld() error {
	s.ending.Lock()
	defer s.ending.Unlock()
	s.keeping.Lock()
	waiting, err := s.secrets.read(secretEnding)
	s.keeping.Unlock()
	if err != nil || waiting == "" {
		return err
	}
	ended := map[string]bool{}
	var failed error
	for _, token := range strings.Fields(waiting) {
		if err := s.end(token); err != nil {
			failed = err
			continue
		}
		ended[token] = true
	}
	if len(ended) == 0 {
		return failed
	}
	s.keeping.Lock()
	defer s.keeping.Unlock()
	// read again: more may have been noted
	waiting, err = s.secrets.read(secretEnding)
	if err != nil {
		return errors.Join(failed, err)
	}
	left := slices.DeleteFunc(strings.Fields(waiting),
		func(token string) bool { return ended[token] })
	return errors.Join(failed, s.secrets.write(secretEnding,
		strings.Join(left, "\n")))
}

func (s *signIn) end(token string) error {
	status, _, err := s.post("app/sign-out", token, nil)
	if err == nil && status != http.StatusNoContent {
		err = fmt.Errorf("not signed out there: the server answered %d",
			status)
	}
	return err
}

// retryAfter is how long the server asks for: it says seconds, or a date.
// No server has the player's progress wait for more than a day.
func retryAfter(res *http.Response) time.Duration {
	text := res.Header.Get("Retry-After")
	var wait time.Duration
	if n, err := strconv.Atoi(text); err == nil {
		wait = time.Duration(min(n, 1e6)) * time.Second
	} else if at, err := http.ParseTime(text); err == nil {
		wait = time.Until(at)
	}
	return min(max(wait, 0), 24*time.Hour)
}

// ask sends the server one question. An error never has the address or the
// key in it: it goes to the log. An answer that is gzipped is unpacked by
// net/http.
func ask(client *http.Client, base, token, method, path string,
	body []byte) (status int, answer []byte, err error) {
	at, err := url.Parse(base + path)
	if err != nil || at.Scheme != "https" && at.Hostname() != "127.0.0.1" {
		return 0, nil, errNotSecure
	}
	req, err := http.NewRequest(method, at.String(),
		bytes.NewReader(body))
	if err != nil {
		return 0, nil, errNotSecure
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := client.Do(req)
	if err != nil {
		return 0, nil, errors.New("no answer from the server")
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusTooManyRequests, http.StatusServiceUnavailable:
		return 0, nil, &drill.BusyError{For: retryAfter(res)}
	}
	answer, err = io.ReadAll(io.LimitReader(res.Body, mostAnswer))
	if err != nil {
		return 0, nil, errors.New("the server's answer was cut off")
	}
	return res.StatusCode, answer, nil
}
