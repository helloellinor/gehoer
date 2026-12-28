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
	return s.within(address(r), perMin)
}

// address is where the request came from.
func address(r *http.Request) string {
	addr := r.Header.Get("X-Forwarded-For")
	if addr == "" {
		addr, _, _ = net.SplitHostPort(r.RemoteAddr)
	}
	return strings.TrimSpace(strings.Split(addr, ",")[0])
}

// within counts one more by who, and tells whether there are at most
// limit of them in the last minute.
func (s *server) within(who string, limit int) bool {
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	recent := s.hits[who][:0]
	for _, t := range s.hits[who] {
		if now.Sub(t) < time.Minute {
			recent = append(recent, t)
		}
	}
	if len(recent) >= limit {
		s.hits[who] = recent
		return false
	}
	s.hits[who] = append(recent, now)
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
	log.Printf("could not delete %s: %v", what, cause(err))
	http.Error(w, "could not delete", http.StatusInternalServerError)
	return false
}

// cause is why a file could not be used, without the file's path.
func cause(err error) error {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return pathErr.Err
	}
	return err
}

// isFault tells an error from reading a file that is there, from none
// and from the file not being there, which is an answer like any other.
func isFault(err error) bool {
	return err != nil && !errors.Is(err, fs.ErrNotExist)
}

// failedRead answers 500, and logs why, when err is a fault. what is
// what was read; as in deleted, the log is never told the path.
func failedRead(w http.ResponseWriter, what string, err error) bool {
	if !isFault(err) {
		return false
	}
	log.Printf("could not read %s: %v", what, cause(err))
	http.Error(w, "could not read", http.StatusInternalServerError)
	return true
}

// readFile reads a JSON file into v.
func readFile(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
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
