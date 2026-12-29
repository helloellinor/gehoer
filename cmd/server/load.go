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
//	looking   one pupil's progress at once, for the teachers' pages
//	in hand   mostInHand requests are answered at once, and
//	          mostInHandFrom from one address: one that sends slowly
//	          takes some room too. The programs on the machine itself
//	          have mostLocalInHand of their own
//	readers   readersAtOnce go through the codes or the sessions, and
//	          localReadersAtOnce of the machine's own (owners.go)
//
//	503  full: try again when Retry-After says
//
// Whoever signs in or out, or asks for the account, never waits for an
// upload. And two are answered however full it is (alwaysAnswered).

import (
	"errors"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	saved "gehoer/internal/files"
)

const (
	atOnce         = 2
	maxReading     = 128 << 20
	maxReadingFrom = 32 << 20
	// patience is how long an upload waits for its turn. A player's own
	// devices may well send at the same moment
	patience       = 3 * time.Second
	mostInHand     = 1000
	mostInHandFrom = 100
)

// alwaysAnswered are the requests that take next to nothing, and that
// others go by: the one that tells whether the server runs (where it runs,
// it is killed and started again if that takes 8 s), and the one that ends
// a session, which the studio's reader asks too.
func alwaysAnswered(method, path string) bool {
	switch method + " " + path {
	case "GET ", "POST logg-ut":
		return true
	}
	return false
}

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

// room is so much of something, and how much of it is taken: the bytes of
// the uploads while they are read and worked on, or the requests in hand.
type room struct {
	most, mostFrom int // in all, and from one address
	mu             sync.Mutex
	all            int
	from           map[string]int // by address
}

func newRoom(most, mostFrom int) *room {
	return &room{most: most, mostFrom: mostFrom, from: map[string]int{}}
}

// take adds n from the address, if there is room for them.
func (m *room) take(from string, n int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.all+n > m.most || m.from[from]+n > m.mostFrom {
		return false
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

// lookAt calls f when nobody else looks at a pupil's progress.
func (s *server) lookAt(f func() error) error {
	timer := time.NewTimer(4 * s.patience)
	defer timer.Stop()
	select {
	case s.looking <- struct{}{}:
		defer func() { <-s.looking }()
		return f()
	case <-timer.C:
		return errFull
	}
}

// toldFull is when the log was last told, in seconds: a line for each who
// is turned away would fill the disk.
var toldFull atomic.Int64

// full answers that there is too much to do right now. All who are told
// so are not to come back at the same moment.
func full(w http.ResponseWriter) {
	now, last := time.Now().Unix(), toldFull.Load()
	if now-last >= 60 && toldFull.CompareAndSwap(last, now) {
		log.Print("FULL: some are asked to come back later")
	}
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
