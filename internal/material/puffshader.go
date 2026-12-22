package material

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A sticker and its glow are drawn by the graphics card: one rectangle
// over them both, and for each of its pixels the card reckons how far the
// pixel lies from the edge of every shape, all pixels at once on its many
// cores. Reckoned in Go they took the page's one thread for many frames,
// and drawn as shapes they were hundreds of triangles.

// puffFrag is the fragment shader. Its texture coordinate is the place on
// the sticker in canvas units, from its top left corner (drawPuffQuad).
const puffFrag = `
uniform vec2 uSize;   // the sticker's width and height
uniform vec4 uRadii;  // its corners: top left, top right, bottom right, bottom left
uniform vec4 uFace;
uniform vec4 uLight;
uniform vec4 uDark;
uniform vec4 uGlow;   // the glow's colour; its strength in a, 0 for none
` + ShapesGLSL + `
void main() {
	vec2 p = fragTexCoord;
	// the glow: 14 layers of the shape, widest and faintest first (glowLayer)
	float clear = 1.0;
	if (uGlow.a > 0.0) {
		for (int i = 0; i < 14; i++) {
			float fi = float(i);
			float s = 11.0 * (1.0 - fi / 14.0);
			float a = floor(255.0 * uGlow.a / 14.0 * 1.6 * (fi + 1.0) / 14.0) / 255.0;
			clear *= 1.0 - a * cover(vec4(-s * 0.5, s * 0.45, uSize.x + s, uSize.y + s / 3.0), uRadii + s * 0.5, p);
		}
	}
	vec4 acc = vec4(uGlow.rgb * (1.0 - clear), 1.0 - clear);
	// the dark lip, the whole of it; the light lip, all but the bottom; the
	// face between the two (puffLayers)
	acc = over(acc, uDark, cover(vec4(0.0, 0.0, uSize), uRadii, p));
	acc = over(acc, uLight, cover(vec4(0.0, 0.0, uSize.x, uSize.y - 2.6), uRadii, p));
	acc = over(acc, uFace, cover(vec4(0.0, 1.6, uSize.x, uSize.y - 4.2), uRadii, p));
	// outside it all: no cover, but the colour of its outermost part,
	// so a stored sticker's edge stays clean when it is smoothed
	vec3 rim = uGlow.a > 0.0 ? uGlow.rgb : uDark.rgb;
	FRAG = acc.a > 0.0 ? vec4(acc.rgb / acc.a, acc.a) : vec4(rim, 0.0);
}
`

// ShapesGLSL is what the shaders that draw rounded shapes share (puffFrag,
// bandFrag): how far a point lies from a shape's edge, how much of a pixel
// the shape covers, and one colour laid over another.
const ShapesGLSL = `
uniform float uPx;    // canvas units to a screen pixel

// how far p lies outside the rectangle b (x, y, w, h) with corners c; inside,
// less than 0. Corners that would overlap shrink alike, as in CSS.
float rdist(vec4 b, vec4 c, vec2 p) {
	float f = min(1.0, min(min(b.z / max(1.0, c.x + c.y), b.z / max(1.0, c.w + c.z)),
		min(b.w / max(1.0, c.x + c.w), b.w / max(1.0, c.y + c.z))));
	c *= f;
	vec2 d = p - (b.xy + b.zw * 0.5);
	float rad = d.x < 0.0 ? (d.y < 0.0 ? c.x : c.w) : (d.y < 0.0 ? c.y : c.z);
	vec2 q = abs(d) - b.zw * 0.5 + rad;
	return length(max(q, 0.0)) + min(max(q.x, q.y), 0.0) - rad;
}

// how much of the pixel at p the shape covers: soft over one screen pixel
float cover(vec4 b, vec4 c, vec2 p) {
	return clamp(0.5 - rdist(b, c, p) / uPx, 0.0, 1.0);
}

// over lays colour c, covering cov of the pixel, over acc (premultiplied)
vec4 over(vec4 acc, vec4 c, float cov) {
	float k = cov * c.a;
	return vec4(c.rgb * k + acc.rgb * (1.0 - k), k + acc.a * (1.0 - k));
}
`

// The shader's head: as WebGL and the phone's OpenGL ES want it, and as the
// Mac's OpenGL 3.3. raylib's own vertex shader hands on the texture
// coordinate and colour.
const (
	PuffHeadES = `#version 100
#ifdef GL_FRAGMENT_PRECISION_HIGH
precision highp float;
#else
precision mediump float;
#endif
varying vec2 fragTexCoord;
varying vec4 fragColor;
#define FRAG gl_FragColor
`
	PuffHead33 = `#version 330
in vec2 fragTexCoord;
in vec4 fragColor;
out vec4 finalColor;
#define FRAG finalColor
`
)

// puffUniforms are the shader's uniforms, in the order puffValues gives them.
var puffUniforms = [...]string{"uSize", "uRadii", "uPx", "uFace",
	"uLight", "uDark", "uGlow"}

// puffDraw is one sticker for the shader: where it lies, its corners, its
// colours (face, light lip, dark lip), and its glow (strength 0: none).
type puffDraw struct {
	r        rl.Rectangle
	c        look.Corners
	col      puffColours
	glow     rl.Color
	strength float32
}

// puffBox is the rectangle the shader is drawn on, from the sticker's top
// left corner: round its glow, or round the sticker alone.
func (d puffDraw) box(px float32) rl.Rectangle {
	m := max(1, px)
	if d.strength > 0 {
		return rl.NewRectangle(-glowSpread/2-m, -m,
			d.r.Width+glowSpread+2*m, d.r.Height+glowSpread+2*m)
	}
	return rl.NewRectangle(-m, -m, d.r.Width+2*m, d.r.Height+2*m)
}

// puffValues are the uniforms' values one after another: 2, 4, 1, then
// four of 4.
func (d puffDraw) values(px float32) [23]float32 {
	f := func(c rl.Color) [4]float32 {
		return [4]float32{float32(c.R) / 255, float32(c.G) / 255,
			float32(c.B) / 255, float32(c.A) / 255}
	}
	face, light, dark, glow := f(d.col[0]), f(d.col[1]), f(d.col[2]), f(d.glow)
	glow[3] = d.strength
	return [23]float32{
		d.r.Width, d.r.Height,
		d.c[0], d.c[1], d.c[2], d.c[3],
		px,
		face[0], face[1], face[2], face[3],
		light[0], light[1], light[2], light[3],
		dark[0], dark[1], dark[2], dark[3],
		glow[0], glow[1], glow[2], glow[3],
	}
}

// PuffPx is how many canvas units a screen pixel is.
func PuffPx() float32 { return 1 / (look.ViewCamera().Zoom * look.DrawScale()) }
