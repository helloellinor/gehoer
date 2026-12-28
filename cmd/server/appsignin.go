package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// How Gehør's own apps, on the Mac and on Android, sign in (OAuth for
// native apps, RFC 8252, with PKCE, RFC 7636). The passkey belongs to the
// site, so it is used in the browser, and never in the app:
//
//	the app      makes a secret, and opens the page app/sign-in with the
//	             secret's hash (the challenge) and a word of its own (the
//	             state), after the #, where no log sees them
//	the page     says which device is asking. On «Ja» it uses the passkey
//	             or the code: app/proof
//	app/allow    trades that proof for a one-time code, and says where the
//	             browser is to go back to: the app
//	app/token    trades the code and the secret for a session of the app's
//
// The code goes only to the browser that said yes, and from there to an app
// on the same device. So a link sent to someone gives the sender nothing.
// Another app that catches the code lacks the secret.
//
// An app's session is kept in appsessions/, and never in okter/. The other
// routes look only there, so an app reaches the progress, and nothing else
// of the account.

const (
	// proofLasts is how long a browser counts as having just used the
	// passkey or the code.
	proofLasts = 10 * time.Minute
	// codeLasts is how long an app has to fetch its session.
	codeLasts = 3 * time.Minute
	// appIdle is how long an app may be away before it must sign in
	// again. What was played there is not lost by it.
	appIdle = 180 * 24 * time.Hour
	// signInsPerMin is how often one address may ask the routes here.
	// One sign-in asks three times, and a class has one address
	signInsPerMin = 30
	// mostWaiting is how many proofs, and how many codes, one account
	// may have. There is no limit for all together: whoever filled that
	// would keep a player from signing out a lost phone
	mostWaiting = 6

	appTokenStart = "gehoer-app-"
	androidBack   = "no.gehoer:/signed-in"
)

// proof is that a browser just used the passkey or the code.
type proof struct {
	account string
	until   time.Time
}

func (p proof) waits() (string, time.Time)    { return p.account, p.until }
func (c *appCode) waits() (string, time.Time) { return c.Account, c.until }

// makeRoom deletes what has lapsed, and the account's oldest ones, so that
// it may have one more. Hold s.mu.
func makeRoom[W interface{ waits() (string, time.Time) }](
	all map[string]W, accountID string) {
	var own []string
	for k, one := range all {
		account, until := one.waits()
		if time.Now().After(until) {
			delete(all, k)
		} else if account == accountID {
			own = append(own, k)
		}
	}
	// they all last equally long, so the oldest lapses first
	slices.SortFunc(own, func(a, b string) int {
		_, first := all[a].waits()
		_, second := all[b].waits()
		return first.Compare(second)
	})
	for len(own) >= mostWaiting {
		delete(all, own[0])
		own = own[1:]
	}
}

// appCode is a yes to one app on one device, until it is fetched.
type appCode struct {
	appSession
	challenge string // the hash of the app's secret, base64url
	until     time.Time
	used      bool
	session   string // the session's file, when it has been fetched
}

// appSession is an app that is signed in: a file in appsessions/, named by
// the hash of its token. When the file was last changed is when the app
// was last here.
type appSession struct {
	Account string    `json:"account"`
	App     string    `json:"app"`    // mac or android
	Device  string    `json:"device"` // what the device calls itself
	Made    time.Time `json:"made"`
}

func hashName(secret string) string {
	h := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(h[:])
}

// appRoutes answers the routes of the apps' sign-in, and of the list of
// devices (devices.go). It tells whether the path was one of them.
func (s *server) appRoutes(w http.ResponseWriter, r *http.Request,
	path string) bool {
	switch r.Method + " " + path {
	case "GET app/sign-in", "GET app/devices", "GET app/done":
		appPage(w, "page.html")
	case "GET app/page.js", "GET app/page.css":
		appPage(w, strings.TrimPrefix(path, "app/"))
	case "POST app/proof":
		s.prove(w, r)
	case "POST app/allow":
		s.allowApp(w, r)
	case "POST app/token":
		s.appToken(w, r)
	case "POST app/sign-out":
		s.appSignOut(w, r)
	case "GET devices":
		s.listDevices(w, r)
	case "POST devices/end":
		s.endDevice(w, r)
	case "POST devices/end-others":
		s.endOthers(w, r)
	default:
		return false
	}
	return true
}

// tooOften answers 429 when an address asks to sign in too often. It has a
// count of its own, so that apps in step with their accounts take nothing
// from it.
func (s *server) tooOften(w http.ResponseWriter, r *http.Request) bool {
	if s.within("sign-in "+address(r), signInsPerMin) {
		return false
	}
	http.Error(w, "too many", http.StatusTooManyRequests)
	return true
}

// prove takes a passkey's signature or the account's code, as logg-inn and
// kode do. It gives a proof to use here, and makes no session.
func (s *server) prove(w http.ResponseWriter, r *http.Request) {
	var in struct {
		assertion
		Code string `json:"kode"`
	}
	if s.tooOften(w, r) || !readJSON(w, r, &in) {
		return
	}
	var accountID string
	if in.Code != "" {
		accountID = s.accountByCode(w, in.Code)
	} else {
		accountID = s.accountByPasskey(w, in.assertion)
	}
	if accountID == "" {
		return
	}
	token := randomID(32)
	s.mu.Lock()
	makeRoom(s.proofs, accountID)
	s.proofs[hashName(token)] = proof{accountID,
		time.Now().Add(proofLasts)}
	s.mu.Unlock()
	writeJSON(w, map[string]string{"proof": token})
}

// proven is the account the request has a proof for. Without one it
// answers 401 itself, and gives "". Once: the proof is then used up.
func (s *server) proven(w http.ResponseWriter, r *http.Request,
	once bool) string {
	key := hashName(r.Header.Get("Gehoer-Proof"))
	s.mu.Lock()
	p, ok := s.proofs[key]
	if once {
		delete(s.proofs, key)
	}
	s.mu.Unlock()
	if !ok || time.Now().After(p.until) {
		http.Error(w, "prove it", http.StatusUnauthorized)
		return ""
	}
	return p.account
}

// deviceName is the name a device gave itself, made fit to show: one line,
// and nothing in it that can turn the text round or hide a part.
func deviceName(name string) string {
	name = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) && !unicode.IsSpace(r) {
			return -1
		}
		return r
	}, name)), " ")
	if letters := []rune(name); len(letters) > 40 {
		name = string(letters[:40])
	}
	return name
}

// backTo is where the browser goes with the code: to the port the Mac's app
// listens on, on the Mac itself, or to Android's app. There is no address
// for the page to choose. "" when there is no such app.
func backTo(app string, port int) string {
	switch {
	case app == "mac" && port >= 1024 && port <= 65535:
		return "http://127.0.0.1:" + strconv.Itoa(port) + "/signed-in"
	case app == "android" && port == 0:
		return androidBack
	}
	return ""
}

func (s *server) allowApp(w http.ResponseWriter, r *http.Request) {
	var in struct {
		App       string `json:"app"`
		Device    string `json:"device"`
		Port      int    `json:"port"`
		Challenge string `json:"challenge"`
		State     string `json:"state"`
	}
	if s.tooOften(w, r) || !readJSON(w, r, &in) {
		return
	}
	back := backTo(in.App, in.Port)
	hash, err := base64.RawURLEncoding.DecodeString(in.Challenge)
	if back == "" || err != nil || len(hash) != sha256.Size ||
		!idRE.MatchString(in.State) {
		http.Error(w, "invalid", http.StatusBadRequest)
		return
	}
	code := s.codeFor(w, r, appCode{challenge: in.Challenge,
		appSession: appSession{App: in.App,
			Device: deviceName(in.Device)}})
	if code == "" {
		return
	}
	writeJSON(w, map[string]string{"back": back + "?" + url.Values{
		"code": {code}, "state": {in.State}}.Encode()})
}

// codeFor trades the request's proof for a one-time code. The one becomes
// the other in one step, for whoever signs out all others (endOthers): in
// between there would be neither to find.
func (s *server) codeFor(w http.ResponseWriter, r *http.Request,
	c appCode) string {
	s.signingIn.Lock()
	defer s.signingIn.Unlock()
	if c.Account = s.proven(w, r, true); c.Account == "" {
		return ""
	}
	code := randomID(32)
	s.mu.Lock()
	defer s.mu.Unlock()
	makeRoom(s.appCodes, c.Account)
	c.until = time.Now().Add(codeLasts)
	s.appCodes[hashName(code)] = &c
	return code
}

// appToken trades a code for a session. A code is good for one try, right
// or wrong. One that comes back after it was used is in the hands of two,
// and the session it gave ends (RFC 6749, 4.1.2).
func (s *server) appToken(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code     string `json:"code"`
		Verifier string `json:"verifier"`
	}
	if s.tooOften(w, r) || !readJSON(w, r, &in) {
		return
	}
	// one at a time, to the end: a second use must find the session of
	// the first, and signing out all others must not miss one
	s.signingIn.Lock()
	defer s.signingIn.Unlock()
	s.mu.Lock()
	c := s.appCodes[hashName(in.Code)]
	s.mu.Unlock()
	if c == nil || time.Now().After(c.until) {
		http.Error(w, "unknown code", http.StatusBadRequest)
		return
	}
	if c.used {
		if c.session != "" &&
			!s.deleted(w, "an app's session", c.session) {
			return
		}
		log.Printf("a sign-in code came twice; its session is ended")
		http.Error(w, "unknown code", http.StatusBadRequest)
		return
	}
	c.used = true
	h := sha256.Sum256([]byte(in.Verifier))
	got := base64.RawURLEncoding.EncodeToString(h[:])
	if len(in.Verifier) < 43 || subtle.ConstantTimeCompare(
		[]byte(got), []byte(c.challenge)) != 1 {
		http.Error(w, "unknown code", http.StatusBadRequest)
		return
	}
	token := appTokenStart + randomID(32)
	c.Made = time.Now().UTC()
	file := s.appSessionFile(token)
	if err := writeFile(file, c.appSession); err != nil {
		log.Printf("could not keep an app's session: %v", cause(err))
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	c.session = file
	writeJSON(w, map[string]string{"token": token,
		"account": publicID(c.Account)})
}

// publicID is what an app calls the account: enough to tell one from
// another, and nothing to find the account by.
func publicID(accountID string) string {
	return hashName("app " + accountID)[:24]
}

func (s *server) appSessionFile(token string) string {
	return filepath.Join(s.dir, "appsessions", hashName(token))
}

// bearer is the token the request came with, or "".
func bearer(r *http.Request) string {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return ""
	}
	return token
}

// readAppSession reads the session in file. One that has been idle too long
// is deleted, and is then not there.
func (s *server) readAppSession(file string) (a appSession, used time.Time,
	err error) {
	info, err := os.Stat(file)
	if err != nil {
		return a, used, err
	}
	used = info.ModTime()
	if time.Since(used) > appIdle {
		if err := s.remove(file); err != nil {
			log.Printf("could not delete an old session: %v",
				cause(err))
		}
		return a, used, os.ErrNotExist
	}
	if err := readFile(file, &a); err != nil {
		return a, used, err
	}
	if !idRE.MatchString(a.Account) {
		return a, used, errors.New("a session without an account")
	}
	return a, used, nil
}

// mayProgress is the account whose progress the request may read and
// write: a browser's session, as signedIn has it, or an app's. When there
// is none it answers itself, and gives "".
func (s *server) mayProgress(w http.ResponseWriter, r *http.Request) string {
	token := bearer(r)
	if !strings.HasPrefix(token, appTokenStart) {
		return s.signedIn(w, r)
	}
	file := s.appSessionFile(token)
	a, used, err := s.readAppSession(file)
	if failedRead(w, "an app's session", err) {
		return ""
	}
	if err != nil {
		http.Error(w, "sign in", http.StatusUnauthorized)
		return ""
	}
	if now := time.Now(); now.Sub(used) > time.Hour {
		// it makes no file, so a session ended just now stays ended
		if err := os.Chtimes(file, now, now); isFault(err) {
			log.Printf("could not note a session's use: %v",
				cause(err))
		}
	}
	return a.Account
}

func (s *server) appSignOut(w http.ResponseWriter, r *http.Request) {
	token := bearer(r)
	if strings.HasPrefix(token, appTokenStart) &&
		!s.deleted(w, "an app's session", s.appSessionFile(token)) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
