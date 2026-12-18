//go:build js

package effects

import (
	"gehoer/internal/look"
	"syscall/js"
	"unsafe"
)

// In the browser every call into raylib is a slow crossing, and a spark is
// nine. So the sparks' numbers go over in one copy, and gehoerGnistar
// (web/index.html) draws them all from JavaScript.

var (
	sparkJS    = js.Global().Get("gehoerGnistar")
	sparkBuf   js.Value // a Uint8Array over the Float32Array gehoerGnistar reads
	sparkCap   int
	sparkNums  []float32
	sparkState int // 0 not tried, 1 loaded, -1 would not compile
)

// LoadSparkShader builds the sparks' shader, once (warm, or the first
// spark).
func LoadSparkShader() {
	if sparkState != 0 {
		return
	}
	vs, fs := sparkSources()
	sparkState = -1
	if js.Global().Call("gehoerGnistarLast", vs, fs).Bool() {
		sparkState = 1
	}
}

func drawDotsShader() bool {
	LoadSparkShader()
	if sparkState < 0 {
		return false
	}
	// each spark: its middle, how far its square reaches, its colour
	sparkNums = sparkNums[:0]
	for _, d := range dots {
		k := dotBox(d.r)
		sparkNums = append(sparkNums, d.x, d.y, k*d.r, k,
			float32(d.c.R), float32(d.c.G), float32(d.c.B), float32(d.c.A))
	}
	if len(sparkNums) > sparkCap {
		sparkCap = max(len(sparkNums), 2*sparkCap, 512)
		sparkBuf = js.Global().Call("gehoerGnistBuffer", sparkCap)
	}
	look.FlushFans() // what was gathered so far lies under them
	toJS(sparkBuf, unsafe.Slice(
		(*byte)(unsafe.Pointer(&sparkNums[0])), 4*len(sparkNums)))
	sparkJS.Invoke(len(dots))
	return true
}
