//go:build !js

package effects

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// On the Mac and the phone the sparks are drawn from Go: every call into
// raylib is cheap there.

var (
	sparkShader rl.Shader
	sparkState  int // 0 not tried, 1 loaded, -1 would not compile
)

// LoadSparkShader builds the sparks' shader, once (warm, or the first
// spark).
func LoadSparkShader() {
	if sparkState != 0 {
		return
	}
	sparkShader = rl.LoadShaderFromMemory(sparkSources())
	sparkState = -1
	if sparkShader.ID != 0 && sparkShader.ID != rl.GetShaderIdDefault() {
		sparkState = 1
	}
}

func drawDotsShader() bool {
	LoadSparkShader()
	if sparkState < 0 {
		return false
	}
	look.FlushFans() // what was gathered so far lies under them
	rl.BeginShaderMode(sparkShader)
	rl.Begin(rl.Quads)
	for _, d := range dots {
		rl.Color4ub(d.c.R, d.c.G, d.c.B, d.c.A)
		k := dotBox(d.r)
		for _, c := range [4][2]float32{{-1, -1}, {-1, 1}, {1, 1}, {1, -1}} {
			rl.TexCoord2f(c[0]*k, c[1]*k)
			rl.Vertex2f(d.x+c[0]*k*d.r, d.y+c[1]*k*d.r)
		}
	}
	rl.End()
	rl.EndShaderMode()
	return true
}
