package main

// The funnel: where players stop (Sak 240). The web build sends small
// events for each session (web/wasm/funnel.js): the load started and
// was done, the sound started, a screen was opened, an answer was
// given, the frames a second. A session is a random id kept in the
// page's memory only, never stored on the device.
//
// The events go into funnel/<date>.jsonl, one line each, with the
// server's time. Gehørsanalyse reads them for its section «Fråfall»;
// whether a player comes back it reads from the answer logs.

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	maxFunnelBody   = 32 << 10 // one batch of events
	maxFunnelEvents = 100
)

var (
	sessionRE = regexp.MustCompile(`^[A-Za-z0-9_-]{8,40}$`)
	eventRE   = regexp.MustCompile(`^[a-z_]{1,20}(:[a-z_]{1,20})?$`)
	buildRE   = regexp.MustCompile(`^[A-Za-z0-9._-]{0,40}$`)
)

// funnelBatch is what the page sends: a session's events since the
// last batch.
type funnelBatch struct {
	Session string `json:"s"`
	Build   string `json:"b"`
	Kind    string `json:"k"` // "finger" or "mus"
	Events  []struct {
		Event string `json:"e"`
		Value int    `json:"v"`
		Ms    int    `json:"ms"` // since the page began to load
	} `json:"ev"`
}

// funnelLine is one event as kept, with the server's time.
type funnelLine struct {
	Time    time.Time `json:"t"`
	Session string    `json:"s"`
	Build   string    `json:"b,omitempty"`
	Kind    string    `json:"k,omitempty"`
	Event   string    `json:"e"`
	Value   int       `json:"v"`
	Ms      int       `json:"ms"`
}

func (s *server) putFunnel(w http.ResponseWriter, r *http.Request) {
	if !s.allow(r) {
		http.Error(w, "too many", http.StatusTooManyRequests)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxFunnelBody+1))
	var b funnelBatch
	if err != nil || len(body) > maxFunnelBody ||
		json.Unmarshal(body, &b) != nil ||
		!sessionRE.MatchString(b.Session) ||
		!buildRE.MatchString(b.Build) ||
		(b.Kind != "finger" && b.Kind != "mus") ||
		len(b.Events) > maxFunnelEvents {
		http.Error(w, "invalid", http.StatusBadRequest)
		return
	}
	now := time.Now().UTC()
	var out strings.Builder
	badNames := 0
	for _, e := range b.Events {
		if !eventRE.MatchString(e.Event) {
			badNames++
			continue
		}
		line, err := json.Marshal(funnelLine{now, b.Session, b.Build,
			b.Kind, e.Event, e.Value, e.Ms})
		if err != nil {
			continue // not with these fields; left out if ever
		}
		out.Write(line)
		out.WriteByte('\n')
	}
	if badNames > 0 {
		log.Printf("funnel: %d events left out, badly named", badNames)
	}
	name := now.Format("2006-01-02") + ".jsonl"
	file := filepath.Join(s.dir, "funnel", name)
	s.mu.Lock()
	defer s.mu.Unlock()
	flags := os.O_APPEND | os.O_CREATE | os.O_WRONLY
	f, err := os.OpenFile(file, flags, 0o600)
	if err != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	defer func() {
		if err := f.Close(); err != nil {
			log.Printf("funnel: could not close the file: %v",
				cause(err))
		}
	}()
	if _, err := io.WriteString(f, out.String()); err != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
