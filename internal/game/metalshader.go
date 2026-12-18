package game

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"unsafe"

	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The metal's light worked out by the graphics card (Sak 206). A metal
// picture is a height field with light laid on it for every sample;
// the light is nine tenths of the work, and the same sums for every
// sample. Where the game has one thread only (the browser) the card
// does them: material makes the field (MetalField), the shader
// (material.MetalShader) lights it into a texture, and the pixels are
// read back to go the way they always went.

// gpuMetal: metalImage lights the metal on the graphics card. Only
// where pictures are made on the drawing thread: raylib may be called
// from no other.
var gpuMetal = look.TinyWeb

var (
	metalShader rl.Shader
	metalLocs   [3]int32
	metalState  int // 0 not tried, 1 loaded, -1 would not compile
)

// loadMetalShader builds the metal's shader, once (warm).
func loadMetalShader() {
	if metalState != 0 {
		return
	}
	head := puffHead33 + "#define TEX texture\n"
	if look.GLES {
		head = puffHeadES + "#define TEX texture2D\n"
	}
	metalShader = rl.LoadShaderFromMemory("", head+material.MetalShader())
	metalState = -1
	if metalShader.ID != 0 && metalShader.ID != rl.GetShaderIdDefault() {
		metalState = 1
		for i, n := range []string{"uField", "uF0", "uView"} {
			metalLocs[i] = rl.GetShaderLocation(metalShader, n)
		}
	}
}

// metalImage is material.Metal: the shape in mask made metal. With
// gpuMetal the graphics card lights it; a metal the shader does not
// know (struck, brushed) is worked out as before.
func metalImage(mask image.Image, m material.MetalParams) *image.NRGBA {
	if !gpuMetal {
		return material.Metal(mask, m)
	}
	loadMetalShader()
	if metalState < 0 {
		return material.Metal(mask, m)
	}
	f := m.Field(mask)
	if f == nil || f.Fw > 4096 || f.Fh > 4096 {
		return material.Metal(mask, m)
	}
	return litField(f, m)
}

// litField lights the field f as metal m, and reads the picture back.
func litField(f *material.MetalField, m material.MetalParams) *image.NRGBA {
	// the field as a texture, each sample read as it is
	field := look.PixelTexture(f.Fw, f.Fh, unsafe.Slice(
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

// byteGap is the greatest difference in any of the four bytes of two
// pixels.
func byteGap(a, b color.NRGBA) int {
	gap := 0
	for _, p := range [4][2]uint8{{a.R, b.R}, {a.G, b.G},
		{a.B, b.B}, {a.A, b.A}} {
		d := int(p[0]) - int(p[1])
		gap = max(gap, d, -d)
	}
	return gap
}

// RenderMetalCompare writes a sheet to path: each metal's face worked
// out point by point (above) and lit by the graphics card (below), to
// see that they are alike. It tells the greatest difference in any
// byte of any pixel. Called on the drawing thread, with a window.
func RenderMetalCompare(path string) (worst int, err error) {
	const w, h, corner = 768, 256, 41
	names := []string{"bronze", "silver", "gold"}
	sheet := image.NewNRGBA(image.Rect(0, 0, w*len(names), 2*h))
	for i, name := range names {
		mask := coverImage(w, h, func(x, y int) float64 {
			return cornerCover(x, y, w, h, corner)
		})
		m := satinMetal(name, 2).Button()
		m.Roughness = plateRoughness()
		m.Depth = buttonDepth
		cpu := material.Metal(mask, m)
		was := gpuMetal
		gpuMetal = true
		gpu := metalImage(mask, m)
		gpuMetal = was
		for y := range h {
			for x := range w {
				a, b := cpu.NRGBAAt(x, y), gpu.NRGBAAt(x, y)
				sheet.SetNRGBA(i*w+x, y, a)
				sheet.SetNRGBA(i*w+x, h+y, b)
				worst = max(worst, byteGap(a, b))
			}
		}
	}
	out, err := os.Create(path)
	if err != nil {
		return worst, err
	}
	defer out.Close()
	return worst, png.Encode(out, sheet)
}
