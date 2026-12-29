//go:build tinyweb || android

package main

import (
	"flag"
	"io"
)

// updates is for the machine the Mac app is built on (updates.go).
type updates struct{}

func (*updates) flags(*flag.FlagSet) {}
func (*updates) asked() bool         { return false }
func (*updates) run(io.Writer) error { return nil }
