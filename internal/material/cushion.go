// Package pute gjer ei flat form til ei pute: sukkeret i studioet, slik
// Gehør teiknar kuler, stjerner og flammar (internal/game/candy.go), og Kommunikator
// sine sukkerkuler (Sukkerkule.kt).
//
// Det gjeng i fire steg:
//
//  1. Forma er det som er dekt i biletet (alfa ≥ ½), sett i Overs × Overs
//     prøver per piksel, so kanten vert mjuk.
//  2. Kvar prøve inne i forma får avstanden sin til kanten (ein eksakt
//     euklidsk avstandstransform).
//  3. Avstanden vert til høgd: ein kvartsirkel (Kule) eller ein sinusboge
//     (Boge) som stig frå kanten og når toppen Djupn inn. Høgda × Hoegd.
//  4. Normalen til høgdeflata møter eitt ljos frå øvst til venstre: skugge
//     og ljos i fargen til forma (Moerk, Ljos), ein glans (Glans, Skarp),
//     og litt ljos som kjem attende nedanfrå på underkanten (Attlys).
//
// Meir pute: Djupn opp mot 1 (då er forma heilt rund der ho er tjukkast),
// og deretter Hoegd over 1 (brattare kantar, sterkare skugge og glans).
// Sjå Meir. Ei smal eller kantete form (ei stjerne, ein bokstav) får ein
// skarp rygg langs midten når Djupn når tjukna hennar; vil ein ha ho
// rundare enn det, er Ballong profilen: han har ingen rygg.
package material

import (
	"image"
	"image/color"
	"math"
)

// Profil er korleis høgda stig frå kanten.
type Profil int

const (
	Kule Profil = iota // ein kvartsirkel: rund som ei kule (sukkeret)
	Boge               // ein sinusboge: mjukare, flatare kant (det puta namnet i Gehør)
	// Ballong: forma blåsen opp som ein ballong (Poisson-likninga, so
	// kvadratrota): ingen rygg langs midten, same kor smal og kantete forma
	// er; ei kule vert ei nøyaktig halvkule. Djupn gjeld ikkje; Hoegd gjer.
	Ballong
	// Fas: ei rett skråflate frå kanten opp til ein flat topp, som ein
	// mynt eller ei støypt blokk. Hoegd er stiginga (1 = 45°).
	Fas
)

// Val styrer puta. Standard gjev sukkeret i Gehør.
type Val struct {
	// Djupn er kor langt inn frå kanten puta når toppen, i del av den
	// tjukkaste halvbreidda til forma (den største avstanden inne i henne).
	// 1: heilt rund der forma er tjukkast. Mindre: ein flat topp med
	// avrunda kantar. Er DjupnPx sett, gjeld han i staden.
	Djupn float64
	// DjupnPx er djupna i pikslar i det ferdige biletet, når ho skal vera
	// den same for mange former (som i Gehør, der ho fylgjer storleiken).
	DjupnPx float64
	// Hoegd gangar høgda: over 1 brattare kantar og sterkare ljos og skugge.
	Hoegd  float64
	Profil Profil
	// Utjamn er radien på ei mjuk utjamning av høgda, i pikslar i det
	// ferdige biletet, so ljoset gjeng jamt langs tunne strok (bokstavar).
	Utjamn float64

	// Ljoset: retninga mot ljoset, x til høgre, y nedover, z mot oss.
	Lys [3]float64
	// Moerk og Ljos: kor mykje mørkare den skuggesida og kor mykje ljosare
	// den ljose sida er enn fargen sjølv (0–1).
	Moerk, Ljos float64
	Glans       float64 // kor sterk glansen er
	Skarp       float64 // kor liten og skarp glansen er (eksponent)
	Attlys      float64 // ljos attende nedanfrå på underkanten

	// Tom: berre ein oppblåsen kant kring glas, som dei tomme i Gehør.
	Tom bool
	// Kant er breidda på kanten til ei tom, i del av den tjukkaste halvbreidda.
	Kant float64
	// Natt: glaset i ei tom er mørkt, for mørk modus.
	Natt bool

	// Farge: heile forma i éin farge. Null: kvar piksel held sin eigen.
	Farge color.Color
	// Overs er kor mange prøver langs kvar side av ein piksel.
	Overs int
}

// Standard er sukkeret i Gehør, med djupna til kula.
func Standard() Val {
	return Val{
		Djupn:  1,
		Hoegd:  1,
		Profil: Kule,
		Lys:    [3]float64{-0.45, -0.6, 0.66},
		Moerk:  0.42,
		Ljos:   0.3,
		Glans:  0.85,
		Skarp:  60,
		Attlys: 0.22,
		Kant:   0.2,
		Overs:  4,
	}
}

// Meir gjev meir pute med steg > 0 og mindre med steg < 0. Eitt steg er
// det ein ser skilnad på: fyrst djupare (til ho er rund), so høgare.
func Meir(v Val, steg float64) Val {
	if v.Profil == Ballong { // ballongen har inga djupn, berre høgd
		v.Hoegd *= math.Pow(1.35, steg)
		return v
	}
	for ; steg > 0; steg-- {
		k := math.Min(1, steg)
		if v.DjupnPx == 0 && v.Djupn < 1 {
			v.Djupn = math.Min(1, v.Djupn+0.2*k)
		} else if v.DjupnPx > 0 {
			v.DjupnPx *= 1 + 0.25*k
		} else {
			v.Hoegd *= 1 + 0.35*k
		}
	}
	for ; steg < 0; steg++ {
		k := math.Min(1, -steg)
		if v.Hoegd > 1 {
			v.Hoegd = math.Max(1, v.Hoegd/(1+0.35*k))
		} else if v.DjupnPx > 0 {
			v.DjupnPx /= 1 + 0.25*k
		} else {
			v.Djupn = math.Max(0.05, v.Djupn-0.2*k)
		}
	}
	return v
}

// felt er forma som høgdefelt, i S × S prøver per piksel: det puta og
// metallet har sams.
type felt struct {
	W, H, S, w, h int
	alfa          []float64    // dekninga til kvar piksel
	farge         [][3]float64 // fargen til kvar piksel
	kropp, glas   []bool       // kvar prøve: i forma, i glaset
	hoegd         []float64    // høgda til kvar prøve
	tjukk         float64      // den tjukkaste halvbreidda, i prøver
	senk          []float64    // metall: kor djupt pregt, 0–1 (nil: ikkje)
}

// lagFelt les forma i src og reiser henne (steg 1–3). Nil: inga form.
func lagFelt(src image.Image, v Val) *felt {
	return lagFeltMed(src, v, true)
}

// lagFeltMed er lagFelt; utan medFarge vert ikkje fargane til forma
// lesne (metallet har ingen eigen farge): tre tal per piksel spart.
func lagFeltMed(src image.Image, v Val, medFarge bool) *felt {
	if v.Overs < 1 {
		v.Overs = 1
	}
	if v.Hoegd == 0 {
		v.Hoegd = 1
	}
	b := src.Bounds()
	W, H := b.Dx(), b.Dy()
	S := v.Overs
	w, h := W*S, H*S

	// 1. forma, i S × S prøver per piksel: dekninga lest bilineært
	alfa := make([]float64, W*H)
	var farge [][3]float64
	if medFarge {
		farge = make([][3]float64, W*H)
	}
	// eit reint dekningsbilete vert lese beinveges, utan omveg um
	// ein farge for kvar piksel
	dekning, _ := src.(*image.Alpha)
	for y := 0; y < H; y++ {
		if dekning != nil && !medFarge {
			rad := dekning.Pix[y*dekning.Stride:]
			for x := 0; x < W; x++ {
				alfa[y*W+x] = float64(rad[x]) / 255
			}
			continue
		}
		for x := 0; x < W; x++ {
			r, g, bl, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			i := y*W + x
			alfa[i] = float64(a) / 0xffff
			if a > 0 && medFarge { // ikkje førehandsgangen
				farge[i] = [3]float64{float64(r) / float64(a), float64(g) / float64(a), float64(bl) / float64(a)}
			}
		}
	}
	if v.Farge != nil && medFarge {
		r, g, bl, a := v.Farge.RGBA()
		f := [3]float64{float64(r) / float64(a), float64(g) / float64(a), float64(bl) / float64(a)}
		for i := range farge {
			farge[i] = f
		}
	}
	les := func(fx, fy float64) float64 { // dekninga ved (fx, fy) i pikslar
		fx, fy = fx-0.5, fy-0.5
		x0, y0 := int(math.Floor(fx)), int(math.Floor(fy))
		tx, ty := fx-float64(x0), fy-float64(y0)
		p := func(x, y int) float64 {
			if x < 0 || y < 0 || x >= W || y >= H {
				return 0
			}
			return alfa[y*W+x]
		}
		return (p(x0, y0)*(1-tx)+p(x0+1, y0)*tx)*(1-ty) + (p(x0, y0+1)*(1-tx)+p(x0+1, y0+1)*tx)*ty
	}
	kropp := make([]bool, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			kropp[y*w+x] = les((float64(x)+0.5)/float64(S), (float64(y)+0.5)/float64(S)) >= 0.5
		}
	}

	// 2. avstanden til kanten
	dist := innsideAvstand(kropp, w, h)
	tjukk := 0.0
	for _, d := range dist {
		tjukk = math.Max(tjukk, d)
	}
	if tjukk == 0 {
		return nil
	}
	heile := tjukk // før ei tom gjer kroppen til ein slange
	glas := make([]bool, w*h)
	if v.Tom {
		kant := math.Max(1, v.Kant*tjukk)
		for i, d := range dist {
			if kropp[i] && d >= kant {
				kropp[i], glas[i] = false, true
			}
		}
		dist = innsideAvstand(kropp, w, h)
		tjukk = kant / 2 // ein rund slange
	}

	// 3. høgda
	djupn := v.Djupn * tjukk
	if v.DjupnPx > 0 {
		djupn = v.DjupnPx * float64(S)
	}
	if v.Tom {
		djupn = tjukk
	}
	djupn = math.Max(djupn, 0.5)
	hoegd := make([]float64, w*h)
	if v.Profil == Ballong && !v.Tom {
		u := ballong(kropp, w, h)
		for i := range u {
			hoegd[i] = 2 * math.Sqrt(u[i]) * v.Hoegd
		}
		dist = nil
	}
	for i, t := range dist {
		if kropp[i] {
			u := math.Min(t, djupn) / djupn
			if v.Profil == Fas {
				hoegd[i] = djupn * u // ei rett skråflate
			} else if v.Profil == Boge {
				hoegd[i] = djupn * math.Sin(u*math.Pi/2)
			} else {
				hoegd[i] = djupn * math.Sqrt(1-(1-u)*(1-u))
			}
			hoegd[i] *= v.Hoegd
		}
	}
	if r := int(math.Round(v.Utjamn * float64(S))); r > 0 {
		hoegd = boksUtjamn(boksUtjamn(hoegd, w, h, r), w, h, r)
	}
	return &felt{W, H, S, w, h, alfa, farge, kropp, glas, hoegd, heile,
		nil}
}

// ved er høgda ved prøve (x, y), kanten halden utanfor.
func (f *felt) ved(x, y int) float64 {
	x, y = max(0, min(f.w-1, x)), max(0, min(f.h-1, y))
	return f.hoegd[y*f.w+x]
}

// Pute gjer forma i src til ei pute, like stor som src.
func Pute(src image.Image, v Val) *image.NRGBA {
	f := lagFelt(src, v)
	if f == nil {
		b := src.Bounds()
		return image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	}
	W, H, S, w := f.W, f.H, f.S, f.w
	alfa, farge, kropp, glas := f.alfa, f.farge, f.kropp, f.glas
	ved := f.ved

	// 4. ljoset
	lx, ly, lz := norm(v.Lys[0], v.Lys[1], v.Lys[2])
	hx, hy, hz := norm(lx, ly, lz+1)
	ut := image.NewNRGBA(image.Rect(0, 0, W, H))
	n := float64(S * S)
	for py := 0; py < H; py++ {
		for px := 0; px < W; px++ {
			c := farge[py*W+px]
			if v.Farge == nil && alfa[py*W+px] == 0 {
				c = naboFarge(farge, alfa, W, H, px, py)
			}
			skuggar := [][3]float64{moerk(c, v.Moerk), moerk(c, 0.12), c, ljos(c, v.Ljos)}
			var sr, sg, sb, sa float64
			for sy := 0; sy < S; sy++ {
				for sx := 0; sx < S; sx++ {
					x, y := px*S+sx, py*S+sy
					i := y*w + x
					switch {
					case glas[i]:
						g, a := ljos(c, 0.82), 0.5
						if v.Natt {
							g, a = moerk(c, 0.7), 0.4
						}
						sr, sg, sb, sa = sr+g[0]*a, sg+g[1]*a, sb+g[2]*a, sa+a
					case kropp[i]:
						gx := (ved(x+1, y) - ved(x-1, y)) / 2
						gy := (ved(x, y+1) - ved(x, y-1)) / 2
						nx, ny, nz := norm(-gx, -gy, 1)
						diffus := math.Max(0, nx*lx+ny*ly+nz*lz)
						glans := math.Pow(math.Max(0, nx*hx+ny*hy+nz*hz), v.Skarp)
						col := rampe(skuggar, []float64{0, 0.35, 0.75, 1}, diffus)
						att := math.Max(0, ny) * (1 - nz) * v.Attlys
						for k := range col {
							col[k] += (1 - col[k]) * (glans*v.Glans + att)
						}
						sr, sg, sb, sa = sr+col[0], sg+col[1], sb+col[2], sa+1
					}
				}
			}
			if sa <= 0 {
				continue
			}
			til := func(v float64) uint8 { return uint8(math.Min(255, v/sa*255+0.5)) }
			ut.SetNRGBA(px, py, color.NRGBA{til(sr), til(sg), til(sb), uint8(sa/n*255 + 0.5)})
		}
	}
	return ut
}

// ballong løyser ∇²u = −1 inne i forma, u = 0 utanfor, med Gauss–Seidel
// på eit grovt rutenett fyrst og so finare og finare (kvar gong dobbelt so
// fint, med det grove svaret som byrjing). For ein disk med radius R er
// u = (R² − r²)/4, so 2√u er ei halvkule.
func ballong(maske []bool, w, h int) []float64 {
	u := make([]float64, w*h)
	if w > 48 && h > 48 {
		cw, ch := w/2, h/2
		grov := make([]bool, cw*ch)
		for y := 0; y < ch; y++ {
			for x := 0; x < cw; x++ {
				n := 0
				for _, i := range [4]int{2*y*w + 2*x, 2*y*w + 2*x + 1, (2*y+1)*w + 2*x, (2*y+1)*w + 2*x + 1} {
					if maske[i] {
						n++
					}
				}
				grov[y*cw+x] = n >= 2
			}
		}
		cu := ballong(grov, cw, ch)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if maske[y*w+x] {
					u[y*w+x] = 4 * cu[min(ch-1, y/2)*cw+min(cw-1, x/2)] // u veks med lengda i andre
				}
			}
		}
	}
	runder := 40
	if w <= 48 || h <= 48 {
		runder = 400
	}
	ved := func(x, y int) float64 {
		if x < 0 || y < 0 || x >= w || y >= h {
			return 0
		}
		return u[y*w+x]
	}
	for r := 0; r < runder; r++ {
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if maske[y*w+x] {
					u[y*w+x] = (ved(x-1, y) + ved(x+1, y) + ved(x, y-1) + ved(x, y+1) + 1) / 4
				}
			}
		}
	}
	return u
}

// naboFarge er fargen til den næraste dekte pikselen, for kanten som veks
// ut i ein piksel som var tom i src.
func naboFarge(farge [][3]float64, alfa []float64, W, H, x, y int) [3]float64 {
	for r := 1; r <= 3; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				xx, yy := x+dx, y+dy
				if xx >= 0 && yy >= 0 && xx < W && yy < H && alfa[yy*W+xx] > 0 {
					return farge[yy*W+xx]
				}
			}
		}
	}
	return [3]float64{}
}

func norm(x, y, z float64) (float64, float64, float64) {
	l := math.Sqrt(x*x + y*y + z*z)
	return x / l, y / l, z / l
}

func ljos(c [3]float64, k float64) [3]float64 {
	return [3]float64{c[0] + (1-c[0])*k, c[1] + (1-c[1])*k, c[2] + (1-c[2])*k}
}

func moerk(c [3]float64, k float64) [3]float64 {
	return [3]float64{c[0] * (1 - k), c[1] * (1 - k), c[2] * (1 - k)}
}

// rampe er ein overgang gjennom fargar ved stopp, ved t.
func rampe(cols [][3]float64, stopp []float64, t float64) [3]float64 {
	t = math.Max(0, math.Min(1, t))
	for i := 1; i < len(stopp); i++ {
		if t <= stopp[i] {
			u := (t - stopp[i-1]) / (stopp[i] - stopp[i-1])
			a, b := cols[i-1], cols[i]
			return [3]float64{a[0] + (b[0]-a[0])*u, a[1] + (b[1]-a[1])*u, a[2] + (b[2]-a[2])*u}
		}
	}
	return cols[len(cols)-1]
}

// boksUtjamn er ei boksutjamning med radius r, fyrst bortover, so nedover.
//
// Summen glid: for kvar ny prøve kjem éin verdi inn i vindauga og éin
// gjeng ut, so arbeidet er det same kor breitt vindauga er. Svaret vert
// lagt attende i v; tmp er arbeidsrom like stort som v.
func boksUtjamn(v []float64, w, h, r int) []float64 {
	tmp := make([]float64, len(v))
	glid(v, tmp, w, h, 1, w, r) // bortover
	glid(tmp, v, h, w, w, 1, r) // nedover
	return v
}

// glid jamnar ut n liner, kvar m lang: steg er avstanden mellom to
// prøver i ei line, hopp avstanden mellom to liner.
func glid(inn, ut []float64, m, n, steg, hopp, r int) {
	for l := 0; l < n; l++ {
		p := l * hopp
		sum, tal := 0.0, 0
		for i := 0; i <= r && i < m; i++ { // vindauga kring den fyrste
			sum += inn[p+i*steg]
			tal++
		}
		for i := 0; i < m; i++ {
			ut[p+i*steg] = sum / float64(tal)
			if j := i + r + 1; j < m {
				sum += inn[p+j*steg]
				tal++
			}
			if j := i - r; j >= 0 {
				sum -= inn[p+j*steg]
				tal--
			}
		}
	}
}

// innsideAvstand gjev for kvar prøve i forma kor langt ho ligg frå kanten,
// i prøver (0 utanfor): Felzenszwalb og Huttenlocher, fyrst langs kolonnane,
// so langs radene.
func innsideAvstand(maske []bool, w, h int) []float64 {
	const uendeleg = 1e12
	g := make([]float64, w*h)
	for i, inne := range maske {
		if inne {
			g[i] = uendeleg
		}
	}
	n := max(w, h)
	f, d, z := make([]float64, n), make([]float64, n), make([]float64, n+1)
	v := make([]int, n)
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			f[y] = g[y*w+x]
		}
		edt1(f[:h], d[:h], v[:h], z[:h+1])
		for y := 0; y < h; y++ {
			g[y*w+x] = d[y]
		}
	}
	for y := 0; y < h; y++ {
		copy(f[:w], g[y*w:(y+1)*w])
		edt1(f[:w], d[:w], v[:w], z[:w+1])
		for x := 0; x < w; x++ {
			g[y*w+x] = math.Sqrt(d[x])
		}
	}
	return g
}

// edt1 er den kvadrerte avstanden langs éi line.
func edt1(f, d []float64, v []int, z []float64) {
	n := len(f)
	k := 0
	v[0] = 0
	z[0], z[1] = math.Inf(-1), math.Inf(1)
	for q := 1; q < n; q++ {
		var s float64
		for {
			p := v[k]
			s = ((f[q] + float64(q*q)) - (f[p] + float64(p*p))) / float64(2*q-2*p)
			if s <= z[k] && k > 0 {
				k--
				continue
			}
			if s <= z[k] {
				k--
			}
			break
		}
		k++
		v[k] = q
		z[k], z[k+1] = s, math.Inf(1)
	}
	k = 0
	for q := 0; q < n; q++ {
		for z[k+1] < float64(q) {
			k++
		}
		d[q] = float64((q-v[k])*(q-v[k])) + f[v[k]]
	}
}
