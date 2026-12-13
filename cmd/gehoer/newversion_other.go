//go:build !darwin && !android && !js && !tinyweb

package main

// watchForUpdates is the Mac's (cmd/gehoer/newversion_mac.go); elsewhere there is none.
func watchForUpdates() {}
