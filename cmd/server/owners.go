package main

// Whose a code or a browser's session is stands in its file, and the file
// is named by a hash. So to find an account's own, all of them are gone
// through. That is much work when many ask at once, and it was enough to
// stop the server. Now:
//
//   - Whose a file is never changes once it is written, so it is read once
//     and then remembered (owners). The folder is still what tells which
//     files there are.
//   - Only a few go through a folder at once (reader). The rest wait a
//     little, and are then told to come back.
//   - The studio's reader, which asks from the machine itself, has places
//     of its own (isLocal), that nobody from outside can take.

import (
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	readersAtOnce      = 4
	localReadersAtOnce = 2
	mostLocalInHand    = 100
)

// isLocal tells whether the request comes from a program on this machine,
// and not through Funnel. Funnel's come from 127.0.0.1 too, by way of the
// proxy in front, but that always writes X-Forwarded-For, whatever it was
// sent. So a request with the header is from outside, also when the header
// is empty, or says 127.0.0.1.
func isLocal(r *http.Request) bool {
	for name := range r.Header {
		if strings.HasPrefix(name, "X-Forwarded-") {
			return false
		}
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip, err := netip.ParseAddr(host)
	return err == nil && ip.Unmap().IsLoopback()
}

// reader waits for one of the places to go through a folder, and gives
// errFull when none is free in time. Call done afterwards, and before the
// answer is sent.
func (s *server) reader(r *http.Request) (done func(), err error) {
	places := s.readers
	if isLocal(r) {
		places = s.localReaders
	}
	timer := time.NewTimer(s.patience)
	defer timer.Stop()
	select {
	case places <- struct{}{}:
		return sync.OnceFunc(func() { <-places }), nil
	case <-timer.C:
		return nil, errFull
	}
}

// owners remembers whose the files in a folder are.
type owners struct {
	mu sync.Mutex
	of map[string]string // the account, by the file's name
}

// filesOf is the account's files in the folder dir. One that can't be read
// may be anyone's: unread has the errors. err is when the folder can't be
// listed.
func (o *owners) filesOf(dir, accountID string) (own []string,
	unread []error, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	var unknown []string
	o.mu.Lock()
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		owner, known := o.of[e.Name()]
		if !known {
			unknown = append(unknown, e.Name())
		} else if owner == accountID {
			own = append(own, filepath.Join(dir, e.Name()))
		}
	}
	if len(o.of) > 2*len(entries)+1000 {
		o.of = nil // most are deleted; the rest are read anew
	}
	o.mu.Unlock()

	read := map[string]string{}
	for _, name := range unknown {
		path := filepath.Join(dir, name)
		b, err := os.ReadFile(path)
		if isFault(err) {
			unread = append(unread, err)
		}
		// one just being made is empty yet, and is read again
		if err != nil || !idRE.Match(b) {
			continue
		}
		read[name] = string(b)
		if string(b) == accountID {
			own = append(own, path)
		}
	}
	if len(read) > 0 {
		o.mu.Lock()
		if o.of == nil {
			o.of = map[string]string{}
		}
		for name, owner := range read {
			o.of[name] = owner
		}
		o.mu.Unlock()
	}
	return own, unread, nil
}
