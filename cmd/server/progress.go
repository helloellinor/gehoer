package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"gehoer/internal/drill"
)

// --- progress ---

func (s *server) progressFile(accountID string) string {
	return filepath.Join(s.dir, "framgang", accountID+".json")
}

func (s *server) getProgress(w http.ResponseWriter, r *http.Request) {
	accountID := s.signedIn(w, r)
	if accountID == "" {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	http.ServeFile(w, r, s.progressFile(accountID))
}

func (s *server) putProgress(w http.ResponseWriter, r *http.Request) {
	accountID := s.signedIn(w, r)
	if accountID == "" {
		return
	}
	if !s.allow(r) {
		http.Error(w, "too many", http.StatusTooManyRequests)
		return
	}
	body, done, err := s.readUpload(r, maxSize)
	defer done()
	if errors.Is(err, errFull) {
		full(w)
		return
	}
	if err != nil || len(body) > maxSize || !json.Valid(body) {
		http.Error(w, "invalid", http.StatusBadRequest)
		return
	}
	reply, err := s.takeUpload(r, accountID, body)
	switch {
	case errors.Is(err, errFull):
		full(w)
	case errors.Is(err, errTooLarge):
		http.Error(w, "too large", http.StatusRequestEntityTooLarge)
	case errors.Is(err, errManyApart):
		log.Printf("could not save progress: %v", err)
		http.Error(w, "could not save", http.StatusInsufficientStorage)
	case err != nil:
		log.Printf("could not save progress: %v", cause(err))
		http.Error(w, "could not save", http.StatusInternalServerError)
	case len(reply) == 0:
		w.WriteHeader(http.StatusNoContent)
	default:
		writeJSON(w, reply)
	}
}

// takeUpload keeps what was sent, and gives what is to be answered. The
// next in turn need not wait until that is sent.
func (s *server) takeUpload(r *http.Request, accountID string,
	body []byte) (map[string]any, error) {
	done, err := s.turn(accountID)
	if err != nil {
		return nil, err
	}
	defer done()
	asked := r.URL.Query()
	k, err := s.keepProgress(accountID, upload{body: body, // guard.go
		sentBy: s.partName(r), onTop: asked.Has(laysOnTop),
		noSettings: asked.Has(drill.WithoutSettings)})
	if err != nil {
		return nil, err
	}
	reply := map[string]any{}
	if k.newer {
		reply["newer"] = true
		body = k.content // which the page will now read
	} else if !k.stands {
		reply["apart"] = true // kept, but beside the account's
	}
	if order := s.repairReply(accountID, body, k.stands); order != "" {
		reply["bot"] = order // repair.go
	}
	return reply, nil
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
	body, done, err := s.readUpload(r, maxGuestSize)
	defer done()
	if errors.Is(err, errFull) {
		full(w)
		return
	}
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
