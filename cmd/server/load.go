package main

// When much is asked at once. The game never waits for this server, and
// every device sends again what it could not send (web/account.js,
// internal/game/accountsync.go). So the server says at once that it is
// full, and when to come back, rather than let many wait and run out of
// memory for all of them:
//
//	reading   the uploads on their way in take no more than maxReading
//	          together, and maxReadingFrom from one address
//	working   one upload an account, and atOnce in all: to read and
//	          merge one takes far more room than the upload itself
//
//	503  full: try again when Retry-After says
//
// Only uploads are held back so. Whoever signs in or out, or asks for the
// account, never waits for them.

import (
	"errors"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	saved "gehoer/internal/files"
)

const (
	atOnce         = 2
	maxReading     = 128 << 20
	maxReadingFrom = 32 << 20
	// patience is how long an upload waits for its turn. A player's own
	// devices may well send at the same moment
	patience = 3 * time.Second
)

// How long one request may take. An upload of maxSize gets through in
// readTime at 70 kB a second.
const (
	headerTime = 10 * time.Second
	readTime   = 2 * time.Minute
	writeTime  = 5 * time.Minute
	idleTime   = 2 * time.Minute
)

// serverFor is the web server, with an end to how long anyone may keep it
// waiting.
func serverFor(addr string, h http.Handler) *http.Server {
	return &http.Server{Addr: addr, Handler: h,
		ReadHeaderTimeout: headerTime, ReadTimeout: readTime,
		WriteTimeout: writeTime, IdleTimeout: idleTime,
		MaxHeaderBytes: 64 << 10}
}

var errFull = errors.New("too much at once")

// room is what the uploads take while they are read and worked on.
type room struct {
	mu   sync.Mutex
	all  int
	from map[string]int // by address
}

// take adds n bytes from the address, if there is room for them.
func (m *room) take(from string, n int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.all+n > maxReading || m.from[from]+n > maxReadingFrom {
		return false
	}
	if m.from == nil {
		m.from = map[string]int{}
	}
	m.all += n
	m.from[from] += n
	return true
}

func (m *room) give(from string, n int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.all -= n
	if m.from[from] -= n; m.from[from] <= 0 {
		delete(m.from, from)
	}
}

// readUpload reads what r sends, no more than most bytes and one. Call
// done when it is no longer needed, also after an error. The room is
// taken as the bytes come: one who only says that much will come takes
// none.
func (s *server) readUpload(r *http.Request, most int) (body []byte,
	done func(), err error) {
	from, taken := address(r), 0
	done = func() { s.uploads.give(from, taken) }
	in := io.LimitReader(r.Body, int64(most)+1)
	for {
		if len(body) == cap(body) {
			more := max(16<<10, cap(body))
			if !s.uploads.take(from, more) {
				return nil, done, errFull
			}
			taken += more
			body = append(make([]byte, 0, cap(body)+more), body...)
		}
		n, err := in.Read(body[len(body):cap(body)])
		body = body[:len(body)+n]
		if errors.Is(err, io.EOF) {
			return body, done, nil
		}
		if err != nil {
			return nil, done, err
		}
	}
}

// turn waits for the lock of the account, and for one of the places to
// work in. Whoever has them does not write to the net meanwhile: a phone
// that stands still would hold up all the others.
func (s *server) turn(accountID string) (done func(), err error) {
	lock := s.saving.of(accountID)
	until := time.Now().Add(s.patience)
	for !lock.TryLock() {
		if time.Now().After(until) {
			return nil, errFull
		}
		time.Sleep(5 * time.Millisecond)
	}
	timer := time.NewTimer(time.Until(until))
	defer timer.Stop()
	select {
	case s.making <- struct{}{}:
		return func() { <-s.making; lock.Unlock() }, nil
	case <-timer.C:
		lock.Unlock()
		return nil, errFull
	}
}

// full answers that there is too much to do right now. All who are told
// so are not to come back at the same moment.
func full(w http.ResponseWriter) {
	log.Print("FULL: an upload is asked to come back later")
	w.Header().Set("Retry-After", strconv.Itoa(5+rand.IntN(11)))
	http.Error(w, "busy", http.StatusServiceUnavailable)
}

// tooMuchPacked tells whether a document has more than maxSize in it once
// its logs are unpacked. 8 MB can hold hundreds, and the page packs only
// where the server has said yes (packed.go).
func (c sentCopy) tooMuchPacked() bool {
	size, packed := 0, false
	for name, content := range c.document.files {
		if strings.HasSuffix(name, logEnd) && saved.HasPacked(content) {
			packed = true
			// a damaged piece counts as it is
			for line := range saved.LogLines(content) { //nolint:errcheck
				if size += len(line) + 1; size > maxSize {
					return true
				}
			}
			continue
		}
		size += len(content)
	}
	return packed && size > maxSize
}

// hasPacked tells whether any log in the document is packed.
func (c sentCopy) hasPacked() bool {
	for name, content := range c.document.files {
		if strings.HasSuffix(name, logEnd) && saved.HasPacked(content) {
			return true
		}
	}
	return false
}
