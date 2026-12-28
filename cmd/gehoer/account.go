//go:build !tinyweb

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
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

// mostProgress is the most that is read of an answer: the server keeps no
// more than 8 MB.
const mostProgress = 9 << 20

var errNotSecure = errors.New("the server's address is not https")

// progressClient follows no redirect: the key is for one server.
var progressClient = &http.Client{
	Timeout: 2 * time.Minute, // a slow net has time
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

func (a serverAccount) Exchange(document []byte) (r drill.Reply, err error) {
	token, err := a.token()
	if err != nil {
		return r, err
	}
	status, body, err := a.ask(token, http.MethodPut, document)
	if err != nil || status == http.StatusNoContent {
		return r, err
	}
	var reply struct {
		Newer  bool   `json:"newer"`
		Repair string `json:"bot"`
	}
	if err := json.Unmarshal(body, &reply); err != nil {
		return r, errors.New("the server's answer can't be read")
	}
	r.Repair = reply.Repair
	if reply.Newer {
		_, r.Newer, err = a.ask(token, http.MethodGet, nil)
	}
	return r, err
}

// ask asks the server for the progress, or sends it. An error never has
// the address or the key in it: it goes to the log.
func (a serverAccount) ask(token, method string, document []byte) (
	status int, body []byte, err error) {
	at, err := url.Parse(a.base + "framgang")
	if err != nil || at.Scheme != "https" && at.Hostname() != "127.0.0.1" {
		return 0, nil, errNotSecure
	}
	req, err := http.NewRequest(method, at.String(),
		bytes.NewReader(document))
	if err != nil {
		return 0, nil, errNotSecure
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	res, err := progressClient.Do(req)
	if err != nil {
		return 0, nil, errors.New("no answer from the server")
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK, http.StatusNoContent:
	case http.StatusUnauthorized:
		return 0, nil, drill.ErrSignedOut
	default:
		return 0, nil, fmt.Errorf("the server answers %d", res.StatusCode)
	}
	body, err = io.ReadAll(io.LimitReader(res.Body, mostProgress))
	if err != nil {
		return 0, nil, errors.New("the server's answer was cut off")
	}
	return res.StatusCode, body, nil
}
