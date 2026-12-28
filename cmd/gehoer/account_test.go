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

// A server that answers as cmd/server does, and one that does not.
func TestServerAccount(t *testing.T) {
	const key = "a-made-up-key"
	status, answer, wait := 204, "", ""
	var asked []string
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if strings.HasPrefix(r.URL.Path, "/progress/") {
			http.NotFound(w, r) // it is from before them
			return
		}
		asked = append(asked, r.Method+" "+r.URL.Path+" "+string(body))
		if r.Header.Get("Authorization") != "Bearer "+key {
			t.Error("asked without the key")
		}
		if strings.Contains(r.URL.String(), key) {
			t.Error("the key is in the address")
		}
		if r.Method == http.MethodGet {
			_, _ = io.WriteString(w, "the account's")
			return
		}
		if !r.URL.Query().Has(drill.WithoutSettings) {
			t.Error("it does not say that settings are left out")
		}
		w.Header().Set("Location", "https://elsewhere.invalid/")
		if wait != "" {
			w.Header().Set("Retry-After", wait)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, answer)
	}))
	a := &serverAccount{id: "anna", device: "mac", base: server.URL + "/",
		token: func() (string, error) { return key, nil }}

	for _, c := range []struct {
		status        int
		answer        string
		newer, repair string
		fails         bool
	}{
		{204, "", "", "", false},
		{200, `{"newer":true}`, "the account's", "", false},
		{200, `{"bot":"2026-12-01"}`, "", "2026-12-01", false},
		{200, `{"apart":true}`, "", "", true},
		{200, `<html>`, "", "", true},
		{302, "", "", "", true},
		{401, "", "", "", true},
		{429, "", "", "", true},
		{500, "", "", "", true},
	} {
		status, answer = c.status, c.answer
		r, err := a.Exchange([]byte("mine"))
		if string(r.Newer) != c.newer || r.Repair != c.repair ||
			(err != nil) != c.fails {
			t.Errorf("%d %s: %+v, %v", c.status, c.answer, r, err)
		}
		if errors.Is(err, drill.ErrSignedOut) != (c.status == 401) {
			t.Errorf("%d: signed out? %v", c.status, err)
		}
	}
	if asked[0] != "PUT /framgang mine" ||
		asked[2] != "GET /framgang " {
		t.Errorf("asked %q", asked)
	}

	for after, want := range map[string]time.Duration{"7": 7 * time.Second,
		"": 0, "rubbish": 0, "-5": 0, "99999999999": 24 * time.Hour,
		"Mon, 01 Jan 2024 00:00:00 GMT": 0} {
		status, wait = 503, after
		var busy *drill.BusyError
		_, err := a.Exchange(nil)
		if !errors.As(err, &busy) || busy.For != want {
			t.Errorf("Retry-After %q: %v", after, err)
		}
	}

	server.Close()
	_, err := a.Exchange(nil)
	if err == nil || strings.Contains(err.Error(), "127.0.0.1") {
		t.Errorf("no net: %v", err)
	}
	a.base = "http://example.invalid/"
	if _, err := a.Exchange(nil); !errors.Is(err, errNotSecure) {
		t.Errorf("sent the key in the open: %v", err)
	}
}
