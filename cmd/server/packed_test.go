package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	saved "gehoer/internal/files"
)

// Packing is on only when Gehørsanalyse reads packed logs too. It is
// never an error, and the health check at the same address is as it was.
func TestPackedLogs(t *testing.T) {
	ours := saved.PackedVersion + "\n"
	for _, c := range []struct {
		name   string
		status int // of Gehørsanalyse; 0: there is none
		body   string
		says   string
	}{
		{"it reads them", 200, ours, ours},
		{"it is from before them", 404, "404 page not found\n", "0\n"},
		{"it reads another version", 200, "99\n", "0\n"},
		{"it is in trouble", 502, ours, "0\n"},
		{"there is none", 0, "", "0\n"},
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
		x.wantText(c.name, "/gehoer-lagring/?pakka", c.says)
		x.wantText(c.name, "/gehoer-lagring/", "ok\n")
	}

	x := newTester(t)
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
