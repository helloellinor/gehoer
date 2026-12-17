// Command lagring keeps the progress of Gehør played in a browser, so it
// can be had back after the browser forgot it, or on another machine. It
// runs on heim, reached through Tailscale Funnel at /gehoer-lagring/.
//
// The browser's own storage does the work; this keeps a copy. An account
// is a passkey: the browser makes one for the site, the phone's or the
// computer's keychain keeps it (and moves it to the player's other devices
// itself), and with it the player signs in again anywhere. No names, no
// passwords: the account is a random id, so two can never collide.
//
//	POST /gehoer-lagring/utfordring   a challenge to sign
//	POST /gehoer-lagring/registrer    a new passkey: the account, a session
//	POST /gehoer-lagring/logg-inn     a signed challenge: a session
//	POST /gehoer-lagring/ny-kode      an account with a code, for devices
//	                                  without passkeys: the code, a session
//	POST /gehoer-lagring/kode         the code: a session
//	GET  /gehoer-lagring/konto        the session's account: its passkeys, whether
//	                                  it has a code, when progress was last kept
//	POST /gehoer-lagring/passkey      one more passkey for the session's account
//	POST /gehoer-lagring/byt-kode     a new code for the session's account, in
//	                                  place of any old one: the code
//	POST /gehoer-lagring/logg-ut      the session ends
//	GET  /gehoer-lagring/framgang     the progress (Authorization: Bearer …)
//	PUT  /gehoer-lagring/framgang     keep this progress (JSON, at most 8 MB)
//	PUT  /gehoer-lagring/gjest/<id>   a guest's progress, for Gehørsanalyse: a
//	                                  player without an account sends the same
//	                                  document under a random id of its own
//	POST /gehoer-lagring/funnel       a session's events, anonymous
//	                                  (funnel.go; Gehørsanalyse counts
//	                                  them on its page, «Fråfall»)
//	GET  /gehoer-lagring/             "ok", for Tilstand
//
// Run: lagring -port 8735 -dir ~/gehoer-lagring/data
package main

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	maxSize  = 8 << 20 // the answer log grows; years of play fit
	perMin   = 30      // writes a minute from one address
	pathRoot = "/gehoer-lagring"
)

// The site the passkeys belong to, and the pages that may use them.
var (
	rpID    = "matrix.tail3b07b9.ts.net"
	origins = map[string]bool{"https://matrix.tail3b07b9.ts.net": true}
)

var idRE = regexp.MustCompile(`^[A-Za-z0-9_-]{16,200}$`)

func main() {
	port := flag.String("port", "8735", "port on 127.0.0.1")
	dir := flag.String("dir", "data", "where the accounts and progress are kept")
	analyse := flag.String("analyse", "",
		"where Gehørsanalyse answers, for a class's teacher")
	flag.Parse()
	s, err := newServer(*dir)
	if err != nil {
		log.Fatal(err)
	}
	s.analyse = strings.TrimSuffix(*analyse, "/")
	log.Printf("lagring svarar på 127.0.0.1:%s, lagrar i %s", *port, *dir)
	log.Fatal(http.ListenAndServe("127.0.0.1:"+*port, s))
}

type server struct {
	dir        string
	mu         sync.Mutex
	hits       map[string][]time.Time // writes by address, the last minute
	challenges map[string]time.Time   // challenges handed out, by when they lapse
	// analyse is where Gehørsanalyse answers, for a class's teacher
	// (klasse.go); "": not asked
	analyse string
}

func newServer(dir string) (*server, error) {
	for _, d := range []string{"kontoar", "framgang", "okter", "kodar",
		"gjester", "klassar", "klassekodar", "funnel"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o700); err != nil {
			return nil, err
		}
	}
	return &server{dir: dir, hits: map[string][]time.Time{}, challenges: map[string]time.Time{}}, nil
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	// Funnel may hand the path on with its mount point or without it
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, pathRoot), "/")
	switch {
	case path == "" && r.Method == http.MethodGet:
		io.WriteString(w, "ok\n")
	case path == "utfordring" && r.Method == http.MethodPost:
		s.challenge(w)
	case path == "registrer" && r.Method == http.MethodPost:
		s.register(w, r)
	case path == "logg-inn" && r.Method == http.MethodPost:
		s.signIn(w, r)
	case path == "ny-kode" && r.Method == http.MethodPost:
		s.newCode(w, r)
	case path == "kode" && r.Method == http.MethodPost:
		s.signInCode(w, r)
	case path == "konto" && r.Method == http.MethodGet:
		s.accountInfo(w, r)
	case path == "passkey" && r.Method == http.MethodPost:
		s.addPasskey(w, r)
	case path == "byt-kode" && r.Method == http.MethodPost:
		s.replaceCode(w, r)
	case path == "logg-ut" && r.Method == http.MethodPost:
		s.signOut(w, r)
	case path == "framgang" && r.Method == http.MethodGet:
		s.getProgress(w, r)
	case path == "framgang" && r.Method == http.MethodPut:
		s.putProgress(w, r)
	case strings.HasPrefix(path, "gjest/") && r.Method == http.MethodPut:
		s.putGuest(w, r, strings.TrimPrefix(path, "gjest/"))
	case path == "funnel" && r.Method == http.MethodPost:
		s.putFunnel(w, r)
	case s.classRoutes(w, r, path):
	default:
		http.Error(w, "unknown", http.StatusNotFound)
	}
}

// --- challenges ---

func randomID(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func (s *server) challenge(w http.ResponseWriter) {
	c := randomID(32)
	s.mu.Lock()
	now := time.Now()
	for k, t := range s.challenges {
		if now.After(t) {
			delete(s.challenges, k)
		}
	}
	s.challenges[c] = now.Add(5 * time.Minute)
	s.mu.Unlock()
	writeJSON(w, map[string]string{"utfordring": c})
}

// useChallenge takes a challenge back: true when it was handed out, is
// not too old, and has not been used before.
func (s *server) useChallenge(c string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.challenges[c]
	delete(s.challenges, c)
	return ok && time.Now().Before(t)
}

// clientData checks what the browser says it signed: the kind of act, the
// challenge, and the page it was asked from.
func (s *server) clientData(raw []byte, kind string) error {
	var cd struct {
		Type      string `json:"type"`
		Challenge string `json:"challenge"`
		Origin    string `json:"origin"`
	}
	if json.Unmarshal(raw, &cd) != nil {
		return errors.New("clientData")
	}
	if cd.Type != kind || !origins[cd.Origin] || !s.useChallenge(cd.Challenge) {
		return errors.New("utfordring eller opphav")
	}
	return nil
}

// --- accounts ---

type credential struct {
	ID  string `json:"id"`  // the credential's id, base64url
	Key string `json:"key"` // its public key, SPKI DER, base64url
	Alg int    `json:"alg"` // COSE algorithm: -7 ES256, -8 EdDSA, -257 RS256
}

type account struct {
	Credentials []credential `json:"credentials"`
	Made        time.Time    `json:"made"`
}

func (s *server) accountFile(id string) string {
	return filepath.Join(s.dir, "kontoar", id+".json")
}

func (s *server) register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Account        string `json:"konto"` // the user handle the browser was given, base64url
		ID             string `json:"id"`
		Key            string `json:"key"`
		Alg            int    `json:"alg"`
		ClientDataJSON string `json:"clientDataJSON"`
	}
	if !readJSON(w, r, &in) || !idRE.MatchString(in.Account) || !idRE.MatchString(in.ID) {
		return
	}
	cd, err1 := base64.RawURLEncoding.DecodeString(in.ClientDataJSON)
	key, err2 := base64.RawURLEncoding.DecodeString(in.Key)
	if err1 != nil || err2 != nil || s.clientData(cd, "webauthn.create") != nil {
		http.Error(w, "invalid", http.StatusBadRequest)
		return
	}
	if _, err := x509.ParsePKIXPublicKey(key); err != nil {
		http.Error(w, "unknown key", http.StatusBadRequest)
		return
	}
	file := s.accountFile(in.Account)
	if _, err := os.Stat(file); err == nil {
		http.Error(w, "the account exists", http.StatusConflict)
		return
	}
	acc := account{Credentials: []credential{{in.ID, in.Key, in.Alg}}, Made: time.Now()}
	if writeFile(file, acc) != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	s.startSession(w, in.Account)
}

func (s *server) signIn(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID                string `json:"id"`
		Account           string `json:"konto"` // the user handle in the assertion
		ClientDataJSON    string `json:"clientDataJSON"`
		AuthenticatorData string `json:"authenticatorData"`
		Signature         string `json:"signature"`
	}
	if !readJSON(w, r, &in) || !idRE.MatchString(in.Account) {
		return
	}
	var acc account
	data, err := os.ReadFile(s.accountFile(in.Account))
	if err != nil || json.Unmarshal(data, &acc) != nil {
		http.Error(w, "unknown account", http.StatusNotFound)
		return
	}
	var cred *credential
	for i := range acc.Credentials {
		if acc.Credentials[i].ID == in.ID {
			cred = &acc.Credentials[i]
		}
	}
	cd, e1 := base64.RawURLEncoding.DecodeString(in.ClientDataJSON)
	ad, e2 := base64.RawURLEncoding.DecodeString(in.AuthenticatorData)
	sig, e3 := base64.RawURLEncoding.DecodeString(in.Signature)
	if cred == nil || e1 != nil || e2 != nil || e3 != nil {
		http.Error(w, "invalid", http.StatusBadRequest)
		return
	}
	if err := s.clientData(cd, "webauthn.get"); err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	if err := verifyAssertion(*cred, ad, cd, sig); err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	s.startSession(w, in.Account)
}

// verifyAssertion checks a signature made with the passkey: over the
// authenticator's data and the hash of what the browser signed, for this
// site, with the user present.
func verifyAssertion(c credential, authData, clientData, sig []byte) error {
	if len(authData) < 37 {
		return errors.New("authenticatorData")
	}
	want := sha256.Sum256([]byte(rpID))
	if subtle.ConstantTimeCompare(authData[:32], want[:]) != 1 {
		return errors.New("feil stad")
	}
	if authData[32]&0x01 == 0 {
		return errors.New("ingen var til stades")
	}
	keyDER, err := base64.RawURLEncoding.DecodeString(c.Key)
	if err != nil {
		return err
	}
	pub, err := x509.ParsePKIXPublicKey(keyDER)
	if err != nil {
		return err
	}
	cdHash := sha256.Sum256(clientData)
	signed := append(append([]byte{}, authData...), cdHash[:]...)
	digest := sha256.Sum256(signed)
	switch k := pub.(type) {
	case *ecdsa.PublicKey:
		if ecdsa.VerifyASN1(k, digest[:], sig) {
			return nil
		}
	case *rsa.PublicKey:
		if rsa.VerifyPKCS1v15(k, crypto.SHA256, digest[:], sig) == nil {
			return nil
		}
	case ed25519.PublicKey:
		if ed25519.Verify(k, signed, sig) {
			return nil
		}
	}
	return errors.New("underskrifta stemmer ikkje")
}

// --- codes, for devices without passkeys: sixteen letters and digits in
// four groups, easy to write down; kept as their hash, naming the account ---

const codeAlphabet = "abcdefghjkmnpqrstuvwxyz23456789" // no 0 o 1 l i: not misread

func newCodeText() string {
	b := make([]byte, 16)
	rand.Read(b)
	var out strings.Builder
	for i, c := range b {
		if i > 0 && i%4 == 0 {
			out.WriteByte('-')
		}
		out.WriteByte(codeAlphabet[int(c)%len(codeAlphabet)])
	}
	return out.String()
}

// codeFile is where a code's account is named: by the code's hash, the
// code written as it may be typed (any case, with or without dashes).
func (s *server) codeFile(code string) string {
	code = strings.ToLower(strings.NewReplacer("-", "", " ", "").Replace(code))
	h := sha256.Sum256([]byte(code))
	return filepath.Join(s.dir, "kodar", hex.EncodeToString(h[:]))
}

func (s *server) newCode(w http.ResponseWriter, r *http.Request) {
	if !s.allow(r) {
		http.Error(w, "too many", http.StatusTooManyRequests)
		return
	}
	accountID, code := randomID(18), newCodeText()
	if writeFile(s.accountFile(accountID), account{Made: time.Now()}) != nil ||
		os.WriteFile(s.codeFile(code), []byte(accountID), 0o600) != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	token := s.newSession(accountID)
	if token == "" {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]string{"kode": code, "okt": token})
}

func (s *server) signInCode(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code string `json:"kode"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if !s.allow(r) {
		http.Error(w, "too many", http.StatusTooManyRequests) // guessing is slow
		return
	}
	accountID, err := os.ReadFile(s.codeFile(in.Code))
	if err != nil || !idRE.Match(accountID) {
		http.Error(w, "unknown code", http.StatusNotFound)
		return
	}
	s.startSession(w, string(accountID))
}

// --- sessions: a random token, kept as its hash, naming the account ---

func (s *server) startSession(w http.ResponseWriter, accountID string) {
	token := s.newSession(accountID)
	if token == "" {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]string{"okt": token})
}

func (s *server) newSession(accountID string) string {
	token := randomID(32)
	h := sha256.Sum256([]byte(token))
	if os.WriteFile(filepath.Join(s.dir, "okter", hex.EncodeToString(h[:])), []byte(accountID), 0o600) != nil {
		return ""
	}
	return token
}

// accountOf is the account the request's session belongs to, or "".
func (s *server) accountOf(r *http.Request) string {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		return ""
	}
	h := sha256.Sum256([]byte(token))
	accountID, err := os.ReadFile(filepath.Join(s.dir, "okter", hex.EncodeToString(h[:])))
	if err != nil || !idRE.Match(accountID) {
		return ""
	}
	return string(accountID)
}

// --- the account, seen from a session ---

func (s *server) sessionFile(r *http.Request) string {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	h := sha256.Sum256([]byte(token))
	return filepath.Join(s.dir, "okter", hex.EncodeToString(h[:]))
}

// codesOf is the files naming the account's codes.
func (s *server) codesOf(accountID string) []string {
	var out []string
	files, _ := filepath.Glob(filepath.Join(s.dir, "kodar", "*"))
	for _, f := range files {
		if b, err := os.ReadFile(f); err == nil && string(b) == accountID {
			out = append(out, f)
		}
	}
	return out
}

func (s *server) accountInfo(w http.ResponseWriter, r *http.Request) {
	accountID := s.accountOf(r)
	if accountID == "" {
		http.Error(w, "sign in", http.StatusUnauthorized)
		return
	}
	var acc account
	if data, err := os.ReadFile(s.accountFile(accountID)); err == nil {
		json.Unmarshal(data, &acc)
	}
	info := map[string]any{"konto": accountID, "passkeyar": len(acc.Credentials), "kode": len(s.codesOf(accountID)) > 0}
	if st, err := os.Stat(s.progressFile(accountID)); err == nil {
		info["lagra"] = st.ModTime().UTC().Format(time.RFC3339)
	}
	writeJSON(w, info)
}

func (s *server) addPasskey(w http.ResponseWriter, r *http.Request) {
	accountID := s.accountOf(r)
	if accountID == "" {
		http.Error(w, "sign in", http.StatusUnauthorized)
		return
	}
	var in struct {
		ID             string `json:"id"`
		Key            string `json:"key"`
		Alg            int    `json:"alg"`
		ClientDataJSON string `json:"clientDataJSON"`
	}
	if !readJSON(w, r, &in) || !idRE.MatchString(in.ID) {
		return
	}
	cd, err1 := base64.RawURLEncoding.DecodeString(in.ClientDataJSON)
	key, err2 := base64.RawURLEncoding.DecodeString(in.Key)
	if err1 != nil || err2 != nil || s.clientData(cd, "webauthn.create") != nil {
		http.Error(w, "invalid", http.StatusBadRequest)
		return
	}
	if _, err := x509.ParsePKIXPublicKey(key); err != nil {
		http.Error(w, "unknown key", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var acc account
	data, err := os.ReadFile(s.accountFile(accountID))
	if err != nil || json.Unmarshal(data, &acc) != nil {
		http.Error(w, "unknown account", http.StatusNotFound)
		return
	}
	acc.Credentials = append(acc.Credentials, credential{in.ID, in.Key, in.Alg})
	if writeFile(s.accountFile(accountID), acc) != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) replaceCode(w http.ResponseWriter, r *http.Request) {
	accountID := s.accountOf(r)
	if accountID == "" {
		http.Error(w, "sign in", http.StatusUnauthorized)
		return
	}
	if !s.allow(r) {
		http.Error(w, "too many", http.StatusTooManyRequests)
		return
	}
	old := s.codesOf(accountID)
	code := newCodeText()
	if os.WriteFile(s.codeFile(code), []byte(accountID), 0o600) != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	for _, f := range old {
		os.Remove(f)
	}
	writeJSON(w, map[string]string{"kode": code})
}

func (s *server) signOut(w http.ResponseWriter, r *http.Request) {
	if s.accountOf(r) != "" {
		os.Remove(s.sessionFile(r))
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- progress ---

func (s *server) progressFile(accountID string) string {
	return filepath.Join(s.dir, "framgang", accountID+".json")
}

func (s *server) getProgress(w http.ResponseWriter, r *http.Request) {
	accountID := s.accountOf(r)
	if accountID == "" {
		http.Error(w, "sign in", http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	http.ServeFile(w, r, s.progressFile(accountID))
}

func (s *server) putProgress(w http.ResponseWriter, r *http.Request) {
	accountID := s.accountOf(r)
	if accountID == "" {
		http.Error(w, "sign in", http.StatusUnauthorized)
		return
	}
	if !s.allow(r) {
		http.Error(w, "too many", http.StatusTooManyRequests)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxSize+1))
	if err != nil || len(body) > maxSize || !json.Valid(body) {
		http.Error(w, "invalid", http.StatusBadRequest)
		return
	}
	file := s.progressFile(accountID)
	// written beside it, then put in its place: never half a file
	if os.WriteFile(file+".ny", body, 0o600) != nil || os.Rename(file+".ny", file) != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- guests ---

// A guest is anyone who plays without an account. Anyone may write here,
// so a guest's document is smaller than an account's, and there is room
// for only so many guests: past that, a new id is turned away (the ones
// already kept may still write).
const (
	maxGuestSize = 2 << 20
	maxGuests    = 5000
)

func (s *server) putGuest(w http.ResponseWriter, r *http.Request, id string) {
	if !idRE.MatchString(id) {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if !s.allow(r) {
		http.Error(w, "too many", http.StatusTooManyRequests)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxGuestSize+1))
	if err != nil || len(body) > maxGuestSize || !json.Valid(body) {
		http.Error(w, "invalid", http.StatusBadRequest)
		return
	}
	file := filepath.Join(s.dir, "gjester", id+".json")
	if _, err := os.Stat(file); err != nil {
		if all, _ := os.ReadDir(filepath.Join(s.dir, "gjester")); len(all) >= maxGuests {
			http.Error(w, "full", http.StatusInsufficientStorage)
			return
		}
	}
	if os.WriteFile(file+".ny", body, 0o600) != nil || os.Rename(file+".ny", file) != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// allow counts a write from the address and tells whether it is within
// the limit.
func (s *server) allow(r *http.Request) bool {
	addr := r.Header.Get("X-Forwarded-For")
	if addr == "" {
		addr, _, _ = net.SplitHostPort(r.RemoteAddr)
	}
	addr = strings.TrimSpace(strings.Split(addr, ",")[0])
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	recent := s.hits[addr][:0]
	for _, t := range s.hits[addr] {
		if now.Sub(t) < time.Minute {
			recent = append(recent, t)
		}
	}
	if len(recent) >= perMin {
		s.hits[addr] = recent
		return false
	}
	s.hits[addr] = append(recent, now)
	return true
}

// --- small helpers ---

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(v) != nil {
		http.Error(w, "invalid", http.StatusBadRequest)
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeFile(path string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".ny", data, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".ny", path)
}

// The sign counter (authData[33:37]) is not kept: synced passkeys leave it at 0.
