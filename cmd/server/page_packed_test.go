package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// packedScript opens the page, waits for the server's answer, and prints
// what the game would be told: null when nothing.
const packedScript = `
await import("./account.mjs");
await sleep(300);
print(globalThis.gehoerPackedLogs ?? null);
`

// The page tells the game that it may pack only when the server has said
// which version it reads. Nothing else turns it on.
func TestPageAsksPackedLogs(t *testing.T) {
	one := 1
	zero := 0
	for _, c := range []struct {
		name   string
		status int
		body   string
		want   *int
	}{
		{"the server reads them", 200, "1\n", &one},
		{"it says no", 200, "0\n", &zero},
		{"a server from before this", 200, "ok\n", nil},
		{"no such server", 404, "1\n", nil},
		{"some other page answers", 200, "<html>1</html>", nil},
	} {
		mux := http.NewServeMux()
		mux.HandleFunc("/gehoer-lagring/{$}", func(
			w http.ResponseWriter, r *http.Request) {
			if !r.URL.Query().Has("pakka") {
				t.Errorf("%s: asked %s", c.name, r.URL)
			}
			w.WriteHeader(c.status)
			_, _ = io.WriteString(w, c.body)
		})
		web := httptest.NewServer(mux)
		got := runPage[*int](t, packedScript, web.URL)
		web.Close()
		if (got == nil) != (c.want == nil) ||
			got != nil && *got != *c.want {
			t.Errorf("%s: the game is told %v", c.name, got)
		}
	}
}
