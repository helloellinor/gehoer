package main

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	saved "gehoer/internal/files"
)

// packedLogs answers GET pakka: the version of packed logs that may be
// sent here (internal/files/packed.go), or 0 for none. It is what turns
// the packing on: a browser asks, and packs only when the answer is a
// version it knows. So no browser packs before this server is out, and
// nobody has to remember an order.
func (s *server) packedLogs(w http.ResponseWriter) {
	version, err := s.packedVersion()
	if err != nil {
		code := http.StatusServiceUnavailable
		http.Error(w, "no answer", code)
		return
	}
	// a page gone away needs no more
	_, _ = io.WriteString(w, version+"\n")
}

// packedVersion is the version that all who read the logs here know.
//
// This server does, but Gehørsanalyse, a program of its own, counts the
// answers. One that does not know packed logs would skip them, and a
// pupil's play be missing. So it is asked too, and must give the same
// version. With none to ask (-analyse) there may be one all the same,
// and the answer is 0.
//
// One that is down now says nothing of what it reads: that is an error,
// and no browser that asks meanwhile packs on that visit.
func (s *server) packedVersion() (string, error) {
	const none = "0"
	if s.analyse == "" {
		return none, nil
	}
	c := http.Client{Timeout: 3 * time.Second}
	res, err := c.Get(s.analyse + "/pakka")
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 100))
	if err != nil {
		return "", err
	}
	if res.StatusCode >= http.StatusInternalServerError {
		return "", errors.New(res.Status)
	}
	if res.StatusCode != http.StatusOK ||
		strings.TrimSpace(string(body)) != saved.PackedVersion {
		return none, nil
	}
	return saved.PackedVersion, nil
}
