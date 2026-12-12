//go:build !js

package game

import rl "github.com/gen2brain/raylib-go/raylib"

// drawTriangles draws the triangles in tris, three corners each, in one colour.
func drawTriangles(tris []rl.Vector2, color rl.Color) {
	for i := 0; i+2 < len(tris); i += 3 {
		rl.DrawTriangle(tris[i], tris[i+1], tris[i+2], color)
	}
}

// drawTriangles3D draws the triangles in tris, three corners each, the
// triangle i in the colour cols[i].
func drawTriangles3D(tris []rl.Vector3, cols []rl.Color) {
	for i := 0; i+2 < len(tris); i += 3 {
		rl.DrawTriangle3D(tris[i], tris[i+1], tris[i+2], cols[i/3])
	}
}

// drawFan draws the triangles fan[0], fan[i], fan[i+1] in one colour, in
// one call into raylib: a call per triangle was most of a frame's work on
// a slow phone.
func drawFan(fan []rl.Vector2, color rl.Color) {
	if len(fan) >= 3 {
		rl.DrawTriangleFan(fan, color)
	}
}

// beginFans and endFans gather the fans between them into one call in the
// browser (trekantar_js.go); here every call is cheap, so they do nothing.
func beginFans() {}
func endFans()   {}
func flushFans() {}
