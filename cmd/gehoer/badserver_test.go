//go:build !tinyweb

package main

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gehoer/internal/drill"
)

// The ways a server can fail, by what it does with a question.
var failures = map[string]func(w http.ResponseWriter, r *http.Request){
	"never answers": func(_ http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		<-r.Context().Done() // the app has given up
	},
	"never ends": func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		for r.Context().Err() == nil {
			_, _ = io.WriteString(w, " ")
			w.(http.Flusher).Flush()
			time.Sleep(5 * time.Millisecond)
		}
	},
	"goes away": func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	},
	"sends half": func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "100")
		_, _ = io.WriteString(w, `{"newer":true,"docum`)
	},
	"sends rubbish": func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "<html>Welcome to the café")
	},
	"413": answering(413), "429": answering(429), "500": answering(500),
	"502": answering(502), "503": answering(503),
}

func answering(status int) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "no", status)
	}
}

// However the server fails, at the first question or at the second, the
// exchange ends in its own time with an error, and nobody is signed out by
// it. As soon as the server is well again, it goes through.
func TestServerFails(t *testing.T) {
	was := progressClient.Timeout
	progressClient.Timeout = 250 * time.Millisecond
	t.Cleanup(func() { progressClient.Timeout = was })
	document := []byte(`{"versjon":1,"filer":{}}`)

	for name, fail := range failures {
		for _, at := range []string{"/progress/marks", "/progress/added"} {
			t.Run(name+at, func(t *testing.T) {
				ill := true
				server := httptest.NewUnstartedServer(http.HandlerFunc(
					func(w http.ResponseWriter, r *http.Request) {
						switch {
						case ill && r.URL.Path == at:
							fail(w, r)
						case r.Method == http.MethodGet:
							_, _ = io.WriteString(w, `{}`)
						default:
							w.WriteHeader(204)
						}
					}))
				server.Start()
				defer server.Close()
				a := &serverAccount{id: "anna", base: server.URL + "/",
					token: func() (string, error) { return "key", nil }}

				begun := time.Now()
				reply, err := a.Exchange(document)
				if err == nil || reply.Newer != nil {
					t.Errorf("answered %+v, %v", reply, err)
				}
				if errors.Is(err, drill.ErrSignedOut) {
					t.Error("the player is signed out by it")
				}
				if err != nil && strings.Contains(err.Error(),
					"127.0.0.1") {
					t.Errorf("the log is told where: %v", err)
				}
				if d := time.Since(begun); d > 5*time.Second {
					t.Errorf("it took %v", d)
				}
				// no question is under way by now
				ill = false
				if _, err := a.Exchange(document); err != nil {
					t.Errorf("well again: %v", err)
				}
			})
		}
	}
}

// Every question the app asks has an end.
func TestQuestionsHaveAnEnd(t *testing.T) {
	for _, c := range []*http.Client{progressClient, signInClient} {
		if c.Timeout <= 0 || c.Timeout > 2*time.Minute {
			t.Errorf("a limit of %v", c.Timeout)
		}
	}
}
