package material

import (
	"image"
	"image/color"
	"math"
)

// Metall: same høgdefeltet som puta, men flata lyser ikkje sjølv. Ho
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

// Metallar er speglinga rett imot (F0) for kvart metall, i lineært ljos.
// Dei fyrste er målte verde; dei farga er eloksert aluminium.
var Metallar = map[string][3]float64{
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

// Overflate er korleis metallet er slipt.
type Overflate int

const (
	Polert  Overflate = iota // ein klår spegel
	Satin                    // matt: eit uklårt spegelbilete
	Boersta                  // børsta bortover: strøk, ljoset drege ut
)

// MetallVal styrer metallet. Forma (Profil, Djupn, Hoegd, Utjamn, Overs)
// er den same som for puta.
type MetallVal struct {
	Val
	F0 [3]float64 // speglinga rett imot, lineært
	// Ru er ruheita, 0 (spegel) til 1 (heilt matt).
	Ru float64
	// Boerste er kor sterkt metallet er børsta bortover (0: ikkje).
	Boerste float64
	// Kamera er kor langt auga er frå flata, i lengste sider av biletet.
	// Nært auga ser kvart punkt frå sin vinkel, so jamvel ein flat topp
	// speglar ein overgang og ikkje éin farge. 0: uendeleg langt.
	Kamera float64
	// Ljosstyrke gangar alt ljoset før filmkurva.
	Ljosstyrke float64
	// Preg er eit bilete like stort som forma: det som er dekt i det
	// (tal, notar), vert slege ned i metallet. Nil: ikkje noko.
	Preg image.Image
	// PregDjupn er kor djupt preget gjeng, i pikslar.
	PregDjupn float64
}

// pregInn slær preget ned i høgdefeltet: skarp kant øvst, rund botn.
func (m MetallVal) pregInn(f *felt) {
	b := m.Preg.Bounds()
	S := float64(f.S)
	maske := make([]bool, f.w*f.h)
	for i := range maske {
		// midten av prøva, i pikslar i preget
		px := b.Min.X + int((float64(i%f.w)+0.5)/S)
		py := b.Min.Y + int((float64(i/f.w)+0.5)/S)
		_, _, _, a := m.Preg.At(px, py).RGBA()
		maske[i] = a >= 0x8000 && f.kropp[i]
	}
	// kanten i preget er hakkete (heile pikslar): jamna ut
	r := int(S / 2)
	mjuk := make([]float64, len(maske))
	for i, inne := range maske {
		if inne {
			mjuk[i] = 1
		}
	}
	mjuk = boksUtjamn(boksUtjamn(mjuk, f.w, f.h, r), f.w, f.h, r)
	for i := range maske {
		maske[i] = mjuk[i] >= 0.5
	}
	d := math.Max(1, m.PregDjupn*S)
	avstand := innsideAvstand(maske, f.w, f.h)
	f.senk = make([]float64, len(maske))
	for i, t := range avstand {
		u := math.Min(t, d) / d
		f.senk[i] = math.Sqrt(1 - (1-u)*(1-u)) // ein kvartsirkel
	}
	f.senk = boksUtjamn(f.senk, f.w, f.h, 1)
	for i, s := range f.senk {
		f.hoegd[i] -= d * s
	}
}

// Grunnformene: kva lekam forma vert reist til.
//
//	Knapp:    flat topp, kanten runda av som ein kvartsirkel
//	Halvkule: rund heilt inn til midten (ein disk vert ei halvkule)
//	Blaasen:  ballongen, for stjerner og bokstavar (ingen rygg)
func (m MetallVal) Knapp() MetallVal {
	m.Profil, m.Djupn, m.Hoegd = Kule, 0.24, 1
	return m
}

func (m MetallVal) Halvkule() MetallVal {
	m.Profil, m.Djupn, m.Hoegd = Kule, 1, 1
	return m
}

func (m MetallVal) Blaasen() MetallVal {
	m.Profil, m.Hoegd = Ballong, 1
	return m
}

// MetallStandard er metallet namn (sjå Metallar) med overflata o, som
// ein Knapp. Ukjent namn: ok er false.
func MetallStandard(namn string, o Overflate) (m MetallVal, ok bool) {
	m.F0, ok = Metallar[namn]
	m.Val = Standard()
	m = m.Knapp()
	m.Kamera, m.Ljosstyrke = 2.2, 1
	m.Utjamn = 0.6 // jamnar ut hakka i avstanden, so kula vert glatt
	switch o {
	case Polert:
		m.Ru = 0.04
	case Satin:
		m.Ru = 0.38
	case Boersta:
		m.Ru, m.Boerste = 0.16, 1
	}
	return m, ok
}

// Metall gjer forma i src til metall, like stor som src.
func Metall(src image.Image, m MetallVal) *image.NRGBA {
	b := src.Bounds()
	ut := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	m.Tom = false
	f := lagFeltMed(src, m.Val, false)
	if f == nil {
		return ut
	}
	if m.Preg != nil {
		m.pregInn(f)
	}
	// børstinga: fleire prøver av rommet, normalen vippa opp og ned
	vipp := []float64{0}
	if m.Boerste > 0 {
		vipp = []float64{-1, -0.72, -0.45, -0.2, 0, 0.2, 0.45, 0.72, 1}
	}
	for py := 0; py < f.H; py++ {
		for px := 0; px < f.W; px++ {
			ut.SetNRGBA(px, py, m.piksel(f, px, py, vipp))
		}
	}
	return ut
}

// piksel er fargen til piksel (px, py): snittet av prøvene hans.
func (m MetallVal) piksel(f *felt, px, py int,
	vipp []float64) color.NRGBA {
	S := f.S
	var sum [3]float64
	sa := 0.0
	for i := 0; i < S*S; i++ {
		x, y := px*S+i%S, py*S+i/S
		if !f.kropp[y*f.w+x] {
			continue
		}
		gx := (f.ved(x+1, y) - f.ved(x-1, y)) / 2
		gy := (f.ved(x, y+1) - f.ved(x, y-1)) / 2
		// retninga frå punktet mot auga, som heng over midten
		v := [3]float64{0, 0, 1}
		if m.Kamera > 0 {
			d := m.Kamera * float64(max(f.w, f.h))
			v = eining(float64(f.w)/2-float64(x),
				float64(f.h)/2-float64(y), d-f.ved(x, y))
		}
		c := m.punkt(gx, gy, v, x, y, S, vipp)
		skugge := 1.0 // nede i preget kjem mindre ljos til
		if f.senk != nil {
			skugge = 1 - 0.45*f.senk[y*f.w+x]
		}
		for k := range sum {
			sum[k] += c[k] * skugge
		}
		sa++
	}
	if sa == 0 {
		return color.NRGBA{}
	}
	til := func(v float64) uint8 { // filmkurve, so sRGB
		v = film(v / sa * m.Ljosstyrke)
		return uint8(math.Min(255, srgb(v)*255+0.5))
	}
	a := uint8(sa/float64(S*S)*255 + 0.5)
	return color.NRGBA{til(sum[0]), til(sum[1]), til(sum[2]), a}
}

// punkt er ljoset (lineært) frå prøve (x, y), der høgda stig (gx, gy).
// v er retninga mot auga. Skuggaren er den vanlege for metall
// (Cook–Torrance): spegelbiletet av rommet, og for kvar lampe glansen
// GGX gjev, alt farga av Fresnel (Schlick) frå F0.
func (m MetallVal) punkt(gx, gy float64, v [3]float64, x, y, S int,
	vipp []float64) [3]float64 {
	var sum [3]float64
	strok := 0.0
	if m.Boerste > 0 { // kvart strok: ei tynn line bortover
		rad := y * 2 / S
		lang := stoey(float64(x)/float64(S)/70, rad)
		strok = hakk(rad, 3)*0.6 + lang*0.4 - 0.5
	}
	for _, t := range vipp {
		nx, ny, nz := norm(-gx,
			-gy+m.Boerste*(0.11*t+0.09*strok), 1)
		nv := math.Max(0.02, nx*v[0]+ny*v[1]+nz*v[2])
		// spegelstrålen R: v spegla om normalen
		rx, ry, rz := 2*nv*nx-v[0], 2*nv*ny-v[1], 2*nv*nz-v[2]
		e := rom(rx, ry, rz, m.Ru)
		for _, l := range lamper { // glansen frå kvar lampe
			g := ggx(nx, ny, nz, v, l.mot, nv, m.Ru)
			for k := range e {
				e[k] += g * l.ljos[k]
			}
		}
		fr := math.Pow(1-nv, 5) // Fresnel: kvitt mot kanten
		// i det mørke har ljoset spegla seg fleire gonger i metallet:
		// fargen vert djupare der (gull vert raudbrunt, ikkje grått)
		djup := 1 + 0.9*(1-mjuk(0.15, 1.1, (e[0]+e[1]+e[2])/3))
		for k := range sum {
			f0 := math.Pow(m.F0[k], djup)
			sum[k] += e[k] * (f0 + (1-f0)*fr)
		}
	}
	k := (1 + 0.1*m.Boerste*strok) / float64(len(vipp))
	return [3]float64{sum[0] * k, sum[1] * k, sum[2] * k}
}

// Ljoskassa heng øvst til venstre, som ljoset til puta; motljoset er ei
// smal kald stripe nede til høgre.
var (
	kasse  = eining(-0.45, -0.6, 0.66)
	kasseH = eining(0.66, 0, 0.45)    // bortover kassa
	kasseU = eining(-0.27, 0.8, 0.54) // nedover kassa
	motlys = eining(0.7, 0.62, 0.2)
)

// lampe er eit ljos langt borte: retninga mot det, og ljoset.
type lampe struct{ mot, ljos [3]float64 }

var lamper = []lampe{
	{kasse, [3]float64{1.5, 1.45, 1.35}}, // hovudljoset
	{eining(0.6, -0.45, 0.66), [3]float64{0.3, 0.33, 0.4}},
}

// ggx er glansen frå ei lampe i retninga l på ei flate med normalen n,
// sett frå v: fordelinga D (GGX) gonger skygginga (Smith), gonger n·l.
func ggx(nx, ny, nz float64, v, l [3]float64, nv, ru float64) float64 {
	nl := nx*l[0] + ny*l[1] + nz*l[2]
	if nl <= 0 {
		return 0
	}
	hx, hy, hz := norm(v[0]+l[0], v[1]+l[1], v[2]+l[2])
	nh := math.Max(0, nx*hx+ny*hy+nz*hz)
	a := math.Max(0.06, ru*ru) // lampa har ein viss storleik
	a2 := a * a
	d := nh*nh*(a2-1) + 1
	D := a2 / (math.Pi * d * d)
	vis := 0.5 / (nl*math.Sqrt(nv*nv*(1-a2)+a2) +
		nv*math.Sqrt(nl*nl*(1-a2)+a2))
	return D * vis * nl
}

// romhall er kor mykje studioet hallar mot oss: ei flate som vender
// rett mot auga speglar låg himmel, ikkje synsranda.
var romS, romC = math.Sincos(14 * math.Pi / 180)

// rom er ljoset (lineært) som kjem frå retninga (x, y, z) i studioet:
// x til høgre, y nedover, z mot oss. ru gjer alle kantar mjukare, som
// ei ru flate ser dei.
func rom(x, y, z, ru float64) [3]float64 {
	y = y*romC - z*romS
	grad := math.Asin(math.Max(-1, math.Min(1, -y))) * 180 / math.Pi
	// himmelen: ljosare oppover, og litt ljosare på ljossida
	hm := (0.42 + 0.7*mjuk(0, 70, grad)) * (1 - 0.22*x)
	// golvet: mørkare nedover, varmt, aldri heilt svart
	gv := 0.11 + 0.3*math.Exp(math.Min(grad, 0)/22)
	b := 1 + 60*ru // kor brei overgangen i synsranda er
	t := mjuk(-b, b, grad)
	c := [3]float64{
		gv*1.00*(1-t) + hm*0.93*t,
		gv*0.88*(1-t) + hm*0.96*t,
		gv*0.74*(1-t) + hm*1.00*t,
	}
	// den mørke lina like under synsranda: breiare og veikare når ru
	d := (grad + 7) / (5 + 45*ru)
	line := 1 - 0.78/(1+8*ru)*math.Exp(-d*d)
	// ljoskassa: ein firkant med mjuke kantar kring kasse
	lys := 0.0
	if dl := x*kasse[0] + y*kasse[1] + z*kasse[2]; dl > 0.05 {
		a := (x*kasseH[0] + y*kasseH[1] + z*kasseH[2]) / dl
		bb := (x*kasseU[0] + y*kasseU[1] + z*kasseU[2]) / dl
		s := 0.035 + 0.9*ru
		// lang bortover til høgre: ei jamn stripe langs heile
		// overkanten på ein knapp, ikkje ein flekk som smalnar
		lang := mjuk(-0.36-s, -0.36+s, a) *
			(1 - mjuk(1.3-s, 1.3+s, a))
		// nedkanten held seg unna den flate toppen
		lys = 7 / (1 + 6*ru) * lang *
			mjuk(-0.24-s, -0.24+s, bb) *
			(1 - mjuk(0.14-s, 0.14+s, bb))
	}
	// motljoset
	dm := x*motlys[0] + y*motlys[1] + z*motlys[2]
	vm := 0.99 - 0.1*ru
	mot := 0.9 / (1 + 3*ru) * mjuk(vm-0.02-0.5*ru, vm+0.01, dm)
	for k := range c {
		c[k] = c[k]*line + lys*[3]float64{1, 0.97, 0.92}[k] +
			mot*[3]float64{0.8, 0.9, 1}[k]
	}
	return c
}

func eining(x, y, z float64) [3]float64 {
	x, y, z = norm(x, y, z)
	return [3]float64{x, y, z}
}

// mjuk er ein mjuk overgang frå 0 ved a til 1 ved b.
func mjuk(a, b, v float64) float64 {
	t := math.Max(0, math.Min(1, (v-a)/(b-a)))
	return t * t * (3 - 2*t)
}

// hakk er fast støy i 0–1 for heile tal.
func hakk(a, b int) float64 {
	n := uint32(a*374761393+b*668265263) ^ 0x5bd1e995
	n = (n ^ n>>13) * 1274126177
	return float64((n^n>>16)&0xffff) / 0xffff
}

// stoey er mjuk støy langs u, ei ny rekkje for kvar rad.
func stoey(u float64, rad int) float64 {
	i := int(math.Floor(u))
	t := u - float64(i)
	t = t * t * (3 - 2*t)
	return hakk(i, rad)*(1-t) + hakk(i+1, rad)*t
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
