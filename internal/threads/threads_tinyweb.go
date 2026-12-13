//go:build tinyweb

package threads

// Start runs f at once: in the browser there is one thread only.
func Start(f func()) { f() }

// Own tells whether Start runs work beside the caller.
const Own = false
