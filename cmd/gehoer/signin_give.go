//go:build (darwin || android) && !tinyweb

package main

import "gehoer/internal/game"

// accountServer is the progress server's address, baked in by
// scripts/accounts.sh. Without it there is no signing in.
var accountServer string

// giveSignIn hands the game what it needs to have accounts, and finds who is
// signed in.
func giveSignIn(p *game.Platform, s *signIn) {
	p.Account = s.account
	p.Device = s.deviceName
	p.SignIn = func(language string) {
		go func() { tellSignIn(s.begin(language)) }()
	}
	p.SignOut = func() {
		s.set(nil)
		go func() { tellSignIn(s.signOut()) }()
	}
	go func() {
		tellSignIn(s.load())
		tellSignIn(s.endOld())
	}()
}
