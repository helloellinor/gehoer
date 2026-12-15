//go:build tinyweb && !workers

package threads

// Start runs f at once: in the browser there is one thread only.
func Start(f func()) { f() }

// Own tells whether Start runs work beside the caller.
const Own = false

// Count is one: there are no workers in this build.
func Count() int { return 1 }

// For runs the whole of 0..n as one piece, here and now.
func For(n int, body func(k, lo, hi int)) {
	if n > 0 {
		body(0, 0, n)
	}
}
