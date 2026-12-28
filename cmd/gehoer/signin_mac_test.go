//go:build darwin && !android && !tinyweb

package main

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"
)

// The port the browser comes back to takes the one that was asked for, and
// is then closed.
func TestAwaited(t *testing.T) {
	forward := make(chan bool, 1)
	a := &awaited{done: "https://gehoer.example.org/app/done",
		finish: func(v url.Values) error {
			if v.Get("state") != "right" {
				return errNotAsked
			}
			return nil
		}, forward: func() { forward <- true }}
	old, err := a.listen("nn")
	if err != nil {
		t.Fatal(err)
	}
	port, err := a.listen("nn")
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Timeout: 5 * time.Second,
		CheckRedirect: progressClient.CheckRedirect,
		Transport:     &http.Transport{DisableKeepAlives: true}}
	ask := func(port int, host, path string) (int, string) {
		r, _ := http.NewRequest("GET", fmt.Sprintf(
			"http://127.0.0.1:%d%s", port, path), nil)
		if host != "" {
			r.Host = host
		}
		res, err := client.Do(r)
		if err != nil {
			return 0, ""
		}
		res.Body.Close()
		return res.StatusCode, res.Header.Get("Location")
	}
	closed := func(port int) bool {
		for range 100 {
			if s, _ := ask(port, "", "/"); s == 0 {
				return true
			}
			time.Sleep(20 * time.Millisecond)
		}
		return false
	}
	if !closed(old) {
		t.Error("begun again, the port before is open still")
	}
	for _, c := range []struct{ host, path string }{
		{"", "/"}, {"", "/signed-in?state=wrong"},
		{"evil.example", "/signed-in?state=right"},
	} {
		if s, _ := ask(port, c.host, c.path); s != 404 {
			t.Errorf("%s %s: %d", c.host, c.path, s)
		}
	}
	s, to := ask(port, "", "/signed-in?state=right&code=c")
	if s != 303 || to != a.done+"#lang=nn" {
		t.Errorf("the right one: %d to %s", s, to)
	}
	<-forward
	if !closed(port) {
		t.Error("the port is open still")
	}
}
