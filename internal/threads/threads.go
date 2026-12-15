//go:build !tinyweb

// Package threads starts work on a thread of its own: a goroutine. In
// the browser built with TinyGo (tinyweb) there is one Go thread only:
// Start does the work at once (threads_tinyweb.go), and For hands its
// pieces to C's workers where there are any (threads_workers.go).
package threads

import (
	"runtime"
	"sync"
)

// Start runs f on a goroutine of its own.
func Start(f func()) { go f() }

// Own tells whether Start runs work beside the caller.
const Own = true

// Count is how many pieces For cuts its work into: one a core.
func Count() int { return runtime.GOMAXPROCS(0) }

// For runs body(k, lo, hi) for the k-th of Count() pieces of 0..n, all
// at once, and returns when every piece is done.
func For(n int, body func(k, lo, hi int)) {
	c := Count()
	var wg sync.WaitGroup
	for k := 0; k < c; k++ {
		lo, hi := n*k/c, n*(k+1)/c
		if lo == hi {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			body(k, lo, hi)
		}()
	}
	wg.Wait()
}
