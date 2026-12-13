package material

import (
	"fmt"
	"image"
	"math"
)

// Metallet på grafikkortet. Metal brukar det meste av tida si på
// ljoset i kvar prøve (pixel, punkt, rom): same summane for kvar
// einaste prøve, og nett det eit grafikkort gjer fort. Høgdefeltet
// vert framleis laga her (buildField); MetalField pakkar det som eit
// picture, og MetalShader er ljoset som fragmentskuggar. Tala i
// skuggaren (lamps, ljoskasse, rom) vert skrivne inn frå verdiane
// i metall.go, so dei to aldri kan skilja lag.
//
// Ikkje med: preg og børsting. Field gjev nil for dei, og den som spør
// reknar då ut biletet med Metal.

// MetalField er høgdefeltet til eit metallbilete, pakka for ein
// skuggar: Pix er Fw × Fh prøver, fire byte kvar. Dei tre fyrste er
// høgda som eit 24-bits tal av Maks, den fjerde er 255 der forma er.
type MetalField struct {
	W, H   int // biletet, i pikslar
	S      int // prøver per pixel, kvar veg
	Fw, Fh int // feltet, i prøver
	Maks   float64
	Pix    []uint8
}

// Field er høgdefeltet til forma i src, eller nil når metallet har
// preg eller børsting, eller forma er tom.
func (m MetalParams) Field(src image.Image) *MetalField {
	if m.Emboss != nil || m.Brushing > 0 {
		return nil
	}
	m.Hollow = false
	f := buildFieldWith(src, m.Val, false)
	if f == nil {
		return nil
	}
	maks := 1e-9
	for _, v := range f.height {
		maks = math.Max(maks, v)
	}
	pix := make([]uint8, 4*f.w*f.h)
	for i, v := range f.height {
		n := uint32(math.Max(0, v)/maks*16777215 + 0.5)
		pix[4*i], pix[4*i+1], pix[4*i+2] =
			uint8(n>>16), uint8(n>>8), uint8(n)
		if f.body[i] {
			pix[4*i+3] = 255
		}
	}
	return &MetalField{f.W, f.H, f.S, f.w, f.h, maks, pix}
}

// Uniforms er det skuggaren treng å vita om feltet og metallet:
// uFelt (breidd, høgd, prøver per pixel, Maks), uF0 (F0 og ruheita)
// og uSyn (kamera, ljosstyrke).
func (f *MetalField) Uniforms(m MetalParams) (field, f0, view [4]float32) {
	field = [4]float32{float32(f.Fw), float32(f.Fh), float32(f.S),
		float32(f.Maks)}
	f0 = [4]float32{float32(m.F0[0]), float32(m.F0[1]),
		float32(m.F0[2]), float32(m.Roughness)}
	view = [4]float32{float32(m.Camera), float32(m.Exposure)}
	return
}

// v3 skriv ein vektor som GLSL.
func v3(v [3]float64) string {
	return fmt.Sprintf("vec3(%.9f, %.9f, %.9f)", v[0], v[1], v[2])
}

// MetalShader er fragmentskuggaren: pixel, punkt, ggx, rom, film
// og srgb frå metall.go, linje for linje. Framfor han set brukaren
// hovudet sitt: versjon, presisjon, fragTexCoord (0–1 over biletet,
// frå øvst til venstre), TEX (texture eller texture2D) og FRAG
// (fargen ut). texture0 er feltet, lese utan utjamning og utan
// gjentaking. Fargen ut er ikkje gonga med dekninga.
func MetalShader() string {
	return fmt.Sprintf(metalFrag,
		v3(lightBox), v3(lightBoxAcross), v3(lightBoxDown), v3(rimLight),
		v3(lamps[0].mot), v3(lamps[0].lighten),
		v3(lamps[1].mot), v3(lamps[1].lighten),
		roomSin, roomCos)
}

const metalFrag = `
uniform sampler2D texture0;
uniform vec4 uFelt; // breidd, hogd, prover per piksel, storste hogd
uniform vec4 uF0;   // F0, og ruheita i w
uniform vec4 uSyn;  // kamera, ljosstyrke

const vec3 KASSE = %s;
const vec3 KASSE_H = %s;
const vec3 KASSE_U = %s;
const vec3 MOTLYS = %s;
const vec3 L0 = %s;
const vec3 L0_LJOS = %s;
const vec3 L1 = %s;
const vec3 L1_LJOS = %s;
const float ROM_S = %.9f;
const float ROM_C = %.9f;

// ei prove av feltet: hogda i x, forma i y
vec2 prove(float x, float y) {
	vec2 p = vec2(clamp(x, 0.0, uFelt.x - 1.0),
		clamp(y, 0.0, uFelt.y - 1.0));
	vec4 t = TEX(texture0, (p + 0.5) / uFelt.xy);
	float n = dot(t.rgb, vec3(16711680.0, 65280.0, 255.0));
	return vec2(n / 16777215.0 * uFelt.w, t.a);
}

float mjuk(float a, float b, float v) {
	float t = clamp((v - a) / (b - a), 0.0, 1.0);
	return t * t * (3.0 - 2.0 * t);
}

vec3 rom(vec3 d, float ru) {
	float x = d.x;
	float y = d.y * ROM_C - d.z * ROM_S;
	float z = d.z;
	float grad = asin(clamp(-y, -1.0, 1.0)) * 57.295779513;
	float hm = (0.42 + 0.7 * mjuk(0.0, 70.0, grad)) * (1.0 - 0.22 * x);
	float gv = 0.11 + 0.3 * exp(min(grad, 0.0) / 22.0);
	float b = 1.0 + 60.0 * ru;
	float t = mjuk(-b, b, grad);
	vec3 c = gv * vec3(1.0, 0.88, 0.74) * (1.0 - t) +
		hm * vec3(0.93, 0.96, 1.0) * t;
	float dd = (grad + 7.0) / (5.0 + 45.0 * ru);
	float line = 1.0 - 0.78 / (1.0 + 8.0 * ru) * exp(-dd * dd);
	float lys = 0.0;
	vec3 q = vec3(x, y, z);
	float dl = dot(q, KASSE);
	if (dl > 0.05) {
		float a = dot(q, KASSE_H) / dl;
		float bb = dot(q, KASSE_U) / dl;
		float s = 0.035 + 0.9 * ru;
		float lang = mjuk(-0.36 - s, -0.36 + s, a) *
			(1.0 - mjuk(1.3 - s, 1.3 + s, a));
		lys = 7.0 / (1.0 + 6.0 * ru) * lang *
			mjuk(-0.24 - s, -0.24 + s, bb) *
			(1.0 - mjuk(0.14 - s, 0.14 + s, bb));
	}
	float dm = dot(q, MOTLYS);
	float vm = 0.99 - 0.1 * ru;
	float mot = 0.9 / (1.0 + 3.0 * ru) *
		mjuk(vm - 0.02 - 0.5 * ru, vm + 0.01, dm);
	return c * line + lys * vec3(1.0, 0.97, 0.92) +
		mot * vec3(0.8, 0.9, 1.0);
}

float ggx(vec3 n, vec3 v, vec3 l, float nv, float ru) {
	float nl = dot(n, l);
	if (nl <= 0.0) return 0.0;
	vec3 h = normalize(v + l);
	float nh = max(0.0, dot(n, h));
	float a = max(0.06, ru * ru);
	float a2 = a * a;
	float d = nh * nh * (a2 - 1.0) + 1.0;
	float D = a2 / (3.14159265359 * d * d);
	float vis = 0.5 / (nl * sqrt(nv * nv * (1.0 - a2) + a2) +
		nv * sqrt(nl * nl * (1.0 - a2) + a2));
	return D * vis * nl;
}

vec3 punkt(float gx, float gy, vec3 v) {
	float ru = uF0.w;
	vec3 n = normalize(vec3(-gx, -gy, 1.0));
	float nv = max(0.02, dot(n, v));
	vec3 e = rom(2.0 * nv * n - v, ru);
	e += ggx(n, v, L0, nv, ru) * L0_LJOS;
	e += ggx(n, v, L1, nv, ru) * L1_LJOS;
	float fr = pow(1.0 - nv, 5.0);
	float djup = 1.0 + 0.9 *
		(1.0 - mjuk(0.15, 1.1, (e.r + e.g + e.b) / 3.0));
	vec3 f0 = pow(uF0.rgb, vec3(djup));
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
	float S = uFelt.z;
	vec2 px = floor(fragTexCoord * uFelt.xy / S);
	vec3 sum = vec3(0.0);
	float sa = 0.0;
	for (int j = 0; j < 4; j++) {
		for (int i = 0; i < 4; i++) {
			if (float(i) >= S || float(j) >= S) continue;
			float x = px.x * S + float(i);
			float y = px.y * S + float(j);
			vec2 her = prove(x, y);
			if (her.y < 0.5) continue;
			float gx = (prove(x + 1.0, y).x -
				prove(x - 1.0, y).x) / 2.0;
			float gy = (prove(x, y + 1.0).x -
				prove(x, y - 1.0).x) / 2.0;
			vec3 v = vec3(0.0, 0.0, 1.0);
			if (uSyn.x > 0.0) {
				float d = uSyn.x * max(uFelt.x, uFelt.y);
				v = normalize(vec3(uFelt.x / 2.0 - x,
					uFelt.y / 2.0 - y, d - her.x));
			}
			sum += punkt(gx, gy, v);
			sa += 1.0;
		}
	}
	if (sa == 0.0) {
		FRAG = vec4(0.0);
		return;
	}
	vec3 c = film(sum / sa * uSyn.y);
	FRAG = vec4(srgb1(c.r), srgb1(c.g), srgb1(c.b), sa / (S * S));
}
`
