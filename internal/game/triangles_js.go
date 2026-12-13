//go:build js

package game

import (
	"syscall/js"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// In the browser every call into raylib is a slow crossing, and the rounded
// shapes are hundreds of triangles. So the corners go over in one copy, and
// gehoerTrekantar (web/index.html) feeds them to raylib from JavaScript.

var (
	trekantar   = js.Global().Get("gehoerTrekantar")
	trekantar3D = js.Global().Get("gehoerTrekantar3D")
	punktBuf    js.Value // a Uint8Array over the Float32Array JavaScript reads
	punktCap    int
	fargeBuf    js.Value // a Uint8Array of colours, four bytes each
	fargeCap    int
)

// punkt copies the corners over to JavaScript.
func punkt(b []byte) {
	if len(b) > punktCap {
		punktCap = max(len(b), 2*punktCap, 1<<16)
		punktBuf = js.Global().Call("gehoerPunktBuffer", punktCap)
	}
	tilJS(punktBuf, b)
}

// tilJS copies what is to be drawn over to JavaScript, and marks it in the
// frame's fingerprint (internal/game/loop_js.go): it is drawn past raylib.
func tilJS(dst js.Value, b []byte) {
	rl.Merk(b)
	js.CopyBytesToJS(dst, b)
}

// drawTriangles draws the triangles in tris, three corners each, in one colour.
func drawTriangles(tris []rl.Vector2, color rl.Color) {
	if len(tris) < 3 {
		return
	}
	punkt(unsafe.Slice((*byte)(unsafe.Pointer(&tris[0])), len(tris)*8))
	rl.Merk([]byte{color.R, color.G, color.B, color.A})
	trekantar.Invoke(len(tris), color.R, color.G, color.B, color.A)
}

// drawTriangles3D draws the triangles in tris, three corners each, the
// triangle i in the colour cols[i].
func drawTriangles3D(tris []rl.Vector3, cols []rl.Color) {
	if len(tris) < 3 {
		return
	}
	punkt(unsafe.Slice((*byte)(unsafe.Pointer(&tris[0])), len(tris)*12))
	if len(cols)*4 > fargeCap {
		fargeCap = max(len(cols)*4, 2*fargeCap, 1<<12)
		fargeBuf = js.Global().Call("gehoerFargeBuffer", fargeCap)
	}
	js.CopyBytesToJS(fargeBuf, unsafe.Slice((*byte)(unsafe.Pointer(&cols[0])), len(cols)*4))
	trekantar3D.Invoke(len(tris) / 3)
}

// drawFan draws the triangles fan[0], fan[i], fan[i+1] in one colour, in
// one call: raylib's own loop runs inside its WebAssembly. Between
// beginFans and endFans it only gathers the fan, to go over with the rest.
func drawFan(fan []rl.Vector2, color rl.Color) {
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
	vifter   = js.Global().Get("gehoerVifter")
	fanDepth int
	fanPts   []rl.Vector2
	fanHeads []uint32 // for each fan: its number of points, its colour
)

func beginFans() { fanDepth++ }

func endFans() {
	if fanDepth--; fanDepth == 0 {
		flushFans()
	}
}

// flushFans sends what is gathered so far, so what is drawn next lies over it.
func flushFans() {
	if len(fanHeads) == 0 {
		return
	}
	punkt(unsafe.Slice((*byte)(unsafe.Pointer(&fanPts[0])), len(fanPts)*8))
	n := len(fanHeads) * 4
	if n > fargeCap {
		fargeCap = max(n, 2*fargeCap, 1<<12)
		fargeBuf = js.Global().Call("gehoerFargeBuffer", fargeCap)
	}
	// the colours in the fingerprint too: resting compares frames by it
	tilJS(fargeBuf, unsafe.Slice((*byte)(unsafe.Pointer(&fanHeads[0])), n))
	vifter.Invoke(len(fanHeads) / 2)
	fanPts, fanHeads = fanPts[:0], fanHeads[:0]
}
