package main

import (
	"encoding/json"
	"io"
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
