package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

// --- progress ---

func (s *server) progressFile(accountID string) string {
	return filepath.Join(s.dir, "framgang", accountID+".json")
}

func (s *server) getProgress(w http.ResponseWriter, r *http.Request) {
	accountID := s.mayProgress(w, r)
	if accountID == "" {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	http.ServeFile(w, r, s.progressFile(accountID))
}

func (s *server) putProgress(w http.ResponseWriter, r *http.Request) {
	accountID := s.mayProgress(w, r)
	if accountID == "" {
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
	lock := s.saving.of(accountID)
	lock.Lock()
	defer lock.Unlock()
	k, order, ok := s.keepSent(w, r, accountID, body)
	if !ok {
		return
	}
	reply := map[string]any{}
	if k.newer {
		reply["newer"] = true
	}
	if order != "" {
		reply["bot"] = order // repair.go
	}
	if len(reply) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, reply)
}

// keepSent keeps a document that was sent, and gives a teacher's repair
// if there is one. When it can't be kept it answers itself, and ok is
// false. Hold the account's lock.
func (s *server) keepSent(w http.ResponseWriter, r *http.Request,
	accountID string, body []byte) (k kept, order string, ok bool) {
	k, err := s.keepProgress(accountID, s.partName(r), body) // guard.go
	if err != nil {
		log.Printf("could not save progress: %v", cause(err))
		status := http.StatusInternalServerError
		if errors.Is(err, errManyApart) {
			status = http.StatusInsufficientStorage
		}
		http.Error(w, "could not save", status)
		return k, "", false
	}
	if k.newer {
		body = k.content // which the device will now read
	}
	return k, s.repairReply(accountID, body, k.stands), true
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
	lock := s.saving.of(id)
	lock.Lock()
	defer lock.Unlock()
	if err := saveWhole(file, body); err != nil {
		log.Printf("could not save a guest: %v", cause(err))
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
