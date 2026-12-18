//go:build !js

package material

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// On the Mac and the phone the shader is set and drawn from Go: every
// call into raylib is cheap there.

var (
	puffShader rl.Shader
	puffLocs   [len(puffUniforms)]int32
	puffState  int // 0 not tried, 1 loaded, -1 would not compile
)

// LoadPuffShader builds the stickers' shader, once (warm, or the first
// sticker).
func LoadPuffShader() {
	if puffState != 0 {
		return
	}
	head := PuffHead33
	if look.GLES {
		head = PuffHeadES
	}
	puffShader = rl.LoadShaderFromMemory("", head+puffFrag)
	puffState = -1
	if puffShader.ID != 0 && puffShader.ID != rl.GetShaderIdDefault() {
		puffState = 1
		for i, n := range puffUniforms {
			puffLocs[i] = rl.GetShaderLocation(puffShader, n)
		}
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
	v := d.values(px)
	b := d.box(px)
	rl.BeginShaderMode(puffShader) // what came before is drawn first
	sizes := [...]int{2, 4, 1, 4, 4, 4, 4}
	types := [...]rl.ShaderUniformDataType{rl.ShaderUniformVec2, rl.ShaderUniformVec4, rl.ShaderUniformFloat,
		rl.ShaderUniformVec4, rl.ShaderUniformVec4, rl.ShaderUniformVec4, rl.ShaderUniformVec4}
	at := 0
	for i, n := range sizes {
		rl.SetShaderValue(puffShader, puffLocs[i], v[at:at+n], types[i])
		at += n
	}
	puffVertices(d.r, b, func(u, v, x, y float32) { rl.TexCoord2f(u, v); rl.Vertex2f(x, y) })
	rl.EndShaderMode() // drawn now, while the uniforms are this sticker's
	return true
}

// puffVertices gives the four corners of the box b round the sticker at r,
// as raylib draws a quad: top left, bottom left, bottom right, top right;
// each its place on the sticker (u, v) and on the canvas (x, y).
func puffVertices(r, b rl.Rectangle, vertex func(u, v, x, y float32)) {
	rl.Begin(rl.Quads)
	rl.Color4ub(255, 255, 255, 255)
	for _, k := range [4][2]float32{{0, 0}, {0, 1}, {1, 1}, {1, 0}} {
		u, v := b.X+k[0]*b.Width, b.Y+k[1]*b.Height
		vertex(u, v, r.X+u, r.Y+v)
	}
	rl.End()
}
