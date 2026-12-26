package material

import (
	"image"
	"image/color"
	"unsafe"

	"gehoer/internal/bake"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The metal's light worked out by the graphics card (Sak 206). A metal
// picture is a height field with light laid on it for every sample;
// the light is nine tenths of the work, and the same sums for every
// sample. Where the game has one thread only (the browser) the card
// does them: material makes the field (MetalField), the shader
// (material.MetalShader) lights it into a texture, and the pixels are
// read back to go the way they always went.

// GpuMetal: metalImage lights the metal on the graphics card. Only
// where pictures are made on the drawing thread: raylib may be called
// from no other.
var GpuMetal = look.TinyWeb

var (
	metalShader rl.Shader
	metalLocs   [3]int32
	metalState  int // 0 not tried, 1 loaded, -1 would not compile
)

// What stands before MetalShader: the desktop's OpenGL and the browser's
// have each their own dialect.
//
// OpenGL ES may read a texture with low precision unless told otherwise.
// That is enough for a colour, but the field's height is a number of 24
// bits, laid in three bytes, and came out coarse.
const (
	metalHead33 = PuffHead33 + "#define TEX texture\n"
	metalHeadES = PuffHeadES + `#define TEX texture2D
#ifdef GL_FRAGMENT_PRECISION_HIGH
precision highp sampler2D;
#endif
`
)

// LoadMetalShader builds the metal's shader, once (warm).
func LoadMetalShader() {
	if metalState != 0 {
		return
	}
	head := metalHead33
	if look.GLES {
		head = metalHeadES
	}
	metalState = -1
	if makeMetalShader("", head) {
		metalState = 1
	}
}

// makeMetalShader compiles the metal's shader with head before it, and
// tells whether it went well. An empty vertex shader is raylib's own.
func makeMetalShader(vertex, head string) bool {
	metalShader = rl.LoadShaderFromMemory(vertex, head+MetalShader())
	if metalShader.ID == 0 || metalShader.ID == rl.GetShaderIdDefault() {
		return false
	}
	for i, n := range []string{"uField", "uF0", "uView"} {
		metalLocs[i] = rl.GetShaderLocation(metalShader, n)
	}
	return true
}

// metalImage is material.Metal: the shape in mask made metal. With
// gpuMetal the graphics card lights it; a metal the shader does not
// know (struck, brushed) is worked out as before.
func metalImage(mask image.Image, m MetalParams) *image.NRGBA {
	if !GpuMetal {
		return Metal(mask, m)
	}
	LoadMetalShader()
	if metalState < 0 {
		return Metal(mask, m)
	}
	f := m.Field(mask)
	if f == nil || f.Fw > 4096 || f.Fh > 4096 {
		return Metal(mask, m)
	}
	return litField(f, m)
}

// litField lights the field f as metal m, and reads the picture back.
func litField(f *MetalField, m MetalParams) *image.NRGBA {
	// the field as a texture, each sample read as it is
	field := bake.PixelTexture(f.Fw, f.Fh, unsafe.Slice(
		(*color.RGBA)(unsafe.Pointer(&f.Pix[0])), f.Fw*f.Fh))
	defer rl.UnloadTexture(field)
	rl.SetTextureFilter(field, rl.FilterPoint)
	rl.SetTextureWrap(field, rl.WrapClamp)

	w, h := float32(f.W), float32(f.H)
	rt := rl.LoadRenderTexture(int32(f.W), int32(f.H))
	defer rl.UnloadRenderTexture(rt)
	rl.BeginTextureMode(rt)
	rl.ClearBackground(rl.Color{})
	// colour and cover as they are: nothing under it to blend with
	const one, zero, add = 1, 0, 0x8006
	rl.SetBlendFactorsSeparate(one, zero, one, zero, add, add)
	rl.BeginBlendMode(rl.BlendCustomSeparate)
	rl.BeginShaderMode(metalShader)
	fieldSize, f0, view := f.Uniforms(m)
	v4 := rl.ShaderUniformVec4
	rl.SetShaderValue(metalShader, metalLocs[0], fieldSize[:], v4)
	rl.SetShaderValue(metalShader, metalLocs[1], f0[:], v4)
	rl.SetShaderValue(metalShader, metalLocs[2], view[:], v4)
	rl.SetTexture(field.ID)
	rl.Begin(rl.Quads)
	rl.Color4ub(255, 255, 255, 255)
	for _, k := range [4][2]float32{{0, 0}, {0, 1}, {1, 1}, {1, 0}} {
		rl.TexCoord2f(k[0], k[1])
		rl.Vertex2f(k[0]*w, k[1]*h)
	}
	rl.End()
	rl.SetTexture(0)
	rl.EndShaderMode()
	rl.EndBlendMode()
	rl.EndTextureMode()

	// back as a picture; a render texture is kept bottom row first
	img := rl.LoadImageFromTexture(rt.Texture)
	defer rl.UnloadImage(img)
	px := rl.LoadImageColors(img)
	out := image.NewNRGBA(image.Rect(0, 0, f.W, f.H))
	for y := range f.H {
		row := px[(f.H-1-y)*f.W:]
		for x := range f.W {
			c := row[x]
			out.SetNRGBA(x, y, color.NRGBA(c))
		}
	}
	rl.UnloadImageColors(px)
	return out
}
