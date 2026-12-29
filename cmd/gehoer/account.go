//go:build !tinyweb

package main

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"gehoer/internal/drill"
)

// serverAccount is a drill.Account on the progress server (cmd/server).
// Nothing makes one yet: how a player signs in is not decided, so
// Platform.Account is unset and the game asks no server.
type serverAccount struct {
	id, device string
	// base is the server's address, «https://…/gehoer-lagring/»
	base string
	// token gives the key to the account, from where the system keeps
	// secrets. It is asked each time and kept nowhere here.
	token func() (string, error)
}

func (a serverAccount) ID() string     { return a.id }
func (a serverAccount) Device() string { return a.device }

// mostAnswer is the most that is read of an answer, unpacked.
const mostAnswer = drill.MostPlain + 1<<20

var errNotSecure = errors.New("the server's address is not https")

// progressClient follows no redirect: the key is for one server.
var progressClient = &http.Client{
	Timeout: 2 * time.Minute, // a slow net has time
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

func (a serverAccount) Exchange(document []byte) (drill.Reply, error) {
	token, err := a.token()
	if err != nil {
		return drill.Reply{}, err
	}
	return drill.Exchange(func(method, path string, body []byte) (int,
		[]byte, error) {
		return a.ask(token, method, path, body)
	}, document)
}

// retryAfter is how long the server asks for: it says seconds, or a date.
// No server has the player's progress wait for more than a day.
func retryAfter(res *http.Response) time.Duration {
	text := res.Header.Get("Retry-After")
	var wait time.Duration
	if n, err := strconv.Atoi(text); err == nil {
		wait = time.Duration(min(n, 1e6)) * time.Second
	} else if at, err := http.ParseTime(text); err == nil {
		wait = time.Until(at)
	}
	return min(max(wait, 0), 24*time.Hour)
}

// ask is a drill.Ask. An error never has the address or the key in it: it
// goes to the log. An answer that is gzipped is unpacked by net/http.
func (a serverAccount) ask(token, method, path string, body []byte) (
	status int, answer []byte, err error) {
	at, err := url.Parse(a.base + path)
	if err != nil || at.Scheme != "https" && at.Hostname() != "127.0.0.1" {
		return 0, nil, errNotSecure
	}
	req, err := http.NewRequest(method, at.String(),
		bytes.NewReader(body))
	if err != nil {
		return 0, nil, errNotSecure
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := progressClient.Do(req)
	if err != nil {
		return 0, nil, errors.New("no answer from the server")
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusTooManyRequests, http.StatusServiceUnavailable:
		return 0, nil, &drill.BusyError{For: retryAfter(res)}
	}
	answer, err = io.ReadAll(io.LimitReader(res.Body, mostAnswer))
	if err != nil {
		return 0, nil, errors.New("the server's answer was cut off")
	}
	return res.StatusCode, answer, nil
}
