package material

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The candy is drawn by the shader (candyshader.go) everywhere, the
// browser too. Where the shader would not compile, or its map of the
// shape is not made yet, the candy is painted (SugarTexture).

var (
	sugarShader rl.Shader
	sugarLocs   [4]int32
	sugarState  int // 0 not tried, 1 loaded, -1 would not compile

	// what the shader is given for one shape, kept so that a frame
	// allocates nothing for its candy
	sugarGiven struct {
		col, kind, tint [4]float32
		step            [1]float32
	}
)

// LoadSugarShader builds the candy's shader, once (warm).
func LoadSugarShader() {
	if sugarState != 0 {
		return
	}
	head := PuffHead33 + "#define TEX texture\n"
	if look.GLES {
		head = PuffHeadES + "#define TEX texture2D\n"
	}
	sugarShader = rl.LoadShaderFromMemory("", head+sugarFrag)
	sugarState = -1
	if sugarShader.ID != 0 && sugarShader.ID != rl.GetShaderIdDefault() {
		sugarState = 1
		for i, n := range []string{"uCol", "uKind", "uTint", "uStep"} {
			sugarLocs[i] = rl.GetShaderLocation(sugarShader, n)
		}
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
	u := &sugarGiven
	u.col, u.kind, u.tint, u.step[0] = sugarUniforms(key, tint,
		size*perUnit)
	rl.BeginShaderMode(sugarShader)
	v4 := rl.ShaderUniformVec4
	rl.SetShaderValue(sugarShader, sugarLocs[0], u.col[:], v4)
	rl.SetShaderValue(sugarShader, sugarLocs[1], u.kind[:], v4)
	rl.SetShaderValue(sugarShader, sugarLocs[2], u.tint[:], v4)
	rl.SetShaderValue(sugarShader, sugarLocs[3], u.step[:],
		rl.ShaderUniformFloat)
	if tex != 0 {
		rl.SetTexture(tex) // the shape's distances, as texture0
	}
	rl.Begin(rl.Quads)
	rl.Color4ub(255, 255, 255, 255)
	for _, k := range [4][2]float32{{0, 0}, {0, 1}, {1, 1}, {1, 0}} {
		rl.TexCoord2f(k[0]*sugarPx, k[1]*sugarPx)
		rl.Vertex2f(x+k[0]*size, y+k[1]*size)
	}
	rl.End()
	if tex != 0 {
		rl.SetTexture(0)
	}
	rl.EndShaderMode()
	return true
}
