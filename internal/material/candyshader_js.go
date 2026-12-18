//go:build js

package material

import (
	"gehoer/internal/look"
	"syscall/js"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// In the browser every call into raylib is a slow crossing: the candy's
// numbers go over in one copy, and gehoerSukker (web/index.html) sets
// the shader and draws it from JavaScript, as the stickers do.

var (
	sugarJS    = js.Global().Get("gehoerSukker")
	sugarBuf   js.Value
	sugarState int // 0 not tried, 1 loaded, -1 would not compile
)

func LoadSugarShader() {
	if sugarState != 0 {
		return
	}
	sugarState = -1
	names := []any{"uCol", "uKind", "uTint", "uStep"}
	src := PuffHeadES + "#define TEX texture2D\n" + sugarFrag
	if js.Global().Call("gehoerSukkerLast", src, names).Bool() {
		sugarState = 1
		sugarBuf = js.Global().Get("gehoerSukkerBytes")
	}
}

// drawSugarQuad draws key with the shader in the square at (x, y),
// size wide, and tells whether it could.
func drawSugarQuad(x, y, size float32, key SugarKey, tint rl.Color) bool {
	LoadSugarShader()
	if sugarState < 0 {
		return false
	}
	var tex uint32
	if mapped(key) {
		tex = shapeField(key).ID
		if tex == 0 {
			return false // its map not made yet: painted meanwhile
		}
	}
	perUnit := sugarScreenPx
	if perUnit == 0 {
		perUnit = 1 / PuffPx()
	}
	col, kind, tnt, step := sugarUniforms(key, tint, size*perUnit)
	var n [17]float32
	n[0], n[1], n[2] = x, y, size
	n[16] = float32(tex) // the heart's map, 0 for none
	copy(n[3:7], col[:])
	copy(n[7:11], kind[:])
	copy(n[11:15], tnt[:])
	n[15] = step
	look.FlushFans() // what was gathered so far lies under it
	toJS(sugarBuf, unsafe.Slice((*byte)(unsafe.Pointer(&n[0])), 4*len(n)))
	sugarJS.Invoke()
	return true
}
