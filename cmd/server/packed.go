package main

import (
	"io"
	"net/http"
	"strings"
	"time"

	saved "gehoer/internal/files"
)

// packedLogs answers GET /gehoer-lagring/?pakka: the version of packed
// logs that may be sent here (internal/files/packed.go), or 0 for none.
// It is what turns the packing on: a browser asks on each visit, and packs
// only when the answer is a version it knows. What is packed stays packed,
// so the answer is no until the server is started with -pack: it can read
// packed logs for a while before any browser writes one.
//
// It is asked of the address that has always answered "ok", and not of
// one of its own: a server from before this answers "ok" still, which is
// no version, where a 404 would stand as an error in every console.
func (s *server) packedLogs(w http.ResponseWriter) {
	version := "0"
	if s.mayPack() {
		version = saved.PackedVersion
	}
	// a page gone away needs no more
	_, _ = io.WriteString(w, version+"\n")
}

// mayPack tells whether logs may be packed: it is turned on, and all who
// read them can.
func (s *server) mayPack() bool { return s.pack && s.analysisReadsPacked() }

// analysisReadsPacked asks Gehørsanalyse whether it reads the version that
// this server does. It is a program of its own, and counts the answers:
// one that does not know packed logs would skip them, and a pupil's play
// be missing. With none to ask (-analyse) there may be one all the same,
// and one that is down now says nothing: then no, and a browser that asks
// meanwhile does not pack on that visit.
func (s *server) analysisReadsPacked() bool {
	if s.analyse == "" {
		return false
	}
	c := http.Client{Timeout: 3 * time.Second}
	res, err := c.Get(s.analyse + "/pakka")
	if err != nil {
		return false
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 100))
	return err == nil && res.StatusCode == http.StatusOK &&
		strings.TrimSpace(string(body)) == saved.PackedVersion
}
