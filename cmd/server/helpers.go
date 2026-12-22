package main

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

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
	// the status is sent; a client gone away needs nothing more
	_ = json.NewEncoder(w).Encode(v)
}

// deleted deletes the file at path and tells whether it is gone; one
// that was not there is. If it could not be deleted it answers 500
// itself. The log is told what was to be deleted and why it was not, and
// never the path: its name tells of a session or a code.
func (s *server) deleted(w http.ResponseWriter, what, path string) bool {
	err := s.remove(path)
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		return true
	}
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		err = pathErr.Err // the cause alone, without the path
	}
	log.Printf("could not delete %s: %v", what, err)
	http.Error(w, "could not delete", http.StatusInternalServerError)
	return false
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
