package game

import (
	"gehoer/internal/look"
	"runtime"
	"slices"
	"testing"
)

// TestSugarAnyThreads: a sugar ball is the same pixel for pixel however
// many threads its kernels are cut over (Sak 235).
func TestSugarAnyThreads(t *testing.T) {
	keys := []sugarKey{
		{c: look.Right, filled: true},
		{c: look.Wrong},
		{c: look.Right, filled: true, star: true},
	}
	was := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(was)
	for _, k := range keys {
		runtime.GOMAXPROCS(1)
		one := sugarPixels(k)
		runtime.GOMAXPROCS(7)
		if !slices.Equal(one, sugarPixels(k)) {
			t.Errorf("%+v: 7 threads not the same as one", k)
		}
	}
}
