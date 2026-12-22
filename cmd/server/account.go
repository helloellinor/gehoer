package main

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// --- the account, seen from a session ---

func (s *server) sessionFile(r *http.Request) string {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	h := sha256.Sum256([]byte(token))
	return filepath.Join(s.dir, "okter", hex.EncodeToString(h[:]))
}

// codesOf is the files naming the account's codes. A code that can't be
// read may be anyone's: unread is why, for the last such one. err is
// when the codes can't be listed at all.
func (s *server) codesOf(accountID string) (out []string,
	unread, err error) {
	dir := filepath.Join(s.dir, "kodar")
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	for _, f := range files {
		if f.IsDir() {
			continue // no code
		}
		path := filepath.Join(dir, f.Name())
		b, err := os.ReadFile(path)
		if isFault(err) {
			unread = err
		} else if err == nil && string(b) == accountID {
			out = append(out, path)
		}
	}
	return out, unread, nil
}

func (s *server) accountInfo(w http.ResponseWriter, r *http.Request) {
	accountID := s.signedIn(w, r)
	if accountID == "" {
		return
	}
	var acc account
	err := readFile(s.accountFile(accountID), &acc)
	if failedRead(w, "an account", err) {
		return
	}
	codes, unread, err := s.codesOf(accountID)
	if failedRead(w, "the codes", err) {
		return
	}
	if unread != nil {
		// most likely another's: one bad file must not shut every
		// account out
		log.Printf("a code left out of konto: %v", cause(unread))
	}
	info := map[string]any{"konto": accountID,
		"passkeyar": len(acc.Credentials), "kode": len(codes) > 0}
	st, err := os.Stat(s.progressFile(accountID))
	if failedRead(w, "when progress was kept", err) {
		return
	}
	if err == nil {
		info["lagra"] = st.ModTime().UTC().Format(time.RFC3339)
	}
	writeJSON(w, info)
}

func (s *server) addPasskey(w http.ResponseWriter, r *http.Request) {
	accountID := s.signedIn(w, r)
	if accountID == "" {
		return
	}
	var in struct {
		ID             string `json:"id"`
		Key            string `json:"key"`
		Alg            int    `json:"alg"`
		ClientDataJSON string `json:"clientDataJSON"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if !idRE.MatchString(in.ID) {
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
	s.mu.Lock()
	defer s.mu.Unlock()
	var acc account
	err := readFile(s.accountFile(accountID), &acc)
	if failedRead(w, "an account", err) {
		return
	}
	if err != nil {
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
	accountID := s.signedIn(w, r)
	if accountID == "" {
		return
	}
	if !s.allow(r) {
		http.Error(w, "too many", http.StatusTooManyRequests)
		return
	}
	// a new code says that the old ones are gone. With a code that can't
	// be read that is not known, whoever it belongs to, so none is made
	// and the old ones stay
	old, unread, err := s.codesOf(accountID)
	if failedRead(w, "the codes", err) ||
		failedRead(w, "a code", unread) {
		return
	}
	code := newCodeText()
	if os.WriteFile(s.codeFile(code), []byte(accountID), 0o600) != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	for _, f := range old {
		if !s.deleted(w, "an old code", f) {
			// the old code still works, and the new one is told to
			// nobody; if it stays, the next new code takes it away
			_ = s.remove(s.codeFile(code))
			return
		}
	}
	writeJSON(w, map[string]string{"kode": code})
}

func (s *server) signOut(w http.ResponseWriter, r *http.Request) {
	// not signedIn: a session it can't read just now may be good later
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if ok && token != "" &&
		!s.deleted(w, "a session", s.sessionFile(r)) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
