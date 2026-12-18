//go:build js

package material

import (
	"gehoer/internal/look"
	"syscall/js"
	"unsafe"
)

// In the browser every call into raylib is a slow crossing, and a sticker
// with its shader is some twenty. So the sticker's numbers go over in one
// copy, and gehoerPuff (web/index.html) sets the shader and draws it from
// JavaScript.

var (
	puffJS    = js.Global().Get("gehoerPuff")
	puffBuf   js.Value // a Uint8Array over the Float32Array gehoerPuff reads
	puffState int      // 0 not tried, 1 loaded, -1 would not compile
)

// loadPuffShader builds the stickers' shader, once (warm, or the first
// sticker).
func LoadPuffShader() {
	if puffState != 0 {
		return
	}
	puffState = -1
	names := make([]any, len(puffUniforms))
	for i, u := range puffUniforms {
		names[i] = u
	}
	if js.Global().Call("gehoerPuffLast", PuffHeadES+puffFrag,
		names).Bool() {
		puffState = 1
		puffBuf = js.Global().Get("gehoerPuffBytes")
	}
}

// drawPuffQuad draws the sticker with the shader, and tells whether it
// could.
func drawPuffQuad(d puffDraw) bool {
	LoadPuffShader()
	if puffState < 0 {
		return false
	}
	px := PuffPx()
	b := d.box(px)
	// the box, where the sticker lies, then the uniforms
	var n [4 + 2 + 23]float32
	n[0], n[1], n[2], n[3] = b.X, b.Y, b.Width, b.Height
	n[4], n[5] = d.r.X, d.r.Y
	v := d.values(px)
	copy(n[6:], v[:])
	look.FlushFans() // what was gathered so far lies under it
	toJS(puffBuf, unsafe.Slice((*byte)(unsafe.Pointer(&n[0])), 4*len(n)))
	puffJS.Invoke()
	return true
}
