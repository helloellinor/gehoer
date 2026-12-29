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
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// --- challenges ---

func randomID(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// challengesPerMin is how many challenges one address may have. Each is
// kept until it lapses, and a class signs in from one address.
const challengesPerMin = 120

func (s *server) challenge(w http.ResponseWriter, r *http.Request) {
	if !s.within("challenge "+address(r), challengesPerMin) {
		http.Error(w, "too many", http.StatusTooManyRequests)
		return
	}
	c := randomID(32)
	s.mu.Lock()
	s.challenges[c] = time.Now().Add(5 * time.Minute)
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
	if cd.Type != kind || cd.Origin != s.origin ||
		!s.useChallenge(cd.Challenge) {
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
		// the user handle the browser was given, base64url
		Account        string `json:"konto"`
		ID             string `json:"id"`
		Key            string `json:"key"`
		Alg            int    `json:"alg"`
		ClientDataJSON string `json:"clientDataJSON"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if !idRE.MatchString(in.Account) || !idRE.MatchString(in.ID) {
		http.Error(w, "invalid", http.StatusBadRequest)
		return
	}
	cd, err1 := base64.RawURLEncoding.DecodeString(in.ClientDataJSON)
	key, err2 := base64.RawURLEncoding.DecodeString(in.Key)
	if err1 != nil || err2 != nil ||
		s.clientData(cd, "webauthn.create") != nil {
		http.Error(w, "invalid", http.StatusBadRequest)
		return
	}
	if _, err := x509.ParsePKIXPublicKey(key); err != nil {
		http.Error(w, "unknown key", http.StatusBadRequest)
		return
	}
	file := s.accountFile(in.Account)
	_, err := os.Stat(file)
	if err == nil {
		http.Error(w, "the account exists", http.StatusConflict)
		return
	}
	if failedRead(w, "whether an account exists", err) {
		return // it may exist: it must not be written over
	}
	acc := account{
		Credentials: []credential{{in.ID, in.Key, in.Alg}},
		Made:        time.Now(),
	}
	if writeFile(file, acc) != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	s.startSession(w, in.Account)
}

// assertion is a challenge signed with a passkey, as the page sends it.
type assertion struct {
	ID string `json:"id"`
	// the user handle in the assertion
	Account           string `json:"konto"`
	ClientDataJSON    string `json:"clientDataJSON"`
	AuthenticatorData string `json:"authenticatorData"`
	Signature         string `json:"signature"`
}

func (s *server) signIn(w http.ResponseWriter, r *http.Request) {
	var in assertion
	if !readJSON(w, r, &in) {
		return
	}
	if accountID := s.accountByPasskey(w, in); accountID != "" {
		s.startSession(w, accountID)
	}
}

// accountByPasskey is the account in signed for. When the signature is not
// good it answers itself, and gives "".
func (s *server) accountByPasskey(w http.ResponseWriter,
	in assertion) string {
	if !idRE.MatchString(in.Account) {
		http.Error(w, "invalid", http.StatusBadRequest)
		return ""
	}
	var acc account
	err := readFile(s.accountFile(in.Account), &acc)
	if failedRead(w, "an account", err) {
		return ""
	}
	if err != nil {
		http.Error(w, "unknown account", http.StatusNotFound)
		return ""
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
		return ""
	}
	if err := s.clientData(cd, "webauthn.get"); err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return ""
	}
	if err := verifyAssertion(s.rpID, *cred, ad, cd, sig); err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return ""
	}
	return in.Account
}

// verifyAssertion checks a signature made with the passkey: over the
// authenticator's data and the hash of what the browser signed, for the
// site rpID, with the user present.
func verifyAssertion(rpID string, c credential, authData, clientData,
	sig []byte) error {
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

// The sign counter (authData[33:37]) is not kept: synced passkeys leave
// it at 0.

// --- codes, for devices without passkeys: sixteen letters and digits in
// four groups, easy to write down; kept as their hash, naming the account ---

// no 0 o 1 l i: not misread
const codeAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"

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
	if !s.allow(r) { // guessing is slow
		http.Error(w, "too many", http.StatusTooManyRequests)
		return
	}
	if accountID := s.accountByCode(w, in.Code); accountID != "" {
		s.startSession(w, accountID)
	}
}

// accountByCode is the account with the code. When there is none it
// answers itself, and gives "".
func (s *server) accountByCode(w http.ResponseWriter, code string) string {
	accountID, err := os.ReadFile(s.codeFile(code))
	if failedRead(w, "a code", err) {
		return ""
	}
	if err != nil || !idRE.Match(accountID) {
		http.Error(w, "unknown code", http.StatusNotFound)
		return ""
	}
	return string(accountID)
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
	file := filepath.Join(s.dir, "okter", hex.EncodeToString(h[:]))
	if os.WriteFile(file, []byte(accountID), 0o600) != nil {
		return ""
	}
	return token
}

// signedIn is the account the request's session belongs to. When there is
// none it answers itself and gives "": 401 without a good session, and
// 500 when the session is there but can't be read, for it may be good.
func (s *server) signedIn(w http.ResponseWriter, r *http.Request) string {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if ok && token != "" {
		accountID, err := os.ReadFile(s.sessionFile(r))
		if failedRead(w, "a session", err) {
			return ""
		}
		if err == nil && idRE.Match(accountID) {
			return string(accountID)
		}
	}
	http.Error(w, "sign in", http.StatusUnauthorized)
	return ""
}
