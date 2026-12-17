//go:build !tinyweb

package funnel

// Outside the web build no mark is sent.
func mark(event string, value int) {}
