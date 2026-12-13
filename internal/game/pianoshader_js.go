//go:build js

package game

import (
	"syscall/js"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// In the browser the page loads the model and draws it (gehoerKlaver in
// web/index.html): the model goes over once, and each drawing is one
// copy of the depths and colours and one call.

var (
	klaverJS     = js.Global().Get("gehoerKlaver")
	klaverBuf    js.Value // a Uint8Array over the Float32Array gehoerKlaver reads
	klaverMeshes = [3]int{-1, -1, -1}
	klaverState  int // 0 not tried, 1 loaded, -1 would not compile
)

// loadKlaverShader builds the piano's shader, once (warm, or the first
// piano).
func loadKlaverShader() {
	if klaverState != 0 {
		return
	}
	klaverState = -1
	// the uniforms, and last the eye's place, which only the new
	// material has
	names := make([]any, 0, len(klaverUniforms)+1)
	for _, u := range klaverUniforms {
		names = append(names, u)
	}
	names = append(names, "uEye", "uMode", "uSize")
	vs, fs := klaverVertES+klaverVert, klaverFragES
	if PianoLook == 1 { // plastic and wood, as on the Mac and Android
		vs = klaverVertNyES + klaverVertNy
		fs = klaverFragNyES + klaverFragNy
	}
	if js.Global().Call("gehoerKlaverLast", vs, fs, names).Bool() {
		klaverState = 1
		klaverBuf = js.Global().Get("gehoerKlaverBytes")
	}
}

// drawPianoMesh draws the case and keys of n octaves, and tells whether it
// could.
func drawPianoMesh(n int, depth *[24]float32, cols *[24]rl.Color, wood rl.Color) bool {
	loadKlaverShader()
	if klaverState < 0 {
		return false
	}
	if klaverMeshes[n] < 0 {
		m := buildKlaverModel(n)
		f := func(v []float32) js.Value {
			a := js.Global().Get("Uint8Array").New(4 * len(v))
			js.CopyBytesToJS(a, unsafe.Slice((*byte)(unsafe.Pointer(&v[0])), 4*len(v)))
			return a
		}
		klaverMeshes[n] = js.Global().Call("gehoerKlaverModell", len(m.pos)/3, f(m.pos), f(m.normal), f(m.tex), f(m.tex2)).Int()
	}
	// the values, then where the eye is, how the case is drawn, the
	// surface's size and the kept picture's number (gehoerKlaver,
	// web/index.html)
	var v [klaverValueCount + 7]float32
	vals := klaverValues(depth, cols, wood)
	copy(v[:], vals[:])
	e := v[klaverValueCount:]
	e[0], e[1], e[2] = PianoEye.X, PianoEye.Y, PianoEye.Z
	e[3] = klaverMode
	e[4], e[5] = klaverSize[0], klaverSize[1]
	e[6] = float32(klaverBake.ID)
	tilJS(klaverBuf, unsafe.Slice((*byte)(unsafe.Pointer(&v[0])),
		4*len(v)))
	rl.Merk([]byte{byte(n)}) // which key's model
	klaverJS.Invoke(klaverMeshes[n])
	return true
}
