package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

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
	if order := s.repairReply(accountID, body); order != "" {
		writeJSON(w, map[string]string{"bot": order}) // repair.go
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
		// a new guest: refused when the guests can't be counted, so
		// the limit holds (fail closed)
		all, err := os.ReadDir(filepath.Join(s.dir, "gjester"))
		if err != nil {
			http.Error(w, "could not count guests",
				http.StatusInternalServerError)
			return
		}
		if len(all) >= maxGuests {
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
