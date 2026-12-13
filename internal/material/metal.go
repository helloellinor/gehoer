package material

import (
	"image"
	"image/color"
	"math"
)

// Metal: same høgdefeltet som puta, men flata lyser ikkje sjølv. Ho
// speglar eit rom. Det er det som skil metall frå sukker:
//
//  1. Ingen eigen farge i skuggen: alt ein ser er spegla ljos, farga av
//     metallet (F0, spegling rett imot, i lineært ljos).
//  2. Rommet har sterk kontrast: ljos himmel, mørkt golv, ei mørk line i
//     synsranda, og ei ljoskasse øvst til venstre (ljoset i studioet).
//  3. Mot kanten, der flata vender seg bort, speglar alt metall kvitt
//     (Fresnel).
//  4. Ruheita gjer spegelbiletet uklårt; børsting dreg det ut på tvers
//     av strøka.
//
// Til slutt vert ljoset pressa saman til skjermen (filmkurve), so det
// sterkaste ljoset glør og ikkje vert flatt kvitt.

// Metals er speglinga rett imot (F0) for kvart metall, i lineært ljos.
// Dei fyrste er målte verde; dei farga er eloksert aluminium.
var Metals = map[string][3]float64{
	"gull":      {1.00, 0.71, 0.29},
	"sylv":      {0.97, 0.96, 0.92},
	"kopar":     {0.95, 0.64, 0.54},
	"bronse":    {0.80, 0.50, 0.27},
	"messing":   {0.91, 0.78, 0.42},
	"rosegull":  {0.96, 0.66, 0.60},
	"staal":     {0.56, 0.57, 0.58},
	"titan":     {0.54, 0.50, 0.45},
	"svart":     {0.14, 0.15, 0.17},
	"blaa":      {0.10, 0.34, 0.90},
	"raud":      {0.88, 0.10, 0.13},
	"groen":     {0.10, 0.62, 0.30},
	"fiolett":   {0.46, 0.22, 0.88},
	"turkis":    {0.08, 0.66, 0.70},
	"oransje":   {0.98, 0.42, 0.08},
	"rosa":      {0.95, 0.30, 0.55},
	"aluminium": {0.91, 0.92, 0.92},
}

// Finish er korleis metallet er slipt.
type Finish int

const (
	Polished Finish = iota // ein klår spegel
	Satin                  // matt: eit uklårt spegelbilete
	Brushed                // børsta bortover: strøk, ljoset drege ut
)

// MetalParams styrer metallet. Forma (Profile, Depth, Height, Smoothing, Oversample)
// er den same som for puta.
type MetalParams struct {
	Val
	F0 [3]float64 // speglinga rett imot, lineært
	// Roughness er ruheita, 0 (spegel) til 1 (heilt matt).
	Roughness float64
	// Brushing er kor sterkt metallet er børsta bortover (0: ikkje).
	Brushing float64
	// Camera er kor langt auga er frå flata, i lengste sider av biletet.
	// Nært auga ser kvart punkt frå sin vinkel, so jamvel ein flat topp
	// speglar ein overgang og ikkje éin farge. 0: infinite langt.
	Camera float64
	// Exposure gangar alt ljoset før filmkurva.
	Exposure float64
	// Emboss er eit picture like stort som forma: det som er dekt i det
	// (tal, notar), vert slege ned i metallet. Nil: ikkje noko.
	Emboss image.Image
	// EmbossDepth er kor djupt preget gjeng, i pikslar.
	EmbossDepth float64
}

// embossInto slær preget ned i høgdefeltet: skarp kant øvst, rund botn.
func (m MetalParams) embossInto(f *field) {
	b := m.Emboss.Bounds()
	S := float64(f.S)
	mask := make([]bool, f.w*f.h)
	for i := range mask {
		// midten av prøva, i pikslar i preget
		px := b.Min.X + int((float64(i%f.w)+0.5)/S)
		py := b.Min.Y + int((float64(i/f.w)+0.5)/S)
		_, _, _, a := m.Emboss.At(px, py).RGBA()
		mask[i] = a >= 0x8000 && f.body[i]
	}
	// kanten i preget er hakkete (heile pikslar): jamna ut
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
	distance := insideDistance(mask, f.w, f.h)
	f.sink = make([]float64, len(mask))
	for i, t := range distance {
		u := math.Min(t, d) / d
		f.sink[i] = math.Sqrt(1 - (1-u)*(1-u)) // ein kvartsirkel
	}
	f.sink = boxBlur(f.sink, f.w, f.h, 1)
	for i, s := range f.sink {
		f.height[i] -= d * s
	}
}

// Grunnformene: kva lekam forma vert reist til.
//
//	Button:    flat topp, kanten runda av som ein kvartsirkel
//	Hemisphere: rund heilt inn til midten (ein disk vert ei halvkule)
//	Blown:  ballongen, for stjerner og bokstavar (ingen rygg)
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

// MetalDefault er metallet namn (sjå Metals) med overflata o, som
// ein Button. Ukjent namn: ok er false.
func MetalDefault(name string, o Finish) (m MetalParams, ok bool) {
	m.F0, ok = Metals[name]
	m.Val = Standard()
	m = m.Button()
	m.Camera, m.Exposure = 2.2, 1
	m.Smoothing = 0.6 // jamnar ut hakka i avstanden, so kula vert glatt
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

// Metal gjer forma i src til metall, like stor som src.
func Metal(src image.Image, m MetalParams) *image.NRGBA {
	b := src.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	m.Hollow = false
	f := buildFieldWith(src, m.Val, false)
	if f == nil {
		return out
	}
	if m.Emboss != nil {
		m.embossInto(f)
	}
	// børstinga: fleire prøver av rommet, normalen vippa opp og ned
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

// pixel er fargen til pixel (px, py): snittet av prøvene hans.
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
		gx := (f.ved(x+1, y) - f.ved(x-1, y)) / 2
		gy := (f.ved(x, y+1) - f.ved(x, y-1)) / 2
		// retninga frå punktet mot auga, som heng over midten
		v := [3]float64{0, 0, 1}
		if m.Camera > 0 {
			d := m.Camera * float64(max(f.w, f.h))
			v = unit(float64(f.w)/2-float64(x),
				float64(f.h)/2-float64(y), d-f.ved(x, y))
		}
		c := m.sample(gx, gy, v, x, y, S, tilt)
		shade := 1.0 // nede i preget kjem mindre ljos til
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
	til := func(v float64) uint8 { // filmkurve, so sRGB
		v = film(v / sa * m.Exposure)
		return uint8(math.Min(255, srgb(v)*255+0.5))
	}
	a := uint8(sa/float64(S*S)*255 + 0.5)
	return color.NRGBA{til(sum[0]), til(sum[1]), til(sum[2]), a}
}

// punkt er ljoset (lineært) frå prøve (x, y), der høgda stig (gx, gy).
// v er retninga mot auga. Skuggaren er den vanlege for metall
// (Cook–Torrance): spegelbiletet av rommet, og for kvar lampe glansen
// GGX gjev, alt farga av Fresnel (Schlick) frå F0.
func (m MetalParams) sample(gx, gy float64, v [3]float64, x, y, S int,
	tilt []float64) [3]float64 {
	var sum [3]float64
	stroke := 0.0
	if m.Brushing > 0 { // kvart strok: ei tynn line bortover
		rad := y * 2 / S
		lang := valueNoise(float64(x)/float64(S)/70, rad)
		stroke = hashNoise(rad, 3)*0.6 + lang*0.4 - 0.5
	}
	for _, t := range tilt {
		nx, ny, nz := norm(-gx,
			-gy+m.Brushing*(0.11*t+0.09*stroke), 1)
		nv := math.Max(0.02, nx*v[0]+ny*v[1]+nz*v[2])
		// spegelstrålen R: v spegla om normalen
		rx, ry, rz := 2*nv*nx-v[0], 2*nv*ny-v[1], 2*nv*nz-v[2]
		e := room(rx, ry, rz, m.Roughness)
		for _, l := range lamps { // glansen frå kvar lampe
			g := ggx(nx, ny, nz, v, l.mot, nv, m.Roughness)
			for k := range e {
				e[k] += g * l.lighten[k]
			}
		}
		fr := math.Pow(1-nv, 5) // Fresnel: kvitt mot kanten
		// i det mørke har ljoset spegla seg fleire gonger i metallet:
		// fargen vert djupare der (gull vert raudbrunt, ikkje grått)
		deep := 1 + 0.9*(1-smoothstep(0.15, 1.1, (e[0]+e[1]+e[2])/3))
		for k := range sum {
			f0 := math.Pow(m.F0[k], deep)
			sum[k] += e[k] * (f0 + (1-f0)*fr)
		}
	}
	k := (1 + 0.1*m.Brushing*stroke) / float64(len(tilt))
	return [3]float64{sum[0] * k, sum[1] * k, sum[2] * k}
}

// Ljoskassa heng øvst til venstre, som ljoset til puta; motljoset er ei
// smal kald stripe nede til høgre.
var (
	lightBox       = unit(-0.45, -0.6, 0.66)
	lightBoxAcross = unit(0.66, 0, 0.45)    // bortover kassa
	lightBoxDown   = unit(-0.27, 0.8, 0.54) // nedover kassa
	rimLight       = unit(0.7, 0.62, 0.2)
)

// lampe er eit ljos langt borte: retninga mot det, og ljoset.
type lamp struct{ mot, lighten [3]float64 }

var lamps = []lamp{
	{lightBox, [3]float64{1.5, 1.45, 1.35}}, // hovudljoset
	{unit(0.6, -0.45, 0.66), [3]float64{0.3, 0.33, 0.4}},
}

// ggx er glansen frå ei lampe i retninga l på ei flate med normalen n,
// sett frå v: fordelinga D (GGX) gonger skygginga (Smith), gonger n·l.
func ggx(nx, ny, nz float64, v, l [3]float64, nv, rough float64) float64 {
	nl := nx*l[0] + ny*l[1] + nz*l[2]
	if nl <= 0 {
		return 0
	}
	hx, hy, hz := norm(v[0]+l[0], v[1]+l[1], v[2]+l[2])
	nh := math.Max(0, nx*hx+ny*hy+nz*hz)
	a := math.Max(0.06, rough*rough) // lampa har ein viss storleik
	a2 := a * a
	d := nh*nh*(a2-1) + 1
	D := a2 / (math.Pi * d * d)
	vis := 0.5 / (nl*math.Sqrt(nv*nv*(1-a2)+a2) +
		nv*math.Sqrt(nl*nl*(1-a2)+a2))
	return D * vis * nl
}

// romhall er kor mykje studioet hallar mot oss: ei flate som vender
// rett mot auga speglar låg himmel, ikkje synsranda.
var roomSin, roomCos = math.Sincos(14 * math.Pi / 180)

// rom er ljoset (lineært) som kjem frå retninga (x, y, z) i studioet:
// x til høgre, y nedover, z mot oss. ru gjer alle kantar mjukare, som
// ei ru flate ser dei.
func room(x, y, z, rough float64) [3]float64 {
	y = y*roomCos - z*roomSin
	grad := math.Asin(math.Max(-1, math.Min(1, -y))) * 180 / math.Pi
	// himmelen: ljosare oppover, og litt ljosare på ljossida
	hm := (0.42 + 0.7*smoothstep(0, 70, grad)) * (1 - 0.22*x)
	// golvet: mørkare nedover, varmt, aldri heilt svart
	gv := 0.11 + 0.3*math.Exp(math.Min(grad, 0)/22)
	b := 1 + 60*rough // kor brei overgangen i synsranda er
	t := smoothstep(-b, b, grad)
	c := [3]float64{
		gv*1.00*(1-t) + hm*0.93*t,
		gv*0.88*(1-t) + hm*0.96*t,
		gv*0.74*(1-t) + hm*1.00*t,
	}
	// den mørke lina like under synsranda: breiare og veikare når ru
	d := (grad + 7) / (5 + 45*rough)
	line := 1 - 0.78/(1+8*rough)*math.Exp(-d*d)
	// ljoskassa: ein firkant med mjuke kantar kring kasse
	light := 0.0
	if dl := x*lightBox[0] + y*lightBox[1] + z*lightBox[2]; dl > 0.05 {
		a := (x*lightBoxAcross[0] + y*lightBoxAcross[1] + z*lightBoxAcross[2]) / dl
		bb := (x*lightBoxDown[0] + y*lightBoxDown[1] + z*lightBoxDown[2]) / dl
		s := 0.035 + 0.9*rough
		// lang bortover til høgre: ei jamn stripe langs heile
		// overkanten på ein knapp, ikkje ein flekk som smalnar
		lang := smoothstep(-0.36-s, -0.36+s, a) *
			(1 - smoothstep(1.3-s, 1.3+s, a))
		// nedkanten held seg unna den flate toppen
		light = 7 / (1 + 6*rough) * lang *
			smoothstep(-0.24-s, -0.24+s, bb) *
			(1 - smoothstep(0.14-s, 0.14+s, bb))
	}
	// motljoset
	dm := x*rimLight[0] + y*rimLight[1] + z*rimLight[2]
	vm := 0.99 - 0.1*rough
	mot := 0.9 / (1 + 3*rough) * smoothstep(vm-0.02-0.5*rough, vm+0.01, dm)
	for k := range c {
		c[k] = c[k]*line + light*[3]float64{1, 0.97, 0.92}[k] +
			mot*[3]float64{0.8, 0.9, 1}[k]
	}
	return c
}

func unit(x, y, z float64) [3]float64 {
	x, y, z = norm(x, y, z)
	return [3]float64{x, y, z}
}

// mjuk er ein mjuk overgang frå 0 ved a til 1 ved b.
func smoothstep(a, b, v float64) float64 {
	t := math.Max(0, math.Min(1, (v-a)/(b-a)))
	return t * t * (3 - 2*t)
}

// hakk er fast støy i 0–1 for heile tal.
func hashNoise(a, b int) float64 {
	n := uint32(a*374761393+b*668265263) ^ 0x5bd1e995
	n = (n ^ n>>13) * 1274126177
	return float64((n^n>>16)&0xffff) / 0xffff
}

// stoey er mjuk støy langs u, ei ny rekkje for kvar rad.
func valueNoise(u float64, rad int) float64 {
	i := int(math.Floor(u))
	t := u - float64(i)
	t = t * t * (3 - 2*t)
	return hashNoise(i, rad)*(1-t) + hashNoise(i+1, rad)*t
}

// film pressar lineært ljos saman til 0–1 (ACES-tilnærminga til
// Narkowicz): mørkt held seg mørkt, sterkt ljos glør mot kvitt.
func film(v float64) float64 {
	v *= 0.8
	return math.Max(0, math.Min(1,
		v*(2.51*v+0.03)/(v*(2.43*v+0.59)+0.14)))
}

// srgb kodar lineært ljos for skjermen.
func srgb(v float64) float64 {
	if v <= 0.0031308 {
		return 12.92 * v
	}
	return 1.055*math.Pow(v, 1/2.4) - 0.055
}
