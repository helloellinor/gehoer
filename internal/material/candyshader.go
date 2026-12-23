package material

import (
	"fmt"
	"image/color"
	"math"

	"gehoer/internal/bake"
	"gehoer/internal/look"
	"gehoer/internal/threads"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The candy drawn by the graphics card (Sak 205, Sak 238): the same
// sums as sugarPixels, for each pixel on the screen, so no picture is
// painted first and the shape is sharp at every size. Ball and star
// are reckoned in the shader; heart, flame, cog and note are read from
// a map of each shape (shapeField). Metal is painted as before.

// sugarFrag is the fragment shader. Its texture coordinate is the
// place in the 128 × 128 square sugarPixels paints, from its top left.
const sugarFrag = `
uniform vec4 uCol;   // the candy's colour
uniform vec4 uKind;  // x: 0 ball, 1 a map, 2 star; y: filled; z: night;
                     // w: how deep it puffs, in R
uniform vec4 uTint;  // drawSugar's tint
uniform float uStep; // square pixels to one screen pixel
uniform sampler2D texture0; // the shape's distances (shapeField)

const float R = 64.0 * 0.86;
const vec2 C = vec2(64.0, 64.0);

// a corner of the star: every other one half as far out
vec2 corner(int i, float rad) {
	float r = mod(float(i), 2.0) == 1.0 ? rad * 0.5 : rad;
	float a = -1.5707963 + float(i) * 0.62831853;
	return C + r * vec2(cos(a), sin(a));
}

// the star: a ten-cornered polygon, its corners rounded
float starD(vec2 p) {
	float round = R * 0.1;
	p.y += R * 0.05;
	float d = 1e9;
	bool inside = false;
	for (int i = 0; i < 10; i++) {
		vec2 b = corner(i, R - round);
		vec2 a = corner(i == 0 ? 9 : i - 1, R - round);
		vec2 e = b - a;
		float t = clamp(dot(p - a, e) / dot(e, e), 0.0, 1.0);
		d = min(d, length(p - a - t * e));
		if ((a.y > p.y) != (b.y > p.y) &&
			p.x < a.x + (p.y - a.y) / (b.y - a.y) * e.x) {
			inside = !inside;
		}
	}
	return (inside ? -d : d) - round;
}

// the shape's distance to its edge, measured once over the whole shape
// as sugarPixels measures it (shapeField), sixteen bits in red and
// green: from -4 to 44 square pixels
float shapeMap(vec2 p) {
	vec4 v = TEX(texture0, p / 128.0);
	float u = (floor(v.r * 255.0 + 0.5) * 256.0 +
		floor(v.g * 255.0 + 0.5)) / 65535.0;
	return u * 48.0 - 4.0;
}

// sd: the signed distance to the shape's edge, negative inside
float sd(vec2 p) {
	if (uKind.x > 1.5) return starD(p);
	if (uKind.x > 0.5) return -shapeMap(p);
	return length(p - C) - R;
}

float depth() {
	if (uKind.y < 0.5) return R * 0.2 / 2.0; // an empty rim: a tube
	return R * uKind.w;
}

// height of the cushion: a quarter circle up from the edge. An empty
// one's rim is all within its width of the edge.
float height(vec2 p) {
	float t = -sd(p);
	if (uKind.y < 0.5) t = min(t, R * 0.2 - t);
	if (t <= 0.0) return 0.0;
	float dp = depth();
	float u = min(t, dp) / dp;
	return dp * sqrt(1.0 - (1.0 - u) * (1.0 - u));
}

vec3 lighten(vec3 c, float k) { return c + (1.0 - c) * k; }
vec3 darken(vec3 c, float k) { return c * (1.0 - k); }

// ramp through the four shades at 0, 0.35, 0.75 and 1
vec3 shade(float t) {
	vec3 c = uCol.rgb;
	vec3 s0 = darken(c, 0.42);
	vec3 s1 = darken(c, 0.12);
	vec3 s3 = lighten(c, 0.3);
	t = clamp(t, 0.0, 1.0);
	if (t <= 0.35) return mix(s0, s1, t / 0.35);
	if (t <= 0.75) return mix(s1, c, (t - 0.35) / 0.4);
	return mix(c, s3, (t - 0.75) / 0.25);
}

// one sample: premultiplied colour and coverage
vec4 sample1(vec2 p) {
	float t = -sd(p);
	if (t < 0.0) return vec4(0.0);
	if (uKind.y < 0.5 && t >= R * 0.2) { // the glass inside
		if (uKind.z > 0.5) {
			return vec4(darken(uCol.rgb, 0.7) * 0.4, 0.4);
		}
		return vec4(lighten(uCol.rgb, 0.82) * 0.5, 0.5);
	}
	vec2 ex = vec2(0.25, 0.0); // one of sugarPixels' samples
	vec2 ey = vec2(0.0, 0.25);
	float gx = (height(p + ex) - height(p - ex)) / 0.5;
	float gy = (height(p + ey) - height(p - ey)) / 0.5;
	vec3 n = normalize(vec3(-gx, -gy, 1.0));
	vec3 l = normalize(vec3(-0.45, -0.6, 0.66)); // top left, to us
	vec3 h = normalize(l + vec3(0.0, 0.0, 1.0));
	float diffuse = max(0.0, dot(n, l));
	float spec = pow(max(0.0, dot(n, h)), 60.0);
	vec3 col = shade(diffuse);
	float back = max(0.0, n.y) * (1.0 - n.z) * 0.22; // from below
	col += (1.0 - col) * (spec * 0.85 + back);
	return vec4(col, 1.0);
}

void main() {
	vec2 p = fragTexCoord;
	vec4 sum = vec4(0.0);
	for (int sy = 0; sy < 4; sy++) {
		for (int sx = 0; sx < 4; sx++) {
			vec2 o = (vec2(float(sx), float(sy)) + 0.5) / 4.0 - 0.5;
			sum += sample1(p + o * uStep);
		}
	}
	float a = sum.a / 16.0;
	if (a <= 0.0) discard;
	vec3 rgb = min(sum.rgb / 16.0 / a, vec3(1.0));
	FRAG = vec4(rgb, a) * uTint;
}
`

// sugarShaderOn: the shader draws the candy it can. Off, it is all
// painted as before: to compare the two (cmd/preview, PREVIEW_CANDY).
var sugarShaderOn = true

// sugarScreenPx is screen pixels to a canvas unit; 0: the game's own
// camera (puffPx). A sheet drawn straight into a picture sets 1.
var sugarScreenPx float32

// RenderSugarCompare writes a sheet to path: each shape the shader
// draws, painted as before on the left of each pair and by the
// shader on the right, full and empty, large; and small ones under.
func RenderSugarCompare(path string) {
	cols := []rl.Color{look.Wrong, look.Star, look.Right, look.Blue}
	shapes := []SugarKey{{}, {Heart: true}, {Star: true},
		{Flame: true}, {Flame: true, Core: true}, {Gear: true},
		{Gear: true, Hub: true}, {Note: true}, {Note: true, Flags: 1},
		{Note: true, Flags: 3}}
	var keys []SugarKey
	for _, c := range cols {
		for _, s := range shapes {
			for _, filled := range []bool{true, false} {
				k := s
				k.Colour, k.Filled = c, filled
				keys = append(keys, k)
			}
		}
	}
	// the painted ones are worked out on threads: wait for them all
	for ready := false; !ready; {
		ready = true
		for _, k := range keys {
			if SugarTexture(k).ID == 0 {
				ready = false
			}
			if mapped(k) && shapeField(k).ID == 0 {
				ready = false // and the shader's maps
			}
		}
	}
	const cell = 150
	w := int32(cell * 2 * len(shapes) * 2)
	h := int32(cell*len(cols) + cell/2)
	rt := rl.LoadRenderTexture(w, h)
	defer rl.UnloadRenderTexture(rt)
	rl.BeginTextureMode(rt)
	rl.ClearBackground(look.Background)
	sugarScreenPx = 1 // the sheet is its own pixels
	defer func() { sugarScreenPx = 0 }()
	for i, k := range keys {
		pair := i % (len(shapes) * 2)
		x := float32(pair*2*cell) + cell/2
		y := float32(i/(len(shapes)*2)*cell) + cell/2
		for side, on := range []bool{false, true} {
			sugarShaderOn = on
			DrawSugar(x+float32(side*cell), y, 60, k, rl.White)
		}
	}
	for side, on := range []bool{false, true} { // small, as on screen
		sugarShaderOn = on
		for i := range 6 {
			x := float32(40+side*600) + float32(i)*40
			DrawSugar(x, float32(h)-cell/4, 14, keys[i], rl.White)
		}
	}
	sugarShaderOn = true
	rl.EndTextureMode()
	img := rl.LoadImageFromTexture(rt.Texture)
	rl.ImageFlipVertical(img)
	rl.ExportImage(*img, path)
	rl.UnloadImage(img)
}

// fieldTex are the shapes' distance maps once made (shapeField), by
// the shape alone (shapeOnly).
var fieldTex = map[SugarKey]rl.Texture2D{}

// shapeOnly is key without what the map does not hang on: colour,
// filled or empty, light or dark.
func shapeOnly(key SugarKey) SugarKey {
	return SugarKey{Heart: key.Heart, Flame: key.Flame,
		Core: key.Core, Gear: key.Gear, Hub: key.Hub,
		Note: key.Note, Flags: key.Flags}
}

// shapeField is the shape's distance to its edge at each of
// sugarPixels' samples, 512 × 512, measured as sugarPixels measures
// it: over the whole shape, inside and out. One map for every colour
// and size; 0 till it is worked out (bake.Later).
func shapeField(key SugarKey) rl.Texture2D {
	key = shapeOnly(key)
	if t, ok := fieldTex[key]; ok {
		return t
	}
	const n = sugarN
	name := "heart-field" // the name it was baked under first
	if !key.Heart {
		f := look.Fingerprint(14695981039346656037)
		f.Text(key.bakeName())
		name = fmt.Sprintf("field-%x", uint64(f))
	}
	name = MarkMetal(name)
	if t := bake.Texture(name, n, n); t.ID != 0 { // baked: read in C
		return keepField(key, t)
	}
	px := bake.Later(name, n, n, func() []color.RGBA {
		s := float64(sugarPx)
		in, out := make([]bool, n*n), make([]bool, n*n)
		threads.For(n, func(_, lo, hi int) { // a kernel: rows
			for y := lo; y < hi; y++ {
				fy := (float64(y) + 0.5) / sugarSS
				for x := range n {
					fx := (float64(x) + 0.5) / sugarSS
					i := y*n + x
					in[i] = InShape(key, fx, fy, s, 1)
					out[i] = !in[i]
				}
			}
		})
		di, do := insideDistance(in, n), insideDistance(out, n)
		pix := make([]color.RGBA, n*n)
		for i := range pix {
			d := (di[i] - do[i]) / sugarSS // in square pixels
			u := math.Max(0, math.Min(1, (d+4)/48))
			v := uint16(u*65535 + 0.5)
			pix[i] = color.RGBA{uint8(v >> 8), uint8(v), 0, 255}
		}
		return pix
	})
	if px == nil {
		return rl.Texture2D{}
	}
	return keepField(key, bake.PixelTexture(n, n, px))
}

// keepField sets the map t up to be read and keeps it for key.
func keepField(key SugarKey, t rl.Texture2D) rl.Texture2D {
	// each sample read as it is: blending the two bytes would be wrong
	rl.SetTextureFilter(t, rl.FilterPoint)
	rl.SetTextureWrap(t, rl.WrapClamp)
	fieldTex[key] = t
	return t
}

// mapped reports whether the shader reads key's shape from a map
// (shapeField): all but the ball and the star, which it reckons.
func mapped(key SugarKey) bool {
	return key.Heart || key.Flame || key.Gear || key.Note
}

// sugarByShader reports whether key is a shape the shader draws: a
// candy ball, heart, star, flame, cog or note, full or empty. Metal
// is painted.
func sugarByShader(key SugarKey) bool {
	return !key.Metal && key.Satin == "" && !key.Emboss
}

// sugarDepth is how deep the shape puffs up, in its radius: a ball is
// a sphere, the others are puffed less (sugarPixels' depth).
func sugarDepth(key SugarKey) float32 {
	switch {
	case key.Heart:
		return 0.62
	case key.Star:
		return 0.42
	case key.Flame:
		return 0.5
	case key.Gear:
		return 0.22
	case key.Note:
		return 0.16
	}
	return 1
}

// sugarUniforms are the shader's values for key and tint, drawn size
// pixels wide on the screen: colour, kind, tint, and the step.
func sugarUniforms(key SugarKey, tint rl.Color, size float32) (
	col, kind, tnt [4]float32, step float32) {
	f := func(c rl.Color) [4]float32 {
		return [4]float32{float32(c.R) / 255, float32(c.G) / 255,
			float32(c.B) / 255, float32(c.A) / 255}
	}
	col, tnt = f(key.Colour), f(tint)
	switch {
	case key.Star:
		kind[0] = 2
	case mapped(key):
		kind[0] = 1
	}
	kind[3] = sugarDepth(key)
	if key.Filled {
		kind[1] = 1
	}
	if key.Night {
		kind[2] = 1
	}
	step = float32(sugarPx) / float32(math.Max(1, float64(size)))
	return
}
