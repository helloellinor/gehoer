//go:build tinyweb || android

package main

// updates is for the machine the Mac app is built on (updates.go).
type updates struct{}

func (*updates) flags()      {}
func (*updates) asked() bool { return false }
func (*updates) run() error  { return nil }
