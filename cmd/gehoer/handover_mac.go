//go:build darwin && !android && !tinyweb

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// macOS lets only the very build that made a keychain item read it, unless
// the app is signed by one of Apple's paying developers: a certificate of
// our own is no help (docs/ACCOUNTS.md). So the player would be signed out
// by every update. Instead the old app gives its secrets to the new one,
// which keeps them as its own.
//
// Only the updater does this (replaceApp), with the app it has just put in
// its own place. The app takes no order to hand them out: then any program
// could ask for them.

// takeSecrets is what the new app is started with, to be given the secrets
// and end again. An app without the words in it would open instead.
const takeSecrets = "-take-the-players-secrets"

// handed are the secrets that go along; a sign-in under way does not.
var handed = []string{secretSession, secretEnding, secretDevice}

// handSecrets gives the secrets to the app now at path. When it fails the
// player signs in again; the update goes on all the same.
func handSecrets(app string, from secretStore) error {
	if accountServer == "" {
		return nil
	}
	secrets := map[string]string{}
	for _, name := range handed {
		value, err := from.read(name)
		if err != nil {
			return err
		}
		if value != "" {
			secrets[name] = value
		}
	}
	if len(secrets) == 0 {
		return nil
	}
	program := filepath.Join(app, "Contents", "MacOS", "gehoer")
	code, err := os.ReadFile(program)
	if err != nil || !bytes.Contains(code, []byte(takeSecrets)) {
		return errors.New("the new app takes no secrets")
	}
	text, err := json.Marshal(secrets)
	if err != nil {
		return err
	}
	c := exec.Command(program, takeSecrets)
	// through a pipe: neither a file nor the list of programs has it
	c.Stdin = bytes.NewReader(text)
	if err := c.Start(); err != nil {
		return errors.New("the new app did not start")
	}
	late := time.AfterFunc(10*time.Second, func() {
		_ = c.Process.Kill()
	})
	defer late.Stop()
	if c.Wait() != nil {
		return errors.New("the new app did not take the secrets")
	}
	return nil
}

// receiveSecrets is the new app's side: it keeps what it is given.
func receiveSecrets(given io.Reader, into secretStore) error {
	var secrets map[string]string
	if err := json.NewDecoder(io.LimitReader(given, 64<<10)).
		Decode(&secrets); err != nil {
		return errors.New("no secrets came")
	}
	for _, name := range handed {
		if err := into.write(name, secrets[name]); err != nil {
			return err
		}
	}
	return nil
}

// tookSecrets tells whether the app was started only for that, and does it.
func tookSecrets(args []string) (took bool, err error) {
	if len(args) != 2 || args[1] != takeSecrets {
		return false, nil
	}
	noDialogs()
	return true, receiveSecrets(os.Stdin, keychain{})
}
