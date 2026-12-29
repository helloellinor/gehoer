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
	case err != nil:
		refuse(w, err)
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
	k, order, err := s.keepSent(accountID, upload{body: body,
		sentBy: s.partName(r), onTop: asked.Has(laysOnTop),
		noSettings: asked.Has(drill.WithoutSettings)})
	if err != nil {
		return nil, err
	}
	reply := map[string]any{}
	if k.newer {
		reply["newer"] = true
	} else if !k.stands {
		reply["apart"] = true // kept, but beside the account's
	}
	if order != "" {
		reply["bot"] = order // repair.go
	}
	return reply, nil
}

// keepSent keeps a document that was sent, and gives a teacher's repair
// if there is one. Call it in turn (load.go).
func (s *server) keepSent(accountID string, up upload) (k kept,
	order string, err error) {
	if tooManyEntries(up.body) {
		return k, "", errTooLarge
	}
	k, err = s.keepProgress(accountID, up) // guard.go
	if err != nil {
		if !errors.Is(err, errManyApart) && !errors.Is(err, errTooLarge) {
			err = fault{err}
		}
		return k, "", err
	}
	body := up.body
	if k.newer {
		body = k.content // which the device will now read
	}
	return k, s.repairReply(accountID, body, k.stands), nil
}

// fault is one of the server's own, and not of what was sent.
type fault struct{ error }

func (f fault) Unwrap() error { return f.error }

// refuse tells the device why what it sent is not kept.
func refuse(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errFull):
		full(w)
	case errors.Is(err, drill.ErrOtherBeginning):
		http.Error(w, "other beginning", http.StatusConflict)
	case errors.Is(err, errTooLarge):
		http.Error(w, "too large", http.StatusRequestEntityTooLarge)
	case errors.Is(err, errManyApart):
		log.Printf("could not save progress: %v", err)
		http.Error(w, "could not save", http.StatusInsufficientStorage)
	case errors.As(err, new(fault)):
		log.Printf("could not save progress: %v", cause(err))
		http.Error(w, "could not save", http.StatusInternalServerError)
	default:
		http.Error(w, "invalid", http.StatusBadRequest)
	}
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
