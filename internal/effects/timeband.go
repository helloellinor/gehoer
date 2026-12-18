package effects

import (
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The clock of the game is a band along the bottom of the answer panel,
// drawn by the graphics card: one rectangle over the band, and for each of
// its pixels the card reckons how much of it the panel, the band and the
// clock's colour cover. So the end of the colour is soft to a part of a
// pixel and slides on by as much at every refresh, where an edge of
// triangles steps from pixel to pixel. It is one draw a frame, so it is
// set from Go on every platform.

// bandFrag is the fragment shader. Its texture coordinate is the place on
// the panel in canvas units, from its top left corner.
const bandFrag = `
uniform vec2 uSize;   // the panel's width and height
uniform vec4 uRadii;  // its corners: top left, top right, bottom right, bottom left
uniform float uTop;   // the band's top, from the panel's
uniform float uEnd;   // where the clock's colour ends, from the panel's left
uniform vec4 uTrack;  // the band where the time is gone
uniform vec4 uFill;   // the time left
` + material.ShapesGLSL + `
void main() {
	vec2 p = fragTexCoord;
	float band = cover(vec4(0.0, 0.0, uSize), uRadii, p) * clamp((p.y - uTop) / uPx + 0.5, 0.0, 1.0);
	float left = clamp((uEnd - p.x) / uPx + 0.5, 0.0, 1.0);
	vec4 acc = over(vec4(0.0), uTrack, band);
	acc = over(acc, uFill, band * left);
	FRAG = acc.a > 0.0 ? vec4(acc.rgb / acc.a, acc.a) : vec4(0.0);
}
`

// raylib's own vertex shader, written out: the web's raylib cannot be
// handed none.
const (
	bandVertES = `#version 100
attribute vec3 vertexPosition;
attribute vec2 vertexTexCoord;
attribute vec4 vertexColor;
varying vec2 fragTexCoord;
varying vec4 fragColor;
uniform mat4 mvp;
void main() {
	fragTexCoord = vertexTexCoord;
	fragColor = vertexColor;
	gl_Position = mvp * vec4(vertexPosition, 1.0);
}
`
	bandVert33 = `#version 330
in vec3 vertexPosition;
in vec2 vertexTexCoord;
in vec4 vertexColor;
out vec2 fragTexCoord;
out vec4 fragColor;
uniform mat4 mvp;
void main() {
	fragTexCoord = vertexTexCoord;
	fragColor = vertexColor;
	gl_Position = mvp * vec4(vertexPosition, 1.0);
}
`
)

var bandUniforms = [...]string{"uSize", "uRadii", "uPx", "uTop", "uEnd", "uTrack", "uFill"}

var (
	bandShader rl.Shader
	bandLocs   [len(bandUniforms)]int32
	bandState  int // 0 not tried, 1 loaded, -1 would not compile
)

// LoadBandShader builds the band's shader, once (warm, or the first
// band).
func LoadBandShader() {
	if bandState != 0 {
		return
	}
	vs, head := bandVert33, material.PuffHead33
	if look.GLES {
		vs, head = bandVertES, material.PuffHeadES
	}
	bandShader = rl.LoadShaderFromMemory(vs, head+bandFrag)
	bandState = -1
	if bandShader.ID != 0 && bandShader.ID != rl.GetShaderIdDefault() {
		bandState = 1
		for i, n := range bandUniforms {
			bandLocs[i] = rl.GetShaderLocation(bandShader, n)
		}
	}
}

// DrawBand draws a band h high along the bottom of panel, of the
// colour track, with fill over the share f of it from the left; and tells
// whether it could. Where it could not, look.DrawBand draws it without
// the shader.
func DrawBand(panel rl.Rectangle, c look.Corners, h, f float32,
	track, fill rl.Color) bool {
	LoadBandShader()
	if bandState < 0 {
		return false
	}
	px := material.PuffPx()
	col := func(c rl.Color) []float32 {
		return []float32{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255, float32(c.A) / 255}
	}
	look.FlushFans() // what was gathered so far lies under it
	rl.BeginShaderMode(bandShader)
	set := func(i int, v []float32, t rl.ShaderUniformDataType) { rl.SetShaderValue(bandShader, bandLocs[i], v, t) }
	set(0, []float32{panel.Width, panel.Height}, rl.ShaderUniformVec2)
	set(1, c[:], rl.ShaderUniformVec4)
	set(2, []float32{px}, rl.ShaderUniformFloat)
	set(3, []float32{panel.Height - h}, rl.ShaderUniformFloat)
	set(4, []float32{panel.Width * min(1, max(0, f))}, rl.ShaderUniformFloat)
	set(5, col(track), rl.ShaderUniformVec4)
	set(6, col(fill), rl.ShaderUniformVec4)
	// the band, with a pixel round it for the soft edges
	m := max(1, px)
	b := rl.NewRectangle(-m, panel.Height-h-m, panel.Width+2*m, h+2*m)
	rl.Begin(rl.Quads)
	rl.Color4ub(255, 255, 255, 255)
	for _, k := range [4][2]float32{{0, 0}, {0, 1}, {1, 1}, {1, 0}} {
		u, v := b.X+k[0]*b.Width, b.Y+k[1]*b.Height
		rl.TexCoord2f(u, v)
		rl.Vertex2f(panel.X+u, panel.Y+v)
	}
	rl.End()
	rl.EndShaderMode() // drawn now, with this band's uniforms
	return true
}
