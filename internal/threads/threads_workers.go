//go:build tinyweb && workers

package threads

/*
int gehoer_workers_count(void);
void gehoer_workers_for(int n, int pieces);
*/
import "C"

// Start runs f at once: Go itself has one thread only in the browser.
func Start(f func()) { f() }

// Own tells whether Start runs work beside the caller.
const Own = false

// Count is C's workers and the drawing thread (web/wasm/glue.c).
func Count() int { return int(C.gehoer_workers_count()) }

// job is the body For runs now; the workers read it, never write it.
var job func(k, lo, hi int)

// For runs body(k, lo, hi) for the k-th of Count() pieces of 0..n on
// C's workers and on this thread, and returns when all are done.
//
// body runs on threads TinyGo knows nothing of: it may only reckon on
// memory made before For was called. It must not allocate, nor call
// what may (append, maps, fmt, closures that escape): TinyGo's heap
// and its list of stack roots (stackChainStart) are for one thread.
// While For waits, no Go runs on this thread, so the heap is still.
func For(n int, body func(k, lo, hi int)) {
	if n <= 0 {
		return
	}
	job = body
	C.gehoer_workers_for(C.int(n), C.int(Count()))
	job = nil
}

// gehoer_kernel_run is called by a worker, or by For's own thread, for
// one piece. It has C's name in Go too, as cgo asks of what it exports.
//
//export gehoer_kernel_run
func gehoer_kernel_run(k, lo, hi int32) {
	job(int(k), int(lo), int(hi))
}
