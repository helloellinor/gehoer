package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// packedScript opens the page, waits till it has the server's answer, and
// prints what the game would be told: null when nothing. It waits for
// the answer and not for a time, as a busy machine may take seconds; the
// 20 s are for a page that never asks.
const packedScript = `
let told;
const answered = new Promise((r) => { told = r; });
const ask = globalThis.fetch;
globalThis.fetch = async (path, init) => {
  const res = await ask(path, init);
  const text = await res.text();
  setTimeout(told); // after what the page does with the text
  return { ok: res.ok, text: async () => text };
};
await import("./account.mjs");
await Promise.race([answered, sleep(20000)]);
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
		after  time.Duration // how long the server takes to answer
	}{
		{"the server reads them", 200, "1\n", &one, 0},
		{"it says so slowly", 200, "1\n", &one, time.Second},
		{"it says no", 200, "0\n", &zero, 0},
		{"a server from before this", 200, "ok\n", nil, 0},
		{"no such server", 404, "1\n", nil, 0},
		{"some other page answers", 200, "<html>1</html>", nil, 0},
	} {
		mux := http.NewServeMux()
		mux.HandleFunc("/gehoer-lagring/{$}", func(
			w http.ResponseWriter, r *http.Request) {
			if !r.URL.Query().Has("pakka") {
				t.Errorf("%s: asked %s", c.name, r.URL)
			}
			time.Sleep(c.after)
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
