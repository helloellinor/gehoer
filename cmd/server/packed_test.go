package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	saved "gehoer/internal/files"
)

// Packing is on only when it is turned on (-pack), and Gehørsanalyse
// reads packed logs too. It is
// never an error, and the health check at the same address is as it was.
func TestPackedLogs(t *testing.T) {
	const on, off = true, false
	ours := saved.PackedVersion + "\n"
	for _, c := range []struct {
		name   string
		pack   bool
		status int // of Gehørsanalyse; 0: there is none
		body   string
		says   string
	}{
		{"not turned on", off, 200, ours, "0\n"},
		{"it reads them", on, 200, ours, ours},
		{"it is from before them", on, 404, "404 page not found\n", "0\n"},
		{"it reads another version", on, 200, "99\n", "0\n"},
		{"it is in trouble", on, 502, ours, "0\n"},
		{"there is none", on, 0, "", "0\n"},
	} {
		x := newTester(t)
		x.s.pack = c.pack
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
		x.wantText(c.name, "/gehoer-lagring/?pakka", c.says)
		x.wantText(c.name, "/gehoer-lagring/", "ok\n")
	}

	x := newTester(t)
	x.s.pack = on
	gone := httptest.NewServer(nil)
	gone.Close()
	x.s.analyse = gone.URL
	x.wantText("it is not running", "/gehoer-lagring/?pakka", "0\n")
}

func (x tester) wantText(name, path, says string) {
	x.t.Helper()
	w := x.do("GET", path, "", nil)
	if w.Code != http.StatusOK || w.Body.String() != says {
		x.t.Errorf("%s: %s gives %d %q, want 200 %q",
			name, path, w.Code, w.Body, says)
	}
}
