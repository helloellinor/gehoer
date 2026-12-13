//go:build !tinyweb

// Package trad starts work on a thread of its own: a goroutine. In the
// browser built with TinyGo (tinyweb) there is one thread only, and
// the work is done at once (threads_tinyweb.go).
package threads

// Start runs f on a goroutine of its own.
func Start(f func()) { go f() }

// Own tells whether Start runs work beside the caller.
const Own = true
