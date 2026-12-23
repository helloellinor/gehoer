// Package effects is what flashes and flies over the screen for a moment
// (Stage), and what the graphics card draws best: the sparks (sparks.go)
// and the clock band of the answer panel (timeband.go). It is given every
// place, and knows nothing of the game; warm loads the shaders under the
// loading picture.
package effects

import (
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The sparks of a right answer or a record are drawn by the graphics card:
// a square round each, and for each of its pixels the card reckons how far
// it lies from the spark's middle, so every spark is a round dot with a
// soft edge. All of them go in one draw; as circles of triangles they were
// a call each, a few dozen a frame.

// sparkFrag is the fragment shader. Its texture coordinate is the place on
// the spark, 1 at its edge.
const sparkFrag = `
void main() {
	float d = length(fragTexCoord);
	float a = clamp((1.0 - d) / fwidth(d) + 0.5, 0.0, 1.0);
	FRAG = vec4(fragColor.rgb, fragColor.a * a);
}
`

// The shader's head, as for the band (timeband.go), with the extension
// that gives fwidth on WebGL and OpenGL ES 2.
const (
	sparkHeadES = `#version 100
#extension GL_OES_standard_derivatives : enable
#ifdef GL_FRAGMENT_PRECISION_HIGH
precision highp float;
#else
precision mediump float;
#endif
varying vec2 fragTexCoord;
varying vec4 fragColor;
#define FRAG gl_FragColor
`
)

// sparkSources are the vertex and fragment shaders for this platform.
func sparkSources() (vs, fs string) {
	if look.GLES {
		return bandVertES, sparkHeadES + sparkFrag
	}
	return bandVert33, material.PuffHead33 + sparkFrag
}

// dot is one spark to draw: its middle, its radius, its colour.
type dot struct {
	x, y, r float32
	c       rl.Color
}

// dots are this frame's sparks, gathered by AddSpark.
var dots []dot

// AddSpark adds a spark to this frame's: its middle, its radius, its
// colour. DrawSparks draws them all at once.
func AddSpark(x, y, r float32, c rl.Color) {
	dots = append(dots, dot{x, y, r, c})
}

// dotBox is how far the square round a spark of radius r reaches, in
// units of r: a pixel past its edge, for the soft edge.
func dotBox(r float32) float32 { return (r + max(1, material.PuffPx())) / r }

// DrawSparks draws the gathered sparks, with the shader if it could be
// loaded, else as circles.
func DrawSparks() {
	if len(dots) == 0 {
		return
	}
	if !drawDotsShader() {
		for _, d := range dots {
			rl.DrawCircleV(rl.NewVector2(d.x, d.y), d.r, d.c)
		}
	}
	dots = dots[:0]
}
