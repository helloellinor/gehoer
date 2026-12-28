//go:build !darwin && !android && !tinyweb

package main

import "gehoer/internal/game"

// giveAccounts is the Mac's and Android's; elsewhere there is no place for
// the secrets, and no signing in.
func giveAccounts(*game.Platform) {}

// tookSecrets is the Mac's (handover_mac.go).
func tookSecrets([]string) (bool, error) { return false, nil }
