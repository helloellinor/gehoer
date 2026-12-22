package threads

import (
	"runtime"
	"sync/atomic"
	"testing"
)

// For shares out the numbers 0 up to n: when it returns, each number
// has been done, and none twice. A picture made with For would else
// have rows left empty, or two threads writing the same row.
func TestForDoesEachNumberOnce(t *testing.T) {
	old := runtime.GOMAXPROCS(0)
	defer runtime.GOMAXPROCS(old)
	for _, cores := range []int{1, 3, 8} {
		runtime.GOMAXPROCS(cores)
		// none, fewer than the cores, and more, evenly shared or not
		for _, n := range []int{0, 1, 2, 7, 8, 9, 100, 1001} {
			checkEachOnce(t, cores, n)
		}
	}
}

func checkEachOnce(t *testing.T, cores, n int) {
	done := make([]atomic.Int32, n)
	For(n, func(_, lo, hi int) {
		for i := lo; i < hi; i++ {
			done[i].Add(1)
		}
	})
	for i := range done {
		if times := done[i].Load(); times != 1 {
			t.Errorf("%d cores: number %d of %d was done %d times",
				cores, i, n, times)
		}
	}
}

// Each piece has a number k of its own, below Count: the callers set
// aside working room for Count pieces, and piece k uses the k-th.
func TestForNumbersThePieces(t *testing.T) {
	old := runtime.GOMAXPROCS(5)
	defer runtime.GOMAXPROCS(old)
	used := make([]atomic.Int32, Count())
	For(1000, func(k, _, _ int) {
		if k < 0 || k >= len(used) {
			t.Errorf("piece %d of %d", k, len(used))
			return
		}
		used[k].Add(1)
	})
	for k := range used {
		if times := used[k].Load(); times > 1 {
			t.Errorf("%d pieces have the number %d", times, k)
		}
	}
}
