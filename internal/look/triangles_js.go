//go:build js

package look

import (
	"syscall/js"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// In the browser every call into raylib is a slow crossing, and the rounded
// shapes are hundreds of triangles. So the corners go over in one copy, and
// gehoerTrekantar (web/index.html) feeds them to raylib from JavaScript.

var (
	triangles   = js.Global().Get("gehoerTrekantar")
	triangles3D = js.Global().Get("gehoerTrekantar3D")
	pointBuf    js.Value // a Uint8Array over the Float32Array JavaScript reads
	pointCap    int
	colorBuf    js.Value // a Uint8Array of colours, four bytes each
	colorCap    int
)

// punkt copies the corners over to JavaScript.
func sample(b []byte) {
	if len(b) > pointCap {
		pointCap = max(len(b), 2*pointCap, 1<<16)
		pointBuf = js.Global().Call("gehoerPunktBuffer", pointCap)
	}
	toJS(pointBuf, b)
}

// toJS copies what is to be drawn over to JavaScript, and marks it in the
// frame's fingerprint (internal/game/loop_js.go): it is drawn past raylib.
func toJS(dst js.Value, b []byte) {
	rl.Merk(b)
	js.CopyBytesToJS(dst, b)
}

// drawTriangles draws the triangles in tris, three corners each, in one colour.
func DrawTriangles(tris []rl.Vector2, color rl.Color) {
	if len(tris) < 3 {
		return
	}
	sample(unsafe.Slice((*byte)(unsafe.Pointer(&tris[0])), len(tris)*8))
	rl.Merk([]byte{color.R, color.G, color.B, color.A})
	triangles.Invoke(len(tris), color.R, color.G, color.B, color.A)
}

// drawTriangles3D draws the triangles in tris, three corners each, the
// triangle i in the colour cols[i].
func DrawTriangles3D(tris []rl.Vector3, cols []rl.Color) {
	if len(tris) < 3 {
		return
	}
	sample(unsafe.Slice((*byte)(unsafe.Pointer(&tris[0])), len(tris)*12))
	if len(cols)*4 > colorCap {
		colorCap = max(len(cols)*4, 2*colorCap, 1<<12)
		colorBuf = js.Global().Call("gehoerFargeBuffer", colorCap)
	}
	js.CopyBytesToJS(colorBuf, unsafe.Slice((*byte)(unsafe.Pointer(&cols[0])), len(cols)*4))
	triangles3D.Invoke(len(tris) / 3)
}

// drawFan draws the triangles fan[0], fan[i], fan[i+1] in one colour, in
// one call: raylib's own loop runs inside its WebAssembly. Between
// beginFans and endFans it only gathers the fan, to go over with the rest.
func DrawFan(fan []rl.Vector2, color rl.Color) {
	if fanDepth == 0 {
		rl.DrawTriangleFan(fan, color)
		return
	}
	fanPts = append(fanPts, fan...)
	fanHeads = append(fanHeads, uint32(len(fan)),
		uint32(color.R)|uint32(color.G)<<8|uint32(color.B)<<16|uint32(color.A)<<24)
}

// A raised sticker is some twenty shapes, one over the other, and each a
// crossing of its own was most of a frame on a phone. So the shapes of one
// sticker are gathered and go over in one copy, and gehoerVifter
// (web/index.html) draws them from JavaScript.
var (
	fans     = js.Global().Get("gehoerVifter")
	fanDepth int
	fanPts   []rl.Vector2
	fanHeads []uint32 // for each fan: its number of points, its colour
)

func BeginFans() { fanDepth++ }

func EndFans() {
	if fanDepth--; fanDepth == 0 {
		FlushFans()
	}
}

// flushFans sends what is gathered so far, so what is drawn next lies over it.
func FlushFans() {
	if len(fanHeads) == 0 {
		return
	}
	sample(unsafe.Slice((*byte)(unsafe.Pointer(&fanPts[0])), len(fanPts)*8))
	n := len(fanHeads) * 4
	if n > colorCap {
		colorCap = max(n, 2*colorCap, 1<<12)
		colorBuf = js.Global().Call("gehoerFargeBuffer", colorCap)
	}
	// the colours in the fingerprint too: resting compares frames by it
	toJS(colorBuf, unsafe.Slice((*byte)(unsafe.Pointer(&fanHeads[0])), n))
	fans.Invoke(len(fanHeads) / 2)
	fanPts, fanHeads = fanPts[:0], fanHeads[:0]
}
