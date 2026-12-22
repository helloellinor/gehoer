package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	saved "gehoer/internal/files"
)

// Packing is on only when Gehørsanalyse reads packed logs too.
func TestPackedLogs(t *testing.T) {
	ours := saved.PackedVersion + "\n"
	for _, c := range []struct {
		name   string
		status int // of Gehørsanalyse; 0: there is none
		body   string
		want   int
		says   string
	}{
		{"it reads them", 200, ours, 200, ours},
		{"it is from before them", 404, "404 page not found\n",
			200, "0\n"},
		{"it reads another version", 200, "99\n", 200, "0\n"},
		{"it is in trouble", 502, "", 503, "no answer\n"},
		{"there is none", 0, "", 200, "0\n"},
	} {
		x := newTester(t)
		if c.status != 0 {
			analysis := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path != "/pakka" {
						t.Errorf("asked %s", r.URL.Path)
					}
					w.WriteHeader(c.status)
					_, _ = w.Write([]byte(c.body))
				}))
			defer analysis.Close()
			x.s.analyse = analysis.URL
		}
		w := x.do("GET", "/gehoer-lagring/pakka", "", nil)
		if w.Code != c.want || w.Body.String() != c.says {
			t.Errorf("%s: %d %q, want %d %q", c.name,
				w.Code, w.Body, c.want, c.says)
		}
	}

	// it does not answer at all
	x := newTester(t)
	gone := httptest.NewServer(nil)
	gone.Close()
	x.s.analyse = gone.URL
	w := x.do("GET", "/gehoer-lagring/pakka", "", nil)
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("not running: %d %q", w.Code, w.Body)
	}
}
