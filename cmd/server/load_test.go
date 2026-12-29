package main

import (
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	saved "gehoer/internal/files"
)

// fill takes every place to work in, as large merges would, until the
// function it gives is called.
func (x tester) fill() (empty func()) {
	for range atOnce {
		x.s.making <- struct{}{}
	}
	return sync.OnceFunc(func() {
		for range atOnce {
			<-x.s.making
		}
	})
}

// With all the places taken an upload is told so soon, and when to come
// back; and nothing is lost by it. The routes that the studio's reader
// asks (contract_test.go) wait for nobody.
func TestFullOfUploads(t *testing.T) {
	x := newTester(t)
	logged(t)
	x.s.patience = 50 * time.Millisecond
	session := x.codeAccount()
	mine := played(0, 20, "phone")
	x.keep(session, mine)
	empty := x.fill()
	defer empty()

	waits := map[string]bool{}
	for range 12 {
		w := x.do("PUT", "/gehoer-lagring/framgang", session,
			map[string]any{"filer": played(0, 30, "phone")})
		x.wantStatus("PUT while full", w, 503)
		after := w.Header().Get("Retry-After")
		n, err := strconv.Atoi(after)
		if err != nil || n < 5 || n > 15 {
			t.Errorf("Retry-After %q", after)
		}
		waits[after] = true
	}
	if len(waits) < 3 {
		t.Errorf("all are told to come back at once: %v", waits)
	}
	begun := time.Now()
	if !maps.Equal(x.held(session), mine) {
		t.Error("the progress changed")
	}
	for _, r := range [][2]string{{"GET", "konto"},
		{"POST", "utfordring"}, {"POST", "logg-ut"}} {
		w := x.do(r[0], "/gehoer-lagring/"+r[1], session, nil)
		if w.Code != 200 && w.Code != 204 {
			t.Errorf("%s: %d while full", r[1], w.Code)
		}
	}
	if d := time.Since(begun); d > time.Second {
		t.Errorf("the others waited %v", d)
	}
	empty()
	other := x.codeAccount()
	if got := x.keep(other, mine); got != nil {
		t.Errorf("then answered %v", got)
	}
}

// One account has one place, however much is sent to it at once.
func TestOnePlaceForAnAccount(t *testing.T) {
	x := newTester(t)
	x.s.patience = 50 * time.Millisecond
	done, err := x.s.turn("one")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := x.s.turn("one"); err == nil {
		t.Error("the same account has two places")
	}
	other, err := x.s.turn("another")
	if err != nil {
		t.Fatal("another account has none:", err)
	}
	other()
	done()
	if done, err = x.s.turn("one"); err != nil {
		t.Fatal("the place is not given back:", err)
	}
	done()
}

// halfSent is an upload that stands still when so much of it has come.
type halfSent struct {
	left int
	came chan<- struct{}
	stop <-chan struct{}
}

func (h *halfSent) Read(p []byte) (int, error) {
	if h.left == 0 {
		h.came <- struct{}{}
		<-h.stop
		return 0, io.ErrUnexpectedEOF
	}
	n := min(len(p), h.left)
	h.left -= n
	return n, nil
}

// Uploads that stand still take only so much room, from one address and
// in all, and an ordinary one gets through beside those of one address.
func TestUploadsThatStandStill(t *testing.T) {
	x := newTester(t)
	logged(t)
	came, stop := make(chan struct{}), make(chan struct{})
	var wg sync.WaitGroup
	still := func(address string, n int) {
		r := httptest.NewRequest("PUT", "/", &halfSent{n, came, stop})
		r.Header.Set("X-Forwarded-For", address)
		wg.Go(func() {
			_, done, err := x.s.readUpload(r, maxSize)
			if err != nil && err != errFull && err !=
				io.ErrUnexpectedEOF {
				t.Error(err)
			}
			if err == errFull {
				came <- struct{}{}
			}
			done()
		})
		<-came
	}
	for range 10 {
		still("greedy", 6<<20)
	}
	if n := x.s.uploads.from["greedy"]; n > maxReadingFrom {
		t.Errorf("one address has %d MB", n>>20)
	}
	session := x.codeAccount()
	if got := x.keep(session, played(0, 20, "phone")); got != nil {
		t.Errorf("another is answered %v", got)
	}
	for i := range 40 {
		still(fmt.Sprint("greedy ", i), 6<<20)
	}
	if n := x.s.uploads.all; n > maxReading {
		t.Errorf("%d MB in all", n>>20)
	}
	w := x.do("PUT", "/gehoer-lagring/framgang", session,
		map[string]any{"filer": played(0, 30, "phone")})
	x.wantStatus("PUT with no room", w, 503)
	close(stop)
	wg.Wait()
	if x.s.uploads.all != 0 || len(x.s.uploads.from) != 0 {
		t.Errorf("%d bytes are never given back", x.s.uploads.all)
	}
	x.keep(session, played(0, 30, "phone"))
}

// A little that is packed may hold a great deal. No page packs unless the
// server has said yes, so without -pack it is refused, and nothing kept.
func TestPackedPastTheLimit(t *testing.T) {
	x := newTester(t)
	files := func(n int) map[string]string {
		plain := played(0, 5, "phone")
		plain[answersKey] = saved.PackLines(func(yield func(string) bool) {
			for i := range n {
				if !yield(fmt.Sprintf(`{"time":"2026-12-01T10:00:00Z",`+
					`"shape":7,"chosen":7,"n":%d}`, i)) {
					return
				}
			}
		})
		return plain
	}
	session := x.codeAccount()
	large, small := files(200_000), files(2000)
	if n := len(large[answersKey]); n > maxSize/4 {
		t.Fatalf("%d bytes, that is not a little", n)
	}
	put := func(f map[string]string) *httptest.ResponseRecorder {
		return x.do("PUT", "/gehoer-lagring/framgang", session,
			map[string]any{"filer": f})
	}
	x.wantStatus("the first", put(large), 413)
	x.wantStatus("a small one", put(small), 204)
	x.wantStatus("then", put(large), 204) // it is packed here already
	other := x.codeAccount()
	x.keep(other, played(0, 5, "phone"))
	session = other
	x.wantStatus("on top of a plain one", put(large), 413)
	x.s.pack = true
	x.wantStatus("with -pack", put(large), 204)
}

// A phone that takes no more of the answer does not hold up the account's
// other devices.
func TestAnswersThatStandStill(t *testing.T) {
	x := newTester(t)
	session := x.codeAccount()
	x.keep(session, played(0, 50, "phone"))
	stop := make(chan struct{})
	var wg sync.WaitGroup
	begun := make(chan struct{}, atOnce)
	for range atOnce {
		r := httptest.NewRequest("PUT", "/gehoer-lagring/framgang",
			strings.NewReader(asJSON(t, map[string]any{
				"filer": played(0, 10, "phone")})))
		r.Header.Set("Authorization", "Bearer "+session)
		wg.Go(func() {
			x.s.ServeHTTP(&stuck{httptest.NewRecorder(), begun, stop},
				r)
		})
		<-begun
	}
	x.keep(session, played(0, 60, "phone"))
	close(stop)
	wg.Wait()
}

type stuck struct {
	*httptest.ResponseRecorder
	begun chan<- struct{}
	stop  <-chan struct{}
}

func (s *stuck) Write(p []byte) (int, error) {
	s.begun <- struct{}{}
	<-s.stop
	return s.ResponseRecorder.Write(p)
}

// Nobody keeps the server waiting for ever: not with half a request, and
// not by never asking for more.
func TestTimeLimits(t *testing.T) {
	s := serverFor("127.0.0.1:0", http.NotFoundHandler())
	for _, limit := range []time.Duration{s.ReadHeaderTimeout,
		s.ReadTimeout, s.WriteTimeout, s.IdleTimeout} {
		if limit <= 0 || limit > 10*time.Minute {
			t.Errorf("a limit of %v", limit)
		}
	}
	s.ReadHeaderTimeout = 50 * time.Millisecond
	l, err := net.Listen("tcp", s.Addr)
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = s.Serve(l) }()
	defer s.Close()
	c, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_, _ = c.Write([]byte("PUT / HTTP/1.1\r\nHo"))
	_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := io.ReadAll(c); err != nil {
		t.Errorf("half a request is still waited for: %v", err)
	}
}

// Whoever has IPv6 can take a new address for each request, and is one all
// the same. Someone on another network is another.
func TestAddress(t *testing.T) {
	for in, want := range map[string]string{
		"192.0.2.7":                 "192.0.2.7",
		"192.0.2.7, 127.0.0.1":      "192.0.2.7",
		"::ffff:192.0.2.7":          "192.0.2.7",
		"2001:db8:1:2:3:4:5:6":      "2001:db8:1:2::/64",
		"2001:db8:1:2:ffff:4:5:6":   "2001:db8:1:2::/64",
		"2001:db8:1:3:3:4:5:6":      "2001:db8:1:3::/64",
		"fe80::1%en0":               "fe80::/64",
		"something else altogether": "something else altogether",
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("X-Forwarded-For", in)
		if got := address(r); got != want {
			t.Errorf("%s: %s, not %s", in, got, want)
		}
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "[2001:db8:1:2:3:4:5:6]:50123"
	if got := address(r); got != "2001:db8:1:2::/64" {
		t.Errorf("without the header: %s", got)
	}
}

// from sends an empty request from the address, or, when that is "", from
// the machine itself, as the studio's reader does.
func (x tester) from(address, method, path, session string) int {
	r := httptest.NewRequest(method, "/gehoer-lagring/"+path, nil)
	r.RemoteAddr = "127.0.0.1:50000"
	if address != "" {
		r.Header.Set("X-Forwarded-For", address)
	}
	if session != "" {
		r.Header.Set("Authorization", "Bearer "+session)
	}
	w := httptest.NewRecorder()
	x.s.ServeHTTP(w, r)
	return w.Code
}

// One network can't fill the server with challenges, and it takes nothing
// from the next that signs in.
func TestChallengesHaveALimit(t *testing.T) {
	x := newTester(t)
	for i := range 3 * challengesPerMin {
		c := x.from(fmt.Sprintf("2001:db8:1:2::%x", i+1), "POST",
			"utfordring", "")
		want := 200
		if i >= challengesPerMin {
			want = 429
		}
		if c != want {
			t.Fatalf("number %d: %d", i+1, c)
		}
	}
	if n := len(x.s.challenges); n != challengesPerMin {
		t.Errorf("%d are kept", n)
	}
	if c := x.from("2001:db8:1:3::1", "POST", "utfordring",
		""); c != 200 {
		t.Errorf("the next network: %d", c)
	}
}

// What has lapsed is forgotten, of the addresses and of the challenges.
func TestSweep(t *testing.T) {
	x := newTester(t)
	for i := range 200 {
		x.from(fmt.Sprint("192.0.2.", i), "POST", "utfordring", "")
	}
	x.s.mu.Lock()
	x.s.sweep(time.Now().Add(2 * time.Minute))
	if len(x.s.hits) != 0 || len(x.s.challenges) != 200 {
		t.Errorf("after two minutes: %d addresses, %d challenges",
			len(x.s.hits), len(x.s.challenges))
	}
	x.s.sweep(time.Now().Add(6 * time.Minute))
	if len(x.s.challenges) != 0 {
		t.Errorf("%d old challenges", len(x.s.challenges))
	}
	x.s.mu.Unlock()
}

// All that the studio's reader asks comes from 127.0.0.1, for all who read
// there, so no count of requests may stand in its way.
func TestReaderMeetsNoLimit(t *testing.T) {
	x := newTester(t)
	session := x.codeAccount()
	for range 10 * perMin {
		if c := x.from("", "GET", "konto", session); c != 200 {
			t.Fatalf("konto: %d", c)
		}
		// one that is signed out already is answered the same
		if c := x.from("", "POST", "logg-ut",
			"no-such-session-at-all"); c != 204 {
			t.Fatalf("logg-ut: %d", c)
		}
	}
}

// Requests that stand still are only so many, from one address and in all.
// However full it is, the server says that it runs, for else it is killed,
// and it answers the studio's reader.
func TestRequestsInHand(t *testing.T) {
	x := newTester(t)
	logged(t)
	session := x.codeAccount()
	came, stop := make(chan struct{}), make(chan struct{})
	var wg sync.WaitGroup
	still := func(address string) {
		r := httptest.NewRequest("POST", "/gehoer-lagring/logg-inn",
			&halfSent{0, came, stop})
		r.Header.Set("X-Forwarded-For", address)
		done := make(chan struct{})
		wg.Go(func() {
			x.s.ServeHTTP(httptest.NewRecorder(), r)
			close(done)
		})
		select {
		case <-came:
		case <-done:
		}
	}
	for range mostInHandFrom + 20 {
		still("192.0.2.1")
	}
	if n := x.s.inHand.from["192.0.2.1"]; n != mostInHandFrom {
		t.Errorf("one address has %d", n)
	}
	if c := x.from("192.0.2.2", "POST", "utfordring", ""); c != 200 {
		t.Errorf("another address: %d", c)
	}
	for i := range mostInHand + 50 {
		still(fmt.Sprintf("192.0.3.%d", i%200))
	}
	if n := x.s.inHand.all; n != mostInHand {
		t.Errorf("%d in all", n)
	}
	if c := x.from("192.0.2.2", "POST", "utfordring", ""); c != 503 {
		t.Errorf("one more: %d", c)
	}
	for _, address := range []string{"192.0.2.2", "127.0.0.1"} {
		if c := x.from(address, "GET", "konto", session); c != 503 {
			t.Errorf("konto from outside, as %s: %d", address, c)
		}
	}
	empty := x.fill()
	begun := time.Now()
	for _, r := range [][2]string{{"GET", ""}, {"GET", "konto"},
		{"POST", "logg-ut"}} {
		c := x.from("", r[0], r[1], session)
		if c != 200 && c != 204 {
			t.Errorf("%s /%s: %d while full", r[0], r[1], c)
		}
	}
	if d := time.Since(begun); d > time.Second {
		t.Errorf("they waited %v", d)
	}
	empty()
	close(stop)
	wg.Wait()
	if x.s.inHand.all != 0 || len(x.s.inHand.from) != 0 ||
		x.s.localInHand.all != 0 {
		t.Error("the places are not given back")
	}
}

// Teachers who look at their classes read one pupil's progress at a time.
func TestOneLooksAtATime(t *testing.T) {
	x := newTester(t)
	var now, most atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			err := x.s.lookAt(func() error {
				most.Store(max(most.Load(), now.Add(1)))
				time.Sleep(time.Millisecond)
				now.Add(-1)
				return nil
			})
			if err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if most.Load() != 1 {
		t.Errorf("%d at once", most.Load())
	}
	x.s.patience = 5 * time.Millisecond
	x.s.looking <- struct{}{}
	if err := x.s.lookAt(func() error { return nil }); err != errFull {
		t.Errorf("with one that never ends: %v", err)
	}
}

// A player with a phone, a tablet and a laptop meets no limit, also when
// all three send at the same moment, round after round.
func TestThreeDevicesMeetNoLimit(t *testing.T) {
	x, first := newMerger(t)
	sessions := []string{first, x.oneMore(first), x.oneMore(first)}
	codes := make([]int, 24)
	var wg sync.WaitGroup
	for i := range codes {
		who := i % 3
		wg.Go(func() {
			codes[i] = x.putFrom("home", "framgang", sessions[who],
				asJSON(t, map[string]any{"filer": played(0,
					2000+i, fmt.Sprint("device ", who))}))
		})
		if who == 2 {
			wg.Wait()
		}
	}
	if slices.ContainsFunc(codes, func(c int) bool {
		return c != 200 && c != 204
	}) {
		t.Errorf("answered %v", codes)
	}
}
