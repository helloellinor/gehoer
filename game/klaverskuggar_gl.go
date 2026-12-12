//go:build !js

package game

/*
#include <stdlib.h>
*/
import "C"

import (
	"runtime"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// On the Mac and the phone the model is uploaded and drawn from Go.

var (
	klaverMaterial rl.Material
	klaverLocs     [len(klaverUniforms)]int32
	klaverMeshes   [3]*rl.Mesh // by number of octaves; uploaded once each
	klaverState    int         // 0 not tried, 1 loaded, -1 would not compile
)

// klaverEye is where the new shader takes the eye's place (uEye);
// klaverModeLoc and klaverSizeLoc how the case is drawn (uMode, uSize).
var klaverEye, klaverModeLoc, klaverSizeLoc int32

// klaverWhite is the material's own plain picture, as it came.
var klaverWhite rl.Texture2D

// loadKlaverShader builds the piano's shader, once (warm, or the first
// piano): the one PianoLook asks for, and only that.
func loadKlaverShader() {
	if klaverState != 0 {
		return
	}
	es := runtime.GOOS == "android"
	var sh rl.Shader
	if PianoLook == 1 { // plastic and wood, lit point by point
		vs, fs := klaverVertNy33, klaverFragNy33
		if es {
			vs, fs = klaverVertNyES, klaverFragNyES
		}
		sh = rl.LoadShaderFromMemory(vs+klaverVertNy,
			fs+klaverFragNy)
		klaverEye = rl.GetShaderLocation(sh, "uEye")
		klaverModeLoc = rl.GetShaderLocation(sh, "uMode")
		klaverSizeLoc = rl.GetShaderLocation(sh, "uSize")
	} else {
		vs, fs := klaverVert33, klaverFrag33
		if es {
			vs, fs = klaverVertES, klaverFragES
		}
		sh = rl.LoadShaderFromMemory(vs+klaverVert, fs)
	}
	klaverState = -1
	if sh.ID != 0 && sh.ID != rl.GetShaderIdDefault() {
		klaverState = 1
		klaverMaterial = rl.LoadMaterialDefault()
		klaverWhite = klaverMaterial.Maps.Texture
		klaverMaterial.Shader = sh
		for i, u := range klaverUniforms {
			klaverLocs[i] = rl.GetShaderLocation(sh, u)
		}
	}
}

// drawPianoMesh draws the case and keys of n octaves, and tells whether it
// could.
func drawPianoMesh(n int, depth *[24]float32, cols *[24]rl.Color, wood rl.Color) bool {
	loadKlaverShader()
	if klaverState < 0 {
		return false
	}
	mesh := klaverMeshes[n]
	if mesh == nil {
		// the mesh and its data in C's memory, as raylib keeps them: cgo
		// will not hand C a struct of Go's that holds pointers
		mesh = (*rl.Mesh)(C.calloc(1, C.size_t(unsafe.Sizeof(rl.Mesh{}))))
		klaverMeshes[n] = mesh
		m := buildKlaverModel(n)
		mesh.VertexCount = int32(len(m.pos) / 3)
		mesh.TriangleCount = mesh.VertexCount / 3
		inC := func(v []float32) *float32 {
			p := (*float32)(C.malloc(C.size_t(4 * len(v))))
			copy(unsafe.Slice(p, len(v)), v)
			return p
		}
		mesh.Vertices, mesh.Normals = inC(m.pos), inC(m.normal)
		mesh.Texcoords, mesh.Texcoords2 = inC(m.tex), inC(m.tex2)
		rl.UploadMesh(mesh, false)
	}
	v := klaverValues(depth, cols, wood)
	sh := klaverMaterial.Shader
	rl.SetShaderValueV(sh, klaverLocs[0], v[:24], rl.ShaderUniformFloat, 24)
	rl.SetShaderValueV(sh, klaverLocs[1], v[24:24+96], rl.ShaderUniformVec4, 24)
	rl.SetShaderValue(sh, klaverLocs[2], v[24+96:], rl.ShaderUniformVec4)
	if PianoLook == 1 {
		e := PianoEye
		rl.SetShaderValue(sh, klaverEye, []float32{e.X, e.Y, e.Z},
			rl.ShaderUniformVec3)
		// how the case is drawn, and the kept picture of it
		rl.SetShaderValue(sh, klaverModeLoc, []float32{klaverMode},
			rl.ShaderUniformFloat)
		rl.SetShaderValue(sh, klaverSizeLoc, klaverSize[:],
			rl.ShaderUniformVec2)
		// the material's first picture is texture0 in the shader:
		// the kept case when it is fetched, else the plain white one,
		// never the surface being drawn onto
		klaverMaterial.Maps.Texture = klaverWhite
		if klaverMode == 2 {
			klaverMaterial.Maps.Texture = klaverBake
		}
	}
	rl.DrawMesh(*mesh, klaverMaterial, rl.MatrixIdentity())
	return true
}
