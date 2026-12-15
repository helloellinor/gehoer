package material

import (
	"bytes"
	"image"
	"math"
	"runtime"
	"testing"
)

// TestKernelsAnyThreads: a field is the same byte for byte however
// many threads its kernels are cut over (Sak 235).
func TestKernelsAnyThreads(t *testing.T) {
	W, H := 700, 210
	img := image.NewAlpha(image.Rect(0, 0, W, H))
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			a, b := float64(x)/23, float64(y)/17
			if math.Sin(a)*math.Cos(b) > 0.2 {
				img.Pix[y*W+x] = 255
			}
		}
	}
	m, _ := MetalDefault("silver", Satin)
	m.Oversample, m.DepthPx, m.Smoothing = 2, 12, 3
	was := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(was)
	one := m.Field(img).Pix
	for _, n := range []int{2, 3, 7} {
		runtime.GOMAXPROCS(n)
		if !bytes.Equal(one, m.Field(img).Pix) {
			t.Errorf("%d threads: not the same as one", n)
		}
	}
}
