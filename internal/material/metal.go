package material

import (
	"image"
	"image/color"
	"math"
)

// Metal: the same height field as the cushion, but the surface gives no
// light of its own. It mirrors a room. That is what tells metal from candy:
//
//  1. No colour of its own in the shade: all one sees is mirrored light,
//     tinted by the metal (F0, the reflectance head-on, in linear light).
//  2. The room has strong contrast: a light sky, a dark floor, a dark
//     line at the horizon, and a light box up to the left (the studio's light).
//  3. Towards the edge, where the surface turns away, every metal mirrors
//     white (Fresnel).
//  4. Roughness blurs the mirror image; brushing draws it out across the
//     strokes.
//
// Last the light is pressed into the screen's range (a film curve), so
// the strongest light glows and does not go flat white.

// Metals is the reflectance head-on (F0) of each metal, in linear light.
// The first are measured values; the coloured ones are anodised aluminium.
var Metals = map[string][3]float64{
	"gold":      {1.00, 0.71, 0.29},
	"silver":      {0.97, 0.96, 0.92},
	"copper":     {0.95, 0.64, 0.54},
	"bronze":    {0.80, 0.50, 0.27},
	"brass":   {0.91, 0.78, 0.42},
	"rosegold":  {0.96, 0.66, 0.60},
	"steel":     {0.56, 0.57, 0.58},
	"titanium":     {0.54, 0.50, 0.45},
	"black":     {0.14, 0.15, 0.17},
	"blue":      {0.10, 0.34, 0.90},
	"red":      {0.88, 0.10, 0.13},
	"green":     {0.10, 0.62, 0.30},
	"violet":   {0.46, 0.22, 0.88},
	"turquoise":    {0.08, 0.66, 0.70},
	"orange":   {0.98, 0.42, 0.08},
	"pink":      {0.95, 0.30, 0.55},
	"aluminium": {0.91, 0.92, 0.92},
}

// Finish is how the metal is ground.
type Finish int

const (
	Polished Finish = iota // a clear mirror
	Satin                  // matt: a blurred mirror image
	Brushed                // brushed across: strokes, the light drawn out
)

// MetalParams steers the metal. The shape (Profile, Depth, Height,
// Smoothing, Oversample) is the same as for the cushion.
type MetalParams struct {
	Params
	F0 [3]float64 // the reflectance head-on, linear
	// Roughness, from 0 (a mirror) to 1 (fully matt).
	Roughness float64
	// Brushing is how strongly the metal is brushed across (0: not).
	Brushing float64
	// Camera is how far the eye is from the surface, in longest sides of the
	// picture. A near eye sees each point from its own angle, so even a flat
	// top mirrors a gradient and not one colour. 0: infinitely far.
	Camera float64
	// Exposure multiplies all the light before the film curve.
	Exposure float64
	// Emboss is a picture as large as the shape: what is covered in it
	// (digits, notes) is struck down into the metal. Nil: nothing.
	Emboss image.Image
	// EmbossDepth is how deep the embossing goes, in pixels.
	EmbossDepth float64
}

// embossInto strikes the embossing down into the height field: a sharp
// edge at the top, a round bottom.
func (m MetalParams) embossInto(f *field) {
	b := m.Emboss.Bounds()
	S := float64(f.S)
	mask := make([]bool, f.w*f.h)
	for i := range mask {
		// the middle of the sample, in pixels of the embossing
		px := b.Min.X + int((float64(i%f.w)+0.5)/S)
		py := b.Min.Y + int((float64(i/f.w)+0.5)/S)
		_, _, _, a := m.Emboss.At(px, py).RGBA()
		mask[i] = a >= 0x8000 && f.body[i]
	}
	// the embossing's edge is jagged (whole pixels): smoothed
	r := int(S / 2)
	smoothstep := make([]float64, len(mask))
	for i, inne := range mask {
		if inne {
			smoothstep[i] = 1
		}
	}
	smoothstep = boxBlur(boxBlur(smoothstep, f.w, f.h, r), f.w, f.h, r)
	for i := range mask {
		mask[i] = smoothstep[i] >= 0.5
	}
	d := math.Max(1, m.EmbossDepth*S)
	distance := InsideDistance(mask, f.w, f.h)
	f.sink = make([]float64, len(mask))
	for i, t := range distance {
		u := math.Min(t, d) / d
		f.sink[i] = math.Sqrt(1 - (1-u)*(1-u)) // a quarter circle
	}
	f.sink = boxBlur(f.sink, f.w, f.h, 1)
	for i, s := range f.sink {
		f.height[i] -= d * s
	}
}

// The basic bodies: what the shape is raised into.
//
// Button:     a flat top, the edge rounded off as a quarter circle
// Hemisphere: round all the way in (a disc becomes a hemisphere)
// Blown:      the balloon, for stars and letters (no ridge)
func (m MetalParams) Button() MetalParams {
	m.Profile, m.Depth, m.Height = Sphere, 0.24, 1
	return m
}

func (m MetalParams) Hemisphere() MetalParams {
	m.Profile, m.Depth, m.Height = Sphere, 1, 1
	return m
}

func (m MetalParams) Blown() MetalParams {
	m.Profile, m.Height = Balloon, 1
	return m
}

// MetalDefault is the metal named name (see Metals) with the finish o,
// as a Button. An unknown name: ok is false.
func MetalDefault(name string, o Finish) (m MetalParams, ok bool) {
	m.F0, ok = Metals[name]
	m.Params = Default()
	m = m.Button()
	m.Camera, m.Exposure = 2.2, 1
	m.Smoothing = 0.6 // smooths the steps of the distance, so the ball is even
	switch o {
	case Polished:
		m.Roughness = 0.04
	case Satin:
		m.Roughness = 0.38
	case Brushed:
		m.Roughness, m.Brushing = 0.16, 1
	}
	return m, ok
}

// Metal turns the shape in src into metal, as large as src.
func Metal(src image.Image, m MetalParams) *image.NRGBA {
	b := src.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	m.Hollow = false
	f := buildFieldWith(src, m.Params, false)
	if f == nil {
		return out
	}
	if m.Emboss != nil {
		m.embossInto(f)
	}
	// brushing: several samples of the room, the normal tilted up and down
	tilt := []float64{0}
	if m.Brushing > 0 {
		tilt = []float64{-1, -0.72, -0.45, -0.2, 0, 0.2, 0.45, 0.72, 1}
	}
	for py := 0; py < f.H; py++ {
		for px := 0; px < f.W; px++ {
			out.SetNRGBA(px, py, m.pixel(f, px, py, tilt))
		}
	}
	return out
}

// pixel is the colour of pixel (px, py): the mean of its samples.
func (m MetalParams) pixel(f *field, px, py int,
	tilt []float64) color.NRGBA {
	S := f.S
	var sum [3]float64
	sa := 0.0
	for i := 0; i < S*S; i++ {
		x, y := px*S+i%S, py*S+i/S
		if !f.body[y*f.w+x] {
			continue
		}
		gx := (f.at(x+1, y) - f.at(x-1, y)) / 2
		gy := (f.at(x, y+1) - f.at(x, y-1)) / 2
		// the direction from the point towards the eye, which hangs over the middle
		v := [3]float64{0, 0, 1}
		if m.Camera > 0 {
			d := m.Camera * float64(max(f.w, f.h))
			v = unit(float64(f.w)/2-float64(x),
				float64(f.h)/2-float64(y), d-f.at(x, y))
		}
		c := m.sample(gx, gy, v, x, y, S, tilt)
		shade := 1.0 // down in the embossing less light arrives
		if f.sink != nil {
			shade = 1 - 0.45*f.sink[y*f.w+x]
		}
		for k := range sum {
			sum[k] += c[k] * shade
		}
		sa++
	}
	if sa == 0 {
		return color.NRGBA{}
	}
	encode := func(v float64) uint8 { // the film curve, then sRGB
		v = film(v / sa * m.Exposure)
		return uint8(math.Min(255, srgb(v)*255+0.5))
	}
	a := uint8(sa/float64(S*S)*255 + 0.5)
	return color.NRGBA{encode(sum[0]), encode(sum[1]), encode(sum[2]), a}
}

// sample is the light (linear) from sample (x, y), where the height rises
// by (gx, gy). v is the direction towards the eye. The shading is the
// usual one for metal (Cook–Torrance): the room's mirror image, and for
// each lamp the gloss GGX gives, all tinted by Fresnel (Schlick) from F0.
func (m MetalParams) sample(gx, gy float64, v [3]float64, x, y, S int,
	tilt []float64) [3]float64 {
	var sum [3]float64
	stroke := 0.0
	if m.Brushing > 0 { // each stroke: a thin line across
		row := y * 2 / S
		along := valueNoise(float64(x)/float64(S)/70, row)
		stroke = hashNoise(row, 3)*0.6 + along*0.4 - 0.5
	}
	for _, t := range tilt {
		nx, ny, nz := norm(-gx,
			-gy+m.Brushing*(0.11*t+0.09*stroke), 1)
		nv := math.Max(0.02, nx*v[0]+ny*v[1]+nz*v[2])
		// the mirrored ray R: v mirrored about the normal
		rx, ry, rz := 2*nv*nx-v[0], 2*nv*ny-v[1], 2*nv*nz-v[2]
		e := room(rx, ry, rz, m.Roughness)
		for _, l := range lamps { // the gloss from each lamp
			g := ggx(nx, ny, nz, v, l.dir, nv, m.Roughness)
			for k := range e {
				e[k] += g * l.light[k]
			}
		}
		fr := math.Pow(1-nv, 5) // Fresnel: white towards the edge
		// in the dark the light has been mirrored several times in the metal:
		// the colour grows deeper there (gold goes red-brown, not grey)
		deep := 1 + 0.9*(1-smoothstep(0.15, 1.1, (e[0]+e[1]+e[2])/3))
		for k := range sum {
			f0 := math.Pow(m.F0[k], deep)
			sum[k] += e[k] * (f0 + (1-f0)*fr)
		}
	}
	k := (1 + 0.1*m.Brushing*stroke) / float64(len(tilt))
	return [3]float64{sum[0] * k, sum[1] * k, sum[2] * k}
}

// The light box hangs up to the left, as the cushion's light does; the
// rim light is a narrow cold strip down to the right.
var (
	lightBox       = unit(-0.45, -0.6, 0.66)
	lightBoxAcross = unit(0.66, 0, 0.45)    // across the box
	lightBoxDown   = unit(-0.27, 0.8, 0.54) // down the box
	rimLight       = unit(0.7, 0.62, 0.2)
)

// lamp is a light far away: the direction towards it, and its light.
type lamp struct{ dir, light [3]float64 }

var lamps = []lamp{
	{lightBox, [3]float64{1.5, 1.45, 1.35}}, // the main light
	{unit(0.6, -0.45, 0.66), [3]float64{0.3, 0.33, 0.4}},
}

// ggx is the gloss from a lamp in direction l on a surface with normal n,
// seen from v: the distribution D (GGX) times the shadowing (Smith), times n·l.
func ggx(nx, ny, nz float64, v, l [3]float64, nv, rough float64) float64 {
	nl := nx*l[0] + ny*l[1] + nz*l[2]
	if nl <= 0 {
		return 0
	}
	hx, hy, hz := norm(v[0]+l[0], v[1]+l[1], v[2]+l[2])
	nh := math.Max(0, nx*hx+ny*hy+nz*hz)
	a := math.Max(0.06, rough*rough) // the lamp has some size
	a2 := a * a
	d := nh*nh*(a2-1) + 1
	D := a2 / (math.Pi * d * d)
	vis := 0.5 / (nl*math.Sqrt(nv*nv*(1-a2)+a2) +
		nv*math.Sqrt(nl*nl*(1-a2)+a2))
	return D * vis * nl
}

// The room's tilt is how far the studio leans towards us: a surface facing
// the eye mirrors low sky, not the horizon.
var roomSin, roomCos = math.Sincos(14 * math.Pi / 180)

// room is the light (linear) that comes from direction (x, y, z) in the
// studio: x right, y down, z towards us. rough softens every edge, as a
// rough surface sees them.
func room(x, y, z, rough float64) [3]float64 {
	y = y*roomCos - z*roomSin
	deg := math.Asin(math.Max(-1, math.Min(1, -y))) * 180 / math.Pi
	// the sky: lighter upwards, and a little lighter on the lit side
	sky := (0.42 + 0.7*smoothstep(0, 70, deg)) * (1 - 0.22*x)
	// the floor: darker downwards, warm, never quite black
	floor := 0.11 + 0.3*math.Exp(math.Min(deg, 0)/22)
	b := 1 + 60*rough // how wide the blend at the horizon is
	t := smoothstep(-b, b, deg)
	c := [3]float64{
		floor*1.00*(1-t) + sky*0.93*t,
		floor*0.88*(1-t) + sky*0.96*t,
		floor*0.74*(1-t) + sky*1.00*t,
	}
	// the dark line just under the horizon: wider and weaker when rough
	d := (deg + 7) / (5 + 45*rough)
	line := 1 - 0.78/(1+8*rough)*math.Exp(-d*d)
	// the light box: a rectangle with soft edges round lightBox
	light := 0.0
	if dl := x*lightBox[0] + y*lightBox[1] + z*lightBox[2]; dl > 0.05 {
		a := (x*lightBoxAcross[0] + y*lightBoxAcross[1] + z*lightBoxAcross[2]) / dl
		bb := (x*lightBoxDown[0] + y*lightBoxDown[1] + z*lightBoxDown[2]) / dl
		s := 0.035 + 0.9*rough
		// long across to the right: an even strip along the whole upper
		// edge of a button, not a spot that narrows
		strip := smoothstep(-0.36-s, -0.36+s, a) *
			(1 - smoothstep(1.3-s, 1.3+s, a))
		// the lower edge keeps clear of the flat top
		light = 7 / (1 + 6*rough) * strip *
			smoothstep(-0.24-s, -0.24+s, bb) *
			(1 - smoothstep(0.14-s, 0.14+s, bb))
	}
	// the rim light
	dm := x*rimLight[0] + y*rimLight[1] + z*rimLight[2]
	vm := 0.99 - 0.1*rough
	rim := 0.9 / (1 + 3*rough) * smoothstep(vm-0.02-0.5*rough, vm+0.01, dm)
	for k := range c {
		c[k] = c[k]*line + light*[3]float64{1, 0.97, 0.92}[k] +
			rim*[3]float64{0.8, 0.9, 1}[k]
	}
	return c
}

func unit(x, y, z float64) [3]float64 {
	x, y, z = norm(x, y, z)
	return [3]float64{x, y, z}
}

// smoothstep is a soft blend from 0 at a to 1 at b.
func smoothstep(a, b, v float64) float64 {
	t := math.Max(0, math.Min(1, (v-a)/(b-a)))
	return t * t * (3 - 2*t)
}

// hashNoise is fixed noise in 0–1 for whole numbers.
func hashNoise(a, b int) float64 {
	n := uint32(a*374761393+b*668265263) ^ 0x5bd1e995
	n = (n ^ n>>13) * 1274126177
	return float64((n^n>>16)&0xffff) / 0xffff
}

// valueNoise is soft noise along u, a new series for each row.
func valueNoise(u float64, row int) float64 {
	i := int(math.Floor(u))
	t := u - float64(i)
	t = t * t * (3 - 2*t)
	return hashNoise(i, row)*(1-t) + hashNoise(i+1, row)*t
}

// film presses linear light into 0–1 (Narkowicz's ACES approximation):
// dark stays dark, strong light glows towards white.
func film(v float64) float64 {
	v *= 0.8
	return math.Max(0, math.Min(1,
		v*(2.51*v+0.03)/(v*(2.43*v+0.59)+0.14)))
}

// srgb encodes linear light for the screen.
func srgb(v float64) float64 {
	if v <= 0.0031308 {
		return 12.92 * v
	}
	return 1.055*math.Pow(v, 1/2.4) - 0.055
}
