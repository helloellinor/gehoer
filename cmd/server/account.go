package main

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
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
		if json.Unmarshal(data, &acc) != nil {
			http.Error(w, "could not read account",
				http.StatusInternalServerError)
			return
		}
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
	if !readJSON(w, r, &in) {
		return
	}
	if !idRE.MatchString(in.ID) {
		http.Error(w, "invalid", http.StatusBadRequest)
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
	// not accountOf: a session it can't read just now may be good later
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if ok && token != "" &&
		!s.deleted(w, "a session", s.sessionFile(r)) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
