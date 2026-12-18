package piano

import rl "github.com/gen2brain/raylib-go/raylib"

// The keys and the case are one model, built once for each number of
// octaves and kept on the graphics card. Each time the piano is drawn the
// card is told only how far down each key is and its colour; its vertex
// shader tips the keys about their far ends and lights every face, all
// corners at once. Built anew in Go, the piano was some sixty blocks of
// twenty triangles each time a key moved.

// Each corner of the model carries, besides its place and its face's
// normal at rest: in its texture coordinate the key's pitch (-1 for the
// case) and whether it is the shaded front under a white key's cap (1); in
// its second, the far and near ends of its key, about which it tips.

// pianoVert is the vertex shader, after its head.
const pianoVert = `
uniform mat4 mvp;
uniform float uDepth[24];  // how far down each key is, by pitch: 0 up, 1 all the way
uniform vec4 uKeyCol[24];  // the colour of each key's top, by pitch
uniform vec4 uWood;        // the case

void main() {
	vec3 p = vertexPosition;
	vec3 n = vertexNormal;
	vec4 c = uWood;
	if (vertexTexCoord.x >= 0.0) {
		int i = int(vertexTexCoord.x + 0.5);
		float z0 = vertexTexCoord2.x, z1 = vertexTexCoord2.y;
		// the key tips about its far end: the near end sinks most
		float k = -uDepth[i] * 0.32 / (z1 - z0); // pressTilt
		p.y += k * (p.z - z0);
		n = normalize(vec3(n.x, n.y, n.z - k * n.y)); // the normal of the tipped face
		c = uKeyCol[i];
		if (vertexTexCoord.y > 1.5) c.rgb *= 0.45; // a side wall
		else if (vertexTexCoord.y > 0.5) c.rgb *= 0.97; // underShade
	}
	// as lit does: by how the face turns to the light, and a shine on a dark
	// one where it looks towards the light and the eye
	vec3 light = normalize(vec3(-0.35, 0.85, 0.4));
	vec3 shine = normalize(light + normalize(vec3(0.0, 0.6, 0.8)));
	float f = 0.68 + 0.4 * max(0.0, dot(n, light));
	float lum = (c.r + c.g + c.b) / 3.0;
	float spec = pow(max(0.0, dot(n, shine)), 6.0) * 95.0 / 255.0 * (1.0 - lum);
	fragColor = vec4(min(vec3(1.0), c.rgb * f + spec), c.a);
	gl_Position = mvp * vec4(p, 1.0);
}
`

// The vertex shader's head, as the phone and the browser want it and as
// the Mac's OpenGL 3.3; the attribute names are raylib's, so it hands the
// model's data to them.
const (
	pianoVertES = `#version 100
attribute vec3 vertexPosition;
attribute vec2 vertexTexCoord;
attribute vec3 vertexNormal;
attribute vec2 vertexTexCoord2;
varying vec4 fragColor;
`
	pianoVert33 = `#version 330
in vec3 vertexPosition;
in vec2 vertexTexCoord;
in vec3 vertexNormal;
in vec2 vertexTexCoord2;
out vec4 fragColor;
`
	pianoFragES = `#version 100
precision mediump float;
varying vec4 fragColor;
void main() { gl_FragColor = fragColor; }
`
	pianoFrag33 = `#version 330
in vec4 fragColor;
out vec4 finalColor;
void main() { finalColor = fragColor; }
`
)

// Look picks the piano's material: 0 as it was (each face one flat
// shade), 1 keys of glossy plastic, lit point by point; the case as 0
// (pianoVertNew, pianoFragNew). Chosen 2026-12-11, with the keys'
// faces kept flat. The browser draws it too (pianoshader_js.go).
var Look = 1

// Eye is where the eye is in the model, set before it is drawn.
var Eye rl.Vector3

// How the case is drawn, set before the piano is (pianoFragNew's
// uMode): 0 worked out, 1 the case alone, to be kept, 2 fetched from
// the kept picture pianoBake, which is pianoSize pixels.
var (
	Mode float32
	Bake rl.Texture2D
	Size [2]float32
)

// pianoVertNew tips the keys as pianoVert does, and hands each point's
// place, normal and colour on to pianoFragNew, which lights it.
const pianoVertNew = `
uniform mat4 mvp;
uniform float uDepth[24];
uniform vec4 uKeyCol[24];
uniform vec4 uWood;
varying vec3 vN;     // the face's normal
varying vec3 vP;     // the point's place in the model
varying vec4 vC;     // its colour
varying float vKey;  // 1 on a key, 2 a white key's side, 0 the case
varying float vH;    // the point's height before the key tips

void main() {
	vH = vertexPosition.y;
	vec3 p = vertexPosition;
	vec3 n = vertexNormal;
	vec4 c = uWood;
	vKey = 0.0;
	if (vertexTexCoord.y > 0.5) vKey = -1.0; // dark inside the case
	if (vertexTexCoord.x >= 0.0) {
		int i = int(vertexTexCoord.x + 0.5);
		float z0 = vertexTexCoord2.x, z1 = vertexTexCoord2.y;
		float k = -uDepth[i] * 0.32 / (z1 - z0); // pressTilt
		p.y += k * (p.z - z0);
		n = normalize(vec3(n.x, n.y, n.z - k * n.y));
		c = uKeyCol[i];
		if (vertexTexCoord.y > 0.5 && vertexTexCoord.y < 1.5)
			c.rgb *= 0.97; // underShade
		vKey = 1.0;
		if (vertexTexCoord.y > 1.5) vKey = 2.0; // wood under the top
	}
	vN = n; vP = p; vC = c;
	gl_Position = mvp * vec4(p, 1.0);
}
`

// pianoFragNew lights each point. Both materials are a body that
// scatters light in its own colour under a clear, smooth skin that
// mirrors a little of the room, more at a glancing angle (Fresnel, 4 %
// head on): that skin is what makes plastic and varnish look as they do.
// The keys' skin is smooth, so the lamp's glint (GGX) is small and
// bright; the wood's is rougher, and its body is grained: year rings
// drawn out along the case, bent by a slow noise, with fine fibres.
const pianoFragNew = `
uniform vec3 uEye; // the eye's place in the model
// The case stands still, and its wood is dear to work out. So it is
// drawn once, alone, onto a picture of its own (uMode 1: the keys are
// left out), and after that each point of the case is fetched from that
// picture (uMode 2: texture0, as large as the surface, uSize). uMode 0
// works everything out every time, as before.
uniform float uMode;
uniform vec2 uSize;
uniform sampler2D texture0;
varying vec3 vN;
varying vec3 vP;
varying vec4 vC;
varying float vKey;
varying float vH;

// rom is the light from the direction d of the studio the game's metal
// mirrors (rom in internal/material/metall.go): x to the right, y down, z towards
// the eye; a bright sky, a dark floor, a long light box up to the left.
vec3 rom(vec3 d, float ru) {
	d.y = d.y * 0.9703 - d.z * 0.2419;
	float grad = degrees(asin(clamp(-d.y, -1.0, 1.0)));
	float hm = (0.42 + 0.7 * smoothstep(0.0, 70.0, grad))
		* (1.0 - 0.22 * d.x);
	float gv = 0.11 + 0.3 * exp(min(grad, 0.0) / 22.0);
	float b = 1.0 + 60.0 * ru;
	vec3 c = mix(vec3(gv, gv * 0.88, gv * 0.74),
		vec3(hm * 0.93, hm * 0.96, hm), smoothstep(-b, b, grad));
	float q = (grad + 7.0) / (5.0 + 45.0 * ru);
	c *= 1.0 - 0.78 / (1.0 + 8.0 * ru) * exp(-q * q);
	vec3 K = normalize(vec3(-0.45, -0.6, 0.66));
	float dl = dot(d, K);
	if (dl > 0.05) {
		float a = dot(d, normalize(vec3(0.66, 0.0, 0.45))) / dl;
		float u = dot(d, normalize(vec3(-0.27, 0.8, 0.54))) / dl;
		float s = 0.035 + 0.9 * ru;
		c += vec3(1.0, 0.97, 0.92) * 7.0 / (1.0 + 6.0 * ru)
			* smoothstep(-0.36 - s, -0.36 + s, a)
			* (1.0 - smoothstep(1.3 - s, 1.3 + s, a))
			* smoothstep(-0.24 - s, -0.24 + s, u)
			* (1.0 - smoothstep(0.14 - s, 0.14 + s, u));
	}
	return c;
}

// The wood (Sak 165) is the procedural wood of three.js, set over
// into this shader: examples/jsm/materials/WoodNodeMaterial.js, with
// its walnut and maple. It is a solid log: the place in the log is
// warped by noise, the rings are how far the warped place lies from
// the log's middle, and splotches of noise lie over them. Its pores
// (a Voronoi pattern) are left out: they are finer than a pixel of
// the case as it is drawn.
//
// The MIT License. Copyright © 2010-2026 three.js authors.
// Permission is hereby granted, free of charge, to any person
// obtaining a copy of this software and associated documentation
// files (the "Software"), to deal in the Software without
// restriction, including without limitation the rights to use, copy,
// modify, merge, publish, distribute, sublicense, and/or sell copies
// of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions: The above
// copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software. THE SOFTWARE IS
// PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED,
// INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT
// SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM,
// DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT
// OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE
// SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

// hash3 is three fixed noises for a point, each 0 to 1.
vec3 hash3(vec3 p) {
	vec3 p3 = fract(p * vec3(0.1031, 0.1030, 0.0973));
	p3 += dot(p3, p3.yzx + 33.33);
	return fract((p3.xxy + p3.yzz) * p3.zyx);
}

// grad is corner o's pull on the point f from it (gradient noise).
float grad(vec3 i, vec3 f, vec3 o) {
	return dot(hash3(i + o) * 2.0 - 1.0, f - o);
}

// n1 is smooth noise at x, 0 to 1 (its noise1Norm).
float n1(vec3 x) {
	vec3 i = floor(x);
	vec3 f = fract(x);
	vec3 u = f * f * f * (f * (f * 6.0 - 15.0) + 10.0);
	float a = mix(grad(i, f, vec3(0.0, 0.0, 0.0)),
		grad(i, f, vec3(1.0, 0.0, 0.0)), u.x);
	float b = mix(grad(i, f, vec3(0.0, 1.0, 0.0)),
		grad(i, f, vec3(1.0, 1.0, 0.0)), u.x);
	float c = mix(grad(i, f, vec3(0.0, 0.0, 1.0)),
		grad(i, f, vec3(1.0, 0.0, 1.0)), u.x);
	float d = mix(grad(i, f, vec3(0.0, 1.0, 1.0)),
		grad(i, f, vec3(1.0, 1.0, 1.0)), u.x);
	float n = mix(mix(a, b, u.y), mix(c, d, u.y), u.z);
	return clamp(n * 0.75 + 0.5, 0.0, 1.0);
}

// n3 is three such noises (its noise3Norm).
vec3 n3(vec3 x) {
	return vec3(n1(x), n1(x + vec3(19.1, 33.4, 47.2)),
		n1(x + vec3(74.2, -124.5, 99.4)));
}

// warp moves p in the log's cross-section by noise (its spaceWarp).
vec3 warp(vec3 p, float strength, float xyScale, float zScale) {
	vec3 q = vec3(xyScale, xyScale, zScale) * p;
	vec3 n = (n3(q * 2.4) - 0.5) * strength;
	vec3 xy = vec3(p.xy, 0.0);
	return n * normalize(xy) + xy;
}

// softLight mixes b softly over a, as much as t (its softLightMix).
vec3 softLight(float t, vec3 a, vec3 b) {
	vec3 scr = 1.0 - (1.0 - b) * (1.0 - a);
	return (1.0 - t) * a + t * ((1.0 - a) * b * a + a * scr);
}

// ved is the wood's colour at p in the log: walnut, or with pale,
// maple. The numbers are its presets'.
vec3 ved(vec3 p, bool pale) {
	float centerSize = 1.07, bigScale = 0.42, stretch = 0.34;
	float smallStrength = 0.016, smallScale = 10.3;
	float fineStrength = 0.028, fineScale = 12.7;
	float ringsPer = 32.0, bias = 0.08, variance = 0.03;
	float varianceScale = 5.5, bark = 0.98;
	float splotchScale = 1.84, splotch = 0.97;
	vec3 dark = vec3(0.192, 0.118, 0.075);
	vec3 light = vec3(0.322, 0.204, 0.141);
	if (pale) {
		centerSize = 1.4; bigScale = 0.38; stretch = 0.25;
		smallStrength = 0.067; smallScale = 2.5;
		fineStrength = 0.005; fineScale = 33.6;
		ringsPer = 35.0; bias = 0.1; variance = 0.07;
		varianceScale = 4.6; bark = 0.61;
		splotchScale = 0.46; splotch = 1.49;
		dark = vec3(0.690, 0.537, 0.412);
		light = vec3(0.737, 0.616, 0.490);
	}
	float center = clamp(length(p.xy), 0.0, 1.0) * centerSize;
	vec3 mainWarp = warp(warp(p, center, bigScale, stretch),
		smallStrength, smallScale, 0.17);
	vec3 fine = warp(mainWarp, fineStrength, fineScale, 0.17);
	float w = length(fine);
	// the rings: a saw's tooth of the distance, its top at bias
	float r = fract((n1(vec3(w * varianceScale, 0.0, 0.0)) * variance
		+ w) * ringsPer) * bark;
	float sharp = min(clamp(r / bias, 0.0, 1.0),
		clamp((1.0 - r) / (1.0 - bias), 0.0, 1.0));
	float rings = smoothstep(-1.0, 1.0, sharp - 0.5) * 0.5 + 0.5;
	// the splotches: noise round the log and along it
	float round = clamp(atan(fine.y, fine.x) / 6.2832 + 0.5, 0.0, 1.0)
		* 18.85;
	vec3 q = vec3(0.1, 1.19, 0.05)
		* vec3(sin(round), w, cos(round) * p.z);
	float detail = n1(q * splotchScale);
	vec3 base = mix(dark, light, rings);
	// where its pores would be: their mean, nearly white
	base = softLight(0.407, base, vec3(0.9));
	return softLight(min(splotch, 1.0), base, vec3(detail));
}

void main() {
	if (uMode > 0.5 && uMode < 1.5 && vKey > 0.5) discard;
	if (uMode > 1.5 && vKey < 0.5) {
		gl_FragColor = texture2D(texture0, gl_FragCoord.xy / uSize);
		return;
	}
	vec3 N = normalize(vN);
	vec3 V = normalize(uEye - vP);
	if (dot(N, V) < 0.0) N = -N;
	vec3 L = normalize(vec3(-0.35, 0.85, 0.4));
	float nl = max(dot(N, L), 0.0);
	float nv = max(dot(N, V), 0.001);
	vec3 body = vC.rgb;
	float rough = 0.12;
	if (vKey < -0.5) {
		// inside the case: a hole, dark and unlit
		gl_FragColor = vec4(0.055, 0.047, 0.043, vC.a);
		return;
	}
	// the white on a key's side: the top, 0.14 (keyBoxes' capH); and
	// the white plate on the key's front, two thirds as deep as the
	// hat is high, behind its face (z over -0.05 - 0.093)
	if (vKey > 1.5 && vH < 0.56 && vP.z < -0.143) {
		// a white key's side under its shell: the bare wood of the
		// key, pale, as on a good piano, a little in shadow (Sak 234)
		body = ved(vec3(vP.z * 0.26, vP.y * 0.26 + 0.6, vP.x * 0.26),
			true);
		gl_FragColor = vec4(body * 0.7 * (0.68 + 0.4 * nl), vC.a);
		return;
	}
	if (vKey < 0.5) {
		// the case: each face one shade, a soft shine. Its wood is
		// a plank sawn off the side of a log that lies along the
		// keys: walnut, or maple when the case is pale
		bool pale = body.r + body.g + body.b > 1.35;
		body = ved(vec3(vP.z * 0.26, vP.y * 0.26 + 0.6, vP.x * 0.26),
			pale);
		vec3 sh = normalize(L + normalize(vec3(0.0, 0.6, 0.8)));
		float lum = (body.r + body.g + body.b) / 3.0;
		float sp = pow(max(0.0, dot(N, sh)), 6.0) * 0.37 * (1.0 - lum);
		gl_FragColor = vec4(min(vec3(1.0),
			body * (0.68 + 0.4 * nl) + sp), vC.a);
		return;
	}
	// the body, lit as before
	vec3 col = body * (0.68 + 0.4 * nl);
	// the lamp's glint in the skin
	vec3 H = normalize(L + V);
	float nh = max(dot(N, H), 0.0);
	float a2 = rough * rough * rough * rough;
	float d = nh * nh * (a2 - 1.0) + 1.0;
	float D = a2 / (3.1416 * d * d);
	float F = 0.04 + 0.96 * pow(1.0 - max(dot(V, H), 0.0), 5.0);
	float k = rough * rough * 0.5;
	float vis = 0.25 / ((nl * (1.0 - k) + k) * (nv * (1.0 - k) + k));
	float glint = min(D * F * vis * nl * 2.5, 1.0);
	// the room in the skin. The normal as the eye sees it (x right, y
	// down, z towards the eye), so the studio stands as for the metal:
	// the flat tops mirror the sky evenly, and the narrow bevels along
	// each key's edges, turned to the light box, shine as thin lines.
	vec3 ex = normalize(cross(vec3(0.0, 1.0, 0.0), V));
	vec3 ey = cross(V, ex);
	vec3 n = vec3(dot(N, ex), -dot(N, ey), nv);
	vec3 R = 2.0 * n.z * n - vec3(0.0, 0.0, 1.0);
	float Fe = 0.04 + 0.96 * pow(1.0 - nv, 5.0);
	vec3 room = rom(R, rough);
	room = mix(room, vec3(dot(room, vec3(0.333))), 0.7) * 1.15;
	// a strip of light behind and above to the left, as a product is
	// photographed: it runs along the rounded left edge of every key
	vec3 rim = normalize(vec3(-0.34, -0.32, -0.885));
	room += 5.0 * exp(-(1.0 - dot(R, rim)) / 0.02);
	col = col * (1.0 - Fe) + room * Fe + glint;
	gl_FragColor = vec4(min(col, vec3(1.0)), vC.a);
}
`

// The heads of the new pair: the same source for the phone (ES 100) and
// the Mac (3.30), the old words defined as the new ones there.
const (
	pianoVertNewES = `#version 100
attribute vec3 vertexPosition;
attribute vec2 vertexTexCoord;
attribute vec3 vertexNormal;
attribute vec2 vertexTexCoord2;
`
	pianoVertNew33 = `#version 330
in vec3 vertexPosition;
in vec2 vertexTexCoord;
in vec3 vertexNormal;
in vec2 vertexTexCoord2;
#define varying out
`
	pianoFragNewES = `#version 100
#ifdef GL_FRAGMENT_PRECISION_HIGH
precision highp float;
#else
precision mediump float;
#endif
`
	pianoFragNew33 = `#version 330
out vec4 finalColor;
#define varying in
#define gl_FragColor finalColor
#define texture2D texture
`
)

// pianoModel is the model's data for n octaves, as raylib's mesh holds it:
// three numbers a corner for its place and its normal, two for each
// texture coordinate.
type pianoModel struct {
	pos, normal, tex, tex2 []float32
}

// isBlack tells whether pitch class pc is a black key.
func isBlack(pc int) bool {
	return pc == 1 || pc == 3 || pc == 6 || pc == 8 || pc == 10
}

func abs32(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

func buildPianoModel(n int) pianoModel {
	var m pianoModel
	add := func(x0, x1, y0, y1, z0, z1 float32, bevel [4]float32, taper float32, hinge [2]float32, pitch, under float32) {
		BevelQuads(x0, x1, y0, y1, z0, z1, bevel, taper, hinge, 0, func(a, b, c, d, nv rl.Vector3) {
			// each face keeps its own normal: the keys are faceted
			// (rounded edges were tried and dropped, 2026-12-11)
			// a white key's side wall stands in the shade (Sak 234)
			u := under
			white := pitch >= 0 && !isBlack(int(pitch)%12)
			if white && abs32(nv.X) > 0.5 {
				u = 2
			}
			for _, v := range [6]rl.Vector3{a, b, c, a, c, d} {
				m.pos = append(m.pos, v.X, v.Y, v.Z)
				m.normal = append(m.normal, nv.X, nv.Y, nv.Z)
				m.tex = append(m.tex, pitch, u)
				m.tex2 = append(m.tex2, hinge[0], hinge[1])
			}
		})
	}
	CaseBoxes(n, func(x0, x1, y0, y1, z0, z1 float32) {
		add(x0, x1, y0, y1, z0, z1, [4]float32{}, 0, [2]float32{z0, z1}, -1, 0)
	})
	// dark inside the case (Sak 169): a thin sheet on the bed under
	// the keys and one on the rail behind them, so the keys go down
	// into a hole, not into the wood. Marked by 1 beside the -1.
	const thin = 0.01
	wide, back := CaseWide(n), float32(-KeyLen-0.08)
	for _, s := range [][6]float32{
		{0, wide, 0, thin, back, 0},
		{0, wide, 0, KeyH, back, back + thin},
	} {
		add(s[0], s[1], s[2], s[3], s[4], s[5], [4]float32{}, 0,
			[2]float32{s[4], s[5]}, -1, 1)
	}
	for _, k := range OctaveKeys[n] {
		KeyBoxes(k, func(x0, x1, y0, y1, z0, z1 float32, bevel [4]float32, taper float32, under bool) {
			u := float32(0)
			if under {
				u = 1
			}
			add(x0, x1, y0, y1, z0, z1, bevel, taper, [2]float32{k.Z0, k.Z1}, float32(k.Pitch), u)
		})
	}
	return m
}

// pianoUniforms are the shader's uniforms that change, and pianoValues
// their values one after another: 24 depths, 24 colours of 4, the wood's 4.
var pianoUniforms = [...]string{"uDepth", "uKeyCol", "uWood"}

const pianoValueCount = 24 + 24*4 + 4

func pianoValues(depth *[24]float32, cols *[24]rl.Color, wood rl.Color) [pianoValueCount]float32 {
	var v [pianoValueCount]float32
	copy(v[:24], depth[:])
	put := func(at int, c rl.Color) {
		v[at], v[at+1], v[at+2], v[at+3] = float32(c.R)/255, float32(c.G)/255, float32(c.B)/255, float32(c.A)/255
	}
	for i, c := range cols {
		put(24+4*i, c)
	}
	put(24+24*4, wood)
	return v
}
