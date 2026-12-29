package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Only a program on the machine is local. What a request says of itself
// does not make it so.
func TestIsLocal(t *testing.T) {
	for _, c := range []struct {
		name, from string
		header     http.Header
		want       bool
	}{
		{"the reader", "127.0.0.1:5000", nil, true},
		{"the reader, IPv6", "[::1]:5000", nil, true},
		{"the reader, both", "[::ffff:127.0.0.1]:5000", nil, true},
		{"through Funnel", "127.0.0.1:5000",
			http.Header{"X-Forwarded-For": {"192.0.2.1"}}, false},
		{"says that it is local", "127.0.0.1:5000",
			http.Header{"X-Forwarded-For": {"127.0.0.1"}}, false},
		{"says so first", "127.0.0.1:5000", http.Header{
			"X-Forwarded-For": {"127.0.0.1, 192.0.2.1"}}, false},
		{"says nothing", "127.0.0.1:5000",
			http.Header{"X-Forwarded-For": {""}}, false},
		{"only the proxy's others", "127.0.0.1:5000",
			http.Header{"X-Forwarded-Proto": {"https"}}, false},
		{"another machine", "192.0.2.1:5000", nil, false},
		{"no address", "", nil, false},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.from
		if c.header != nil {
			r.Header = c.header
		}
		if got := isLocal(r); got != c.want {
			t.Errorf("%s: local %v", c.name, got)
		}
	}
}

// Nor through a proxy made as the one in front, when the request asks it
// to take the header away.
func TestNobodyIsLocalThroughTheProxy(t *testing.T) {
	var local, came bool
	server := httptest.NewServer(http.HandlerFunc(
		func(_ http.ResponseWriter, r *http.Request) {
			local, came = isLocal(r), true
		}))
	defer server.Close()
	to, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httptest.NewServer(httputil.NewSingleHostReverseProxy(to))
	defer proxy.Close()
	for name, header := range map[string]http.Header{
		"plain":    {},
		"claims":   {"X-Forwarded-For": {"127.0.0.1"}},
		"empty":    {"X-Forwarded-For": {""}},
		"to strip": {"Connection": {"X-Forwarded-For"}},
		"to strip its own": {"X-Forwarded-For": {"127.0.0.1"},
			"Connection": {"close, x-forwarded-for, X-Forwarded-Proto"}},
	} {
		r, err := http.NewRequest("GET", proxy.URL, nil)
		if err != nil {
			t.Fatal(err)
		}
		r.Header = header
		came = false
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if !came || local {
			t.Errorf("%s: came %v, local %v", name, came, local)
		}
	}
}

// When as many as may go through the folders, the next is told to come
// back, soon. The studio's reader has places of its own, and one from
// outside that says 127.0.0.1 has not.
func TestFewReadAtOnce(t *testing.T) {
	x := newTester(t)
	logged(t)
	made := answer[codeAnswer](x,
		x.do("POST", "/gehoer-lagring/ny-kode", "", nil))
	proof := x.proof(made.Code)
	x.s.patience = 20 * time.Millisecond
	for range readersAtOnce {
		x.s.readers <- struct{}{}
	}
	for _, address := range []string{"192.0.2.9", "127.0.0.1"} {
		if c := x.from(address, "GET", "konto",
			made.Session); c != 503 {
			t.Errorf("konto from %s: %d", address, c)
		}
	}
	if c := x.from("", "GET", "konto", made.Session); c != 200 {
		t.Errorf("the reader's konto: %d", c)
	}
	for _, r := range [][3]string{{"GET", "devices"},
		{"POST", "devices/end", `{"id":"x"}`},
		{"POST", "devices/end-others"}} {
		w := x.proving(r[0], r[1], proof, made.Session, r[2])
		if w.Code != 503 || w.Header().Get("Retry-After") == "" {
			t.Errorf("%s: %d, Retry-After %q", r[1], w.Code,
				w.Header().Get("Retry-After"))
		}
	}
	x.wantStatus("byt-kode", x.do("POST", "/gehoer-lagring/byt-kode",
		made.Session, nil), 503)
	// a new sign-in needs none of the places
	x.wantStatus("kode", x.do("POST", "/gehoer-lagring/kode", "",
		map[string]string{"kode": made.Code}), 200)

	for range readersAtOnce {
		<-x.s.readers
	}
	if c := x.from("192.0.2.9", "GET", "konto",
		made.Session); c != 200 {
		t.Errorf("konto afterwards: %d", c)
	}
	if n := len(x.s.readers) + len(x.s.localReaders); n > 0 {
		t.Errorf("%d places are not given back", n)
	}
}

// A file is read once. One that is new, or gone, is seen all the same.
func TestOwners(t *testing.T) {
	dir := t.TempDir()
	const anna, bert = "anna-has-this-account", "bert-has-this-account"
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text),
			0o600); err != nil {
			t.Fatal(err)
		}
	}
	var o owners
	want := func(what, account string, n, unread int) {
		t.Helper()
		own, faults, err := o.filesOf(dir, account)
		if len(own) != n || len(faults) != unread || err != nil {
			t.Errorf("%s: %q, %v, %v", what, own, faults, err)
		}
	}
	for i := range 20 {
		write(fmt.Sprint("b", i), bert)
	}
	write("a1", anna)
	write("making", "") // written in a moment
	want("first", anna, 1, 0)
	want("bert's", bert, 20, 0)

	for i := range 20 {
		if err := os.Chmod(filepath.Join(dir, fmt.Sprint("b", i)),
			0); err != nil {
			t.Fatal(err)
		}
	}
	want("those that are known", anna, 1, 0)
	write("a2", anna)
	write("making", anna)
	want("two more", anna, 3, 0)
	if err := os.Remove(filepath.Join(dir, "a1")); err != nil {
		t.Fatal(err)
	}
	want("one gone", anna, 2, 0)

	// a server that has just started knows none of them
	o = owners{}
	if _, err := os.ReadFile(filepath.Join(dir, "b0")); err != nil {
		want("unread", anna, 2, 20)
	}
	if _, _, err := o.filesOf(dir+"/none", anna); err == nil {
		t.Error("a folder that is not there is listed")
	}
}
