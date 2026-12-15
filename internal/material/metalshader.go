package material

import (
	"fmt"
	"image"
	"math"

	"gehoer/internal/threads"
)

// Metal on the graphics card. Metal spends most of its time on the
// light of each sample (pixel, sample, room): the same sums for every
// single sample, which is what a graphics card does fast. The height
// field is still made here (buildField); MetalField packs it as a
// picture, and MetalShader is the light as a fragment shader. The
// numbers in the shader (the lamps, the light box, the room) are
// written in from the values in metal.go, so the two can never part.
//
// Not covered: embossing and brushing. Field gives nil for those, and
// the caller then works the picture out with Metal.

// MetalField is the height field of a metal picture, packed for a
// shader: Pix is Fw × Fh samples, four bytes each. The first three are
// the height as a 24 bit number of Max, the fourth is 255 where the
// shape is.
type MetalField struct {
	W, H   int // the picture, in pixels
	S      int // samples a pixel, each way
	Fw, Fh int // the field, in samples
	Max    float64
	Pix    []uint8
}

// Field is the height field of the shape in src, or nil when the metal
// is embossed or brushed, or the shape is empty.
func (m MetalParams) Field(src image.Image) *MetalField {
	if m.Emboss != nil || m.Brushing > 0 {
		return nil
	}
	m.Hollow = false
	f := buildFieldWith(src, m.Params, false)
	if f == nil {
		return nil
	}
	highest := 1e-9
	for _, v := range f.height {
		highest = math.Max(highest, v)
	}
	pix := make([]uint8, 4*f.w*f.h)
	threads.For(len(f.height), func(_, lo, hi int) { // a kernel
		for i := lo; i < hi; i++ {
			v := f.height[i]
			n := uint32(math.Max(0, v)/highest*16777215 + 0.5)
			pix[4*i], pix[4*i+1], pix[4*i+2] =
				uint8(n>>16), uint8(n>>8), uint8(n)
			if f.body[i] {
				pix[4*i+3] = 255
			}
		}
	})
	return &MetalField{f.W, f.H, f.S, f.w, f.h, highest, pix}
}

// Uniforms is what the shader needs to know of the field and the
// metal: uField (width, height, samples a pixel, Max), uF0 (F0, and
// the roughness) and uView (camera, exposure).
func (f *MetalField) Uniforms(m MetalParams) (field, f0, view [4]float32) {
	field = [4]float32{float32(f.Fw), float32(f.Fh), float32(f.S),
		float32(f.Max)}
	f0 = [4]float32{float32(m.F0[0]), float32(m.F0[1]),
		float32(m.F0[2]), float32(m.Roughness)}
	view = [4]float32{float32(m.Camera), float32(m.Exposure)}
	return
}

// v3 writes a vector as GLSL.
func v3(v [3]float64) string {
	return fmt.Sprintf("vec3(%.9f, %.9f, %.9f)", v[0], v[1], v[2])
}

// MetalShader is the fragment shader: pixel, sample, ggx, room, film
// and srgb of metal.go, line for line. Before it the caller puts its
// own head: the version, the precision, fragTexCoord (0–1 over the
// picture, from the top left), TEX (texture or texture2D) and FRAG
// (the colour out). texture0 is the field, read without smoothing and
// without repeating. The colour out is not multiplied by the coverage.
func MetalShader() string {
	return fmt.Sprintf(metalFrag,
		v3(lightBox), v3(lightBoxAcross), v3(lightBoxDown),
		v3(rimLight),
		v3(lamps[0].dir), v3(lamps[0].light),
		v3(lamps[1].dir), v3(lamps[1].light),
		roomSin, roomCos)
}

const metalFrag = `
uniform sampler2D texture0;
uniform vec4 uField; // width, height, samples a pixel, greatest height
uniform vec4 uF0;    // F0, and the roughness in w
uniform vec4 uView;  // camera, exposure

const vec3 LIGHT_BOX = %s;
const vec3 LIGHT_BOX_ACROSS = %s;
const vec3 LIGHT_BOX_DOWN = %s;
const vec3 RIM_LIGHT = %s;
const vec3 L0 = %s;
const vec3 L0_LIGHT = %s;
const vec3 L1 = %s;
const vec3 L1_LIGHT = %s;
const float ROOM_SIN = %.9f;
const float ROOM_COS = %.9f;

// a sample of the field: its height in x, the shape in y
vec2 sampleAt(float x, float y) {
	vec2 p = vec2(clamp(x, 0.0, uField.x - 1.0),
		clamp(y, 0.0, uField.y - 1.0));
	vec4 t = TEX(texture0, (p + 0.5) / uField.xy);
	float n = dot(t.rgb, vec3(16711680.0, 65280.0, 255.0));
	return vec2(n / 16777215.0 * uField.w, t.a);
}

float soft(float a, float b, float v) {
	float t = clamp((v - a) / (b - a), 0.0, 1.0);
	return t * t * (3.0 - 2.0 * t);
}

vec3 room(vec3 d, float rough) {
	float x = d.x;
	float y = d.y * ROOM_COS - d.z * ROOM_SIN;
	float z = d.z;
	float deg = asin(clamp(-y, -1.0, 1.0)) * 57.295779513;
	float sky = (0.42 + 0.7 * soft(0.0, 70.0, deg)) * (1.0 - 0.22 * x);
	float ground = 0.11 + 0.3 * exp(min(deg, 0.0) / 22.0);
	float b = 1.0 + 60.0 * rough;
	float t = soft(-b, b, deg);
	vec3 c = ground * vec3(1.0, 0.88, 0.74) * (1.0 - t) +
		sky * vec3(0.93, 0.96, 1.0) * t;
	float dd = (deg + 7.0) / (5.0 + 45.0 * rough);
	float line = 1.0 - 0.78 / (1.0 + 8.0 * rough) * exp(-dd * dd);
	float box = 0.0;
	vec3 q = vec3(x, y, z);
	float dl = dot(q, LIGHT_BOX);
	if (dl > 0.05) {
		float a = dot(q, LIGHT_BOX_ACROSS) / dl;
		float bb = dot(q, LIGHT_BOX_DOWN) / dl;
		float s = 0.035 + 0.9 * rough;
		float strip = soft(-0.36 - s, -0.36 + s, a) *
			(1.0 - soft(1.3 - s, 1.3 + s, a));
		box = 7.0 / (1.0 + 6.0 * rough) * strip *
			soft(-0.24 - s, -0.24 + s, bb) *
			(1.0 - soft(0.14 - s, 0.14 + s, bb));
	}
	float dm = dot(q, RIM_LIGHT);
	float vm = 0.99 - 0.1 * rough;
	float rim = 0.9 / (1.0 + 3.0 * rough) *
		soft(vm - 0.02 - 0.5 * rough, vm + 0.01, dm);
	return c * line + box * vec3(1.0, 0.97, 0.92) +
		rim * vec3(0.8, 0.9, 1.0);
}

float ggx(vec3 n, vec3 v, vec3 l, float nv, float rough) {
	float nl = dot(n, l);
	if (nl <= 0.0) return 0.0;
	vec3 h = normalize(v + l);
	float nh = max(0.0, dot(n, h));
	float a = max(0.06, rough * rough);
	float a2 = a * a;
	float d = nh * nh * (a2 - 1.0) + 1.0;
	float D = a2 / (3.14159265359 * d * d);
	float vis = 0.5 / (nl * sqrt(nv * nv * (1.0 - a2) + a2) +
		nv * sqrt(nl * nl * (1.0 - a2) + a2));
	return D * vis * nl;
}

vec3 shade(float gx, float gy, vec3 v) {
	float rough = uF0.w;
	vec3 n = normalize(vec3(-gx, -gy, 1.0));
	float nv = max(0.02, dot(n, v));
	vec3 e = room(2.0 * nv * n - v, rough);
	e += ggx(n, v, L0, nv, rough) * L0_LIGHT;
	e += ggx(n, v, L1, nv, rough) * L1_LIGHT;
	float fr = pow(1.0 - nv, 5.0);
	float deep = 1.0 + 0.9 *
		(1.0 - soft(0.15, 1.1, (e.r + e.g + e.b) / 3.0));
	vec3 f0 = pow(uF0.rgb, vec3(deep));
	return e * (f0 + (1.0 - f0) * fr);
}

vec3 film(vec3 v) {
	v *= 0.8;
	return clamp(v * (2.51 * v + 0.03) /
		(v * (2.43 * v + 0.59) + 0.14), 0.0, 1.0);
}

float srgb1(float v) {
	if (v <= 0.0031308) return 12.92 * v;
	return 1.055 * pow(v, 1.0 / 2.4) - 0.055;
}

void main() {
	float S = uField.z;
	vec2 px = floor(fragTexCoord * uField.xy / S);
	vec3 sum = vec3(0.0);
	float sa = 0.0;
	for (int j = 0; j < 4; j++) {
		for (int i = 0; i < 4; i++) {
			if (float(i) >= S || float(j) >= S) continue;
			float x = px.x * S + float(i);
			float y = px.y * S + float(j);
			vec2 here = sampleAt(x, y);
			if (here.y < 0.5) continue;
			float gx = (sampleAt(x + 1.0, y).x -
				sampleAt(x - 1.0, y).x) / 2.0;
			float gy = (sampleAt(x, y + 1.0).x -
				sampleAt(x, y - 1.0).x) / 2.0;
			vec3 v = vec3(0.0, 0.0, 1.0);
			if (uView.x > 0.0) {
				float d = uView.x * max(uField.x, uField.y);
				v = normalize(vec3(uField.x / 2.0 - x,
					uField.y / 2.0 - y, d - here.x));
			}
			sum += shade(gx, gy, v);
			sa += 1.0;
		}
	}
	if (sa == 0.0) {
		FRAG = vec4(0.0);
		return;
	}
	vec3 c = film(sum / sa * uView.y);
	FRAG = vec4(srgb1(c.r), srgb1(c.g), srgb1(c.b), sa / (S * S));
}
`
