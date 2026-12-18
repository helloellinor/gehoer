//go:build !js

package game

/*
#include <stdlib.h>
*/
import "C"

import (
	"gehoer/internal/look"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// On the Mac and the phone the model is uploaded and drawn from Go.

var (
	pianoMaterial rl.Material
	pianoLocs     [len(pianoUniforms)]int32
	pianoMeshes   [3]*rl.Mesh // by number of octaves; uploaded once each
	pianoState    int         // 0 not tried, 1 loaded, -1 would not compile
)

// pianoEye is where the new shader takes the eye's place (uEye);
// pianoModeLoc and pianoSizeLoc how the case is drawn (uMode, uSize).
var pianoEye, pianoModeLoc, pianoSizeLoc int32

// pianoWhite is the material's own plain picture, as it came.
var pianoWhite rl.Texture2D

// loadPianoShader builds the piano's shader, once (warm, or the first
// piano): the one PianoLook asks for, and only that.
func loadPianoShader() {
	if pianoState != 0 {
		return
	}
	es := look.GLES
	var sh rl.Shader
	if PianoLook == 1 { // plastic and wood, lit point by point
		vs, fs := pianoVertNew33, pianoFragNew33
		if es {
			vs, fs = pianoVertNewES, pianoFragNewES
		}
		sh = rl.LoadShaderFromMemory(vs+pianoVertNew,
			fs+pianoFragNew)
		pianoEye = rl.GetShaderLocation(sh, "uEye")
		pianoModeLoc = rl.GetShaderLocation(sh, "uMode")
		pianoSizeLoc = rl.GetShaderLocation(sh, "uSize")
	} else {
		vs, fs := pianoVert33, pianoFrag33
		if es {
			vs, fs = pianoVertES, pianoFragES
		}
		sh = rl.LoadShaderFromMemory(vs+pianoVert, fs)
	}
	pianoState = -1
	if sh.ID != 0 && sh.ID != rl.GetShaderIdDefault() {
		pianoState = 1
		pianoMaterial = rl.LoadMaterialDefault()
		pianoWhite = pianoMaterial.Maps.Texture
		pianoMaterial.Shader = sh
		for i, u := range pianoUniforms {
			pianoLocs[i] = rl.GetShaderLocation(sh, u)
		}
	}
}

// drawPianoMesh draws the case and keys of n octaves, and tells whether it
// could.
func drawPianoMesh(n int, depth *[24]float32, cols *[24]rl.Color, wood rl.Color) bool {
	loadPianoShader()
	if pianoState < 0 {
		return false
	}
	mesh := pianoMeshes[n]
	if mesh == nil {
		// the mesh and its data in C's memory, as raylib keeps them: cgo
		// will not hand C a struct of Go's that holds pointers
		mesh = (*rl.Mesh)(C.calloc(1, C.size_t(unsafe.Sizeof(rl.Mesh{}))))
		pianoMeshes[n] = mesh
		m := buildPianoModel(n)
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
	v := pianoValues(depth, cols, wood)
	sh := pianoMaterial.Shader
	rl.SetShaderValueV(sh, pianoLocs[0], v[:24], rl.ShaderUniformFloat, 24)
	rl.SetShaderValueV(sh, pianoLocs[1], v[24:24+96], rl.ShaderUniformVec4, 24)
	rl.SetShaderValue(sh, pianoLocs[2], v[24+96:], rl.ShaderUniformVec4)
	if PianoLook == 1 {
		e := PianoEye
		rl.SetShaderValue(sh, pianoEye, []float32{e.X, e.Y, e.Z},
			rl.ShaderUniformVec3)
		// how the case is drawn, and the kept picture of it
		rl.SetShaderValue(sh, pianoModeLoc, []float32{pianoMode},
			rl.ShaderUniformFloat)
		rl.SetShaderValue(sh, pianoSizeLoc, pianoSize[:],
			rl.ShaderUniformVec2)
		// the material's first picture is texture0 in the shader:
		// the kept case when it is fetched, else the plain white one,
		// never the surface being drawn onto
		pianoMaterial.Maps.Texture = pianoWhite
		if pianoMode == 2 {
			pianoMaterial.Maps.Texture = pianoBake
		}
	}
	rl.DrawMesh(*mesh, pianoMaterial, rl.MatrixIdentity())
	return true
}
