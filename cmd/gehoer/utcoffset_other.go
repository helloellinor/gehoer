//go:build !darwin && !android && !tinyweb

package main

import "time"

// utcOffset where the system is not asked: Go's own zone. The browser
// has one of its own (main_tinyweb.go).
func utcOffset(t time.Time) int {
	_, ahead := t.Local().Zone()
	return ahead
}
