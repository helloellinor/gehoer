//go:build js

// This file is copied into the web build of raylib-go (Raylib-Go-Wasm) by
// bake-assets.sh. It adds the rlgl calls Gehør uses that the port lacks.

package rl

import (
	"encoding/binary"
	"image/color"
	"syscall/js"
	"unsafe"

	wasm "github.com/BrownNPC/wasm-ffi-go"
)

var (
	drawRenderBatchActive = wasm.Proc("rlDrawRenderBatchActive")
	viewport              = wasm.Proc("rlViewport")
	matrixMode            = wasm.Proc("rlMatrixMode")
	loadIdentity          = wasm.Proc("rlLoadIdentity")
	ortho                 = wasm.Proc("rlOrtho")
	enableDepthTest       = wasm.Proc("rlEnableDepthTest")
	disableDepthTest      = wasm.Proc("rlDisableDepthTest")
	enableBackfaceCulling = wasm.Proc("rlEnableBackfaceCulling")
	color4ub              = wasm.Proc("rlColor4ub")
	vertex2f              = wasm.Proc("rlVertex2f")
	getShaderIdDefault    = wasm.Func[uint32]("rlGetShaderIdDefault")
	scalef                = wasm.Proc("rlScalef")
	blendSeparate         = wasm.Proc("rlSetBlendFactorsSeparate")
)

// Scalef and SetBlendFactorsSeparate: the sticker store (internal/game/puffbuffer.go)
func Scalef(x, y, z float32) { _, fl := scalef.Call(x, y, z); wasm.Free(fl...) }
func SetBlendFactorsSeparate(srcRGB, dstRGB, srcA, dstA, eqRGB, eqA int32) {
	_, fl := blendSeparate.Call(srcRGB, dstRGB, srcA, dstA, eqRGB, eqA)
	wasm.Free(fl...)
}

func Vertex2f(x, y float32) { _, fl := vertex2f.Call(x, y); wasm.Free(fl...) }
func GetShaderIdDefault() uint32 {
	ret, fl := getShaderIdDefault.Call()
	v := wasm.Numeric[uint32](ret)
	wasm.Free(fl...)
	return v
}

func EnableDepthTest()       { _, fl := enableDepthTest.Call(); wasm.Free(fl...) }
func DisableDepthTest()      { _, fl := disableDepthTest.Call(); wasm.Free(fl...) }
func EnableBackfaceCulling() { _, fl := enableBackfaceCulling.Call(); wasm.Free(fl...) }
func Color4ub(r, g, b, a uint8) {
	_, fl := color4ub.Call(int32(r), int32(g), int32(b), int32(a))
	wasm.Free(fl...)
}

func DrawRenderBatchActive() { _, fl := drawRenderBatchActive.Call(); wasm.Free(fl...) }
func Viewport(x, y, width, height int32) {
	_, fl := viewport.Call(x, y, width, height)
	wasm.Free(fl...)
}
func MatrixMode(mode int32) { _, fl := matrixMode.Call(mode); wasm.Free(fl...) }
func LoadIdentity()         { _, fl := loadIdentity.Call(); wasm.Free(fl...) }

// Frustum: the piano's lens, cut to its rows (internal/game/piano3d.go)
var frustum = wasm.Proc("rlFrustum")

func Frustum(left, right, bottom, top, znear, zfar float64) {
	_, fl := frustum.Call(left, right, bottom, top, znear, zfar)
	wasm.Free(fl...)
}
func Ortho(left, right, bottom, top, znear, zfar float64) {
	_, fl := ortho.Call(left, right, bottom, top, znear, zfar)
	wasm.Free(fl...)
}

// The port passes Go slices straight to JavaScript, which cannot take them.
// These two copy the slice into raylib's memory first; bake-assets.sh renames
// the port's own versions out of the way.

// toC copies data into raylib's memory. Free the pointer after the call.
func toC(data []byte) wasm.Pointer {
	p := wasm.Malloc(uintptr(max(len(data), 1)))
	buf := wasm.Module.Get("HEAPU8").Call("subarray", p, p+wasm.Pointer(len(data)))
	js.CopyBytesToJS(buf, data)
	return p
}

func LoadFontEx(fileName string, fontSize int32, codepoints []rune, runesNumber ...int32) Font {
	n := int32(len(codepoints))
	if len(runesNumber) > 0 {
		n = runesNumber[0]
	}
	var cp wasm.Pointer
	if len(codepoints) > 0 {
		b := make([]byte, 4*len(codepoints))
		for i, r := range codepoints {
			binary.LittleEndian.PutUint32(b[4*i:], uint32(r))
		}
		cp = toC(b)
		defer wasm.Free(cp)
	}
	ret, fl := loadFontEx.Call(fileName, fontSize, cp, n)
	v := wasm.ReadStruct[Font](ret)
	wasm.Free(fl...)
	return v
}

func LoadWaveFromMemory(fileType string, fileData []byte, dataSize int32) Wave {
	p := toC(fileData)
	defer wasm.Free(p)
	ret, fl := loadWaveFromMemory.Call(fileType, p, dataSize)
	v := wasm.ReadStruct[Wave](ret)
	wasm.Free(fl...)
	return v
}

// LoadWaveSamples copies the samples out of raylib's memory. The port
// returns nothing here.
func LoadWaveSamples(wave Wave) []float32 {
	ret, fl := loadWaveSamples.Call(wasm.Struct(wave))
	wasm.Free(fl...)
	p := wasm.Pointer(ret.(js.Value).Int())
	if p == 0 {
		return nil
	}
	n := int(wave.FrameCount * wave.Channels)
	out := make([]float32, n)
	// straight into the float slice: wasm is little-endian on both sides
	b := unsafe.Slice((*byte)(unsafe.Pointer(&out[0])), 4*n)
	js.CopyBytesToGo(b, wasm.Module.Get("HEAPU8").Call("subarray", p, p+wasm.Pointer(4*n)))
	wasm.Free(p)
	return out
}

// UnloadWaveSamples has nothing to do: LoadWaveSamples freed raylib's copy.
func UnloadWaveSamples(samples []float32) {}

// GenTextureMipmaps passes the texture by pointer and reads it back, as
// raylib changes its mipmap count.
func GenTextureMipmaps(texture *Texture2D) {
	b := wasm.StructToBytes(*texture)
	p := toC(b)
	defer wasm.Free(p)
	_, fl := genTextureMipmaps.Call(p)
	wasm.Free(fl...)
	*texture = wasm.BytesToStruct[Texture2D](wasm.ReadFromWASM(p, uintptr(len(b))))
}

// MeasureTextEx remembers what it has measured. A font's glyphs never
// change, and the game measures the same few texts many times a frame;
// each crossing to raylib costs far more than a map lookup.
type measureKey struct {
	font          uint32
	text          string
	size, spacing float32
}

var measured = map[measureKey]Vector2{}

func MeasureTextEx(font Font, text string, fontSize float32, spacing float32) Vector2 {
	k := measureKey{font.Texture.ID, text, fontSize, spacing}
	if v, ok := measured[k]; ok {
		return v
	}
	if len(measured) > 20000 { // sizes that animate make new keys every frame
		clear(measured)
	}
	v := MeasureTextExPort(font, text, fontSize, spacing)
	measured[k] = v
	return v
}

// DrawTriangleFan draws a fan round points[0]: the port leaves out the
// count of points and cannot pass the list.
func DrawTriangleFan(points []Vector2, col color.RGBA) {
	if len(points) < 3 {
		return
	}
	b := unsafe.Slice((*byte)(unsafe.Pointer(&points[0])), len(points)*8)
	_, fl := drawTriangleFan.Call(wasm.Bytes(b), int32(len(points)), wasm.Struct(col))
	wasm.Free(fl...)
}

// GetTime is the time the frame began, in seconds since the window
// opened: one time for the whole frame, in step with the screen, so what
// moves with time moves on by as much at every refresh, and no call
// crosses into raylib for it (it was asked some fifty times a frame).
// Before the first frame, raylib's own clock.
func GetTime() float64 {
	if wasm.FrameTime == 0 {
		return GetTimePort()
	}
	if !timeBased {
		// raylib counts from the window's opening; the page from its own
		timeBase = js.Global().Get("performance").Call("now").Float()/1000 - GetTimePort()
		timeBased = true
	}
	// never back: the first frame's time can lie before the last asked
	lastTime = max(lastTime, wasm.FrameTime/1000-timeBase)
	return lastTime
}

var (
	timeBase, lastTime float64
	timeBased          bool
)

// SetShaderValue sets a uniform. The port hands the values over as a Go
// slice, which JavaScript cannot take; here they go as bytes into raylib's
// memory.
func SetShaderValue(shader Shader, locIndex int32, value []float32, uniformType ShaderUniformDataType) {
	var b wasm.Bytes
	if len(value) > 0 {
		b = unsafe.Slice((*byte)(unsafe.Pointer(&value[0])), 4*len(value))
	}
	_, fl := setShaderValue.Call(wasm.Struct(shader), locIndex, b, uniformType)
	wasm.Free(fl...)
}

// FingerprintStart begins a new fingerprint of the calls into raylib
// (wasm.Fingerprint, web/ffi_raskare.go); Fingerprint reads it.
func FingerprintStart()   { wasm.Fingerprint = wasm.FingerprintStart }
func Fingerprint() uint64 { return wasm.Fingerprint }

// CallCount is how many calls into raylib were made since the program began
func CallCount() int { return wasm.CallCount }

// Merk mixes bytes drawn past raylib (internal/game/triangles_js.go) into it.
func Merk(b []byte) { wasm.Merk(b) }
