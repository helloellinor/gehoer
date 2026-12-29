//go:build !tinyweb

package main

import (
	"errors"
	"net/http"
	"time"

	"gehoer/internal/drill"
)

// serverAccount is a drill.Account on the progress server (cmd/server).
// signIn makes one when the player is signed in (signin.go).
type serverAccount struct {
	id, device string
	// base is the server's address, «https://…/gehoer-lagring/»
	base string
	// token gives the key to the account, from where the system keeps
	// secrets. It is asked each time and kept nowhere here.
	token func() (string, error)
}

func (a *serverAccount) ID() string     { return a.id }
func (a *serverAccount) Device() string { return a.device }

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

func (a *serverAccount) Exchange(document []byte) (drill.Reply, error) {
	token, err := a.token()
	if err != nil {
		return drill.Reply{}, err
	}
	return drill.Exchange(func(method, path string, body []byte) (int,
		[]byte, error) {
		return ask(progressClient, a.base, token, method, path, body)
	}, document)
}
