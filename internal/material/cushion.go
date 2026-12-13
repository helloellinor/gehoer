// Package pute gjer ei flat form til ei pute: sukkeret i studioet, slik
// Gehør teiknar kuler, stjerner og flammar (internal/game/candy.go), og Kommunikator
// sine sukkerkuler (Sukkerkule.kt).
//
// Det gjeng i fire steg:
//
//  1. Forma er det som er dekt i biletet (alfa ≥ ½), sett i Oversample × Oversample
//     prøver per pixel, so kanten vert mjuk.
//  2. Kvar prøve inne i forma får avstanden sin til kanten (ein eksakt
//     euklidsk avstandstransform).
//  3. Avstanden vert til høgd: ein kvartsirkel (Sphere) eller ein sinusboge
//     (Arc) som stig frå kanten og når toppen Depth inn. Høgda × Height.
//  4. Normalen til høgdeflata møter eitt ljos frå øvst til venstre: shade
//     og ljos i fargen til forma (Darken, Lighten), ein glans (Gloss, Sharpness),
//     og litt ljos som kjem attende nedanfrå på underkanten (BounceLight).
//
// More pute: Depth opp mot 1 (då er forma heilt rund der ho er tjukkast),
// og deretter Height over 1 (brattare kantar, sterkare shade og glans).
// Sjå More. Ei smal eller kantete form (ei stjerne, ein bokstav) får ein
// skarp rygg langs midten når Depth når tjukna hennar; vil ein ha ho
// rundare enn det, er Balloon profilen: han har ingen rygg.
package material

import (
	"image"
	"image/color"
	"math"
)

// Profile er korleis høgda stig frå kanten.
type Profile int

const (
	Sphere Profile = iota // ein kvartsirkel: rund som ei kule (sukkeret)
	Arc                   // ein sinusboge: mjukare, flatare kant (det puta namnet i Gehør)
	// Balloon: forma blåsen opp som ein balloon (Poisson-likninga, so
	// kvadratrota): ingen rygg langs midten, same kor smal og kantete forma
	// er; ei kule vert ei nøyaktig halvkule. Depth gjeld ikkje; Height gjer.
	Balloon
	// Chamfer: ei rett skråflate frå kanten opp til ein flat topp, som ein
	// mynt eller ei støypt blokk. Height er stiginga (1 = 45°).
	Chamfer
)

// Val styrer puta. Standard gjev sukkeret i Gehør.
type Val struct {
	// Depth er kor langt inn frå kanten puta når toppen, i del av den
	// tjukkaste halvbreidda til forma (den største avstanden inne i henne).
	// 1: heilt rund der forma er tjukkast. Mindre: ein flat topp med
	// avrunda kantar. Er DepthPx sett, gjeld han i staden.
	Depth float64
	// DepthPx er djupna i pikslar i det ferdige biletet, når ho skal vera
	// den same for mange former (som i Gehør, der ho fylgjer storleiken).
	DepthPx float64
	// Height gangar høgda: over 1 brattare kantar og sterkare ljos og shade.
	Height  float64
	Profile Profile
	// Smoothing er radien på ei mjuk utjamning av høgda, i pikslar i det
	// ferdige biletet, so ljoset gjeng jamt langs tunne strok (bokstavar).
	Smoothing float64

	// Ljoset: retninga mot ljoset, x til høgre, y nedover, z mot oss.
	LightDir [3]float64
	// Darken og Lighten: kor mykje mørkare den skuggesida og kor mykje ljosare
	// den ljose sida er enn fargen sjølv (0–1).
	Darken, Lighten float64
	Gloss           float64 // kor sterk glansen er
	Sharpness       float64 // kor liten og skarp glansen er (eksponent)
	BounceLight     float64 // ljos attende nedanfrå på underkanten

	// Hollow: berre ein oppblåsen kant kring glas, som dei tomme i Gehør.
	Hollow bool
	// Edge er breidda på kanten til ei tom, i del av den tjukkaste halvbreidda.
	Edge float64
	// Night: glaset i ei tom er mørkt, for mørk modus.
	Night bool

	// Color: heile forma i éin farge. Null: kvar pixel held sin eigen.
	Color color.Color
	// Oversample er kor mange prøver langs kvar side av ein pixel.
	Oversample int
}

// Standard er sukkeret i Gehør, med djupna til kula.
func Standard() Val {
	return Val{
		Depth:       1,
		Height:      1,
		Profile:     Sphere,
		LightDir:    [3]float64{-0.45, -0.6, 0.66},
		Darken:      0.42,
		Lighten:     0.3,
		Gloss:       0.85,
		Sharpness:   60,
		BounceLight: 0.22,
		Edge:        0.2,
		Oversample:  4,
	}
}

// More gjev meir pute med steg > 0 og mindre med steg < 0. Eitt steg er
// det ein ser skilnad på: fyrst djupare (til ho er rund), so høgare.
func More(v Val, step float64) Val {
	if v.Profile == Balloon { // ballongen har inga djupn, berre høgd
		v.Height *= math.Pow(1.35, step)
		return v
	}
	for ; step > 0; step-- {
		k := math.Min(1, step)
		if v.DepthPx == 0 && v.Depth < 1 {
			v.Depth = math.Min(1, v.Depth+0.2*k)
		} else if v.DepthPx > 0 {
			v.DepthPx *= 1 + 0.25*k
		} else {
			v.Height *= 1 + 0.35*k
		}
	}
	for ; step < 0; step++ {
		k := math.Min(1, -step)
		if v.Height > 1 {
			v.Height = math.Max(1, v.Height/(1+0.35*k))
		} else if v.DepthPx > 0 {
			v.DepthPx /= 1 + 0.25*k
		} else {
			v.Depth = math.Max(0.05, v.Depth-0.2*k)
		}
	}
	return v
}

// felt er forma som høgdefelt, i S × S prøver per pixel: det puta og
// metallet har sams.
type field struct {
	W, H, S, w, h int
	alfa          []float64    // dekninga til kvar pixel
	rgb           [][3]float64 // fargen til kvar pixel
	body, glass   []bool       // kvar prøve: i forma, i glaset
	height        []float64    // høgda til kvar prøve
	thickness     float64      // den tjukkaste halvbreidda, i prøver
	sink          []float64    // metall: kor djupt pregt, 0–1 (nil: ikkje)
}

// buildField les forma i src og reiser henne (steg 1–3). Nil: inga form.
func buildField(src image.Image, v Val) *field {
	return buildFieldWith(src, v, true)
}

// buildFieldWith er buildField; utan withColor vert ikkje fargane til forma
// lesne (metallet har ingen eigen farge): tre tal per pixel spart.
func buildFieldWith(src image.Image, v Val, withColor bool) *field {
	if v.Oversample < 1 {
		v.Oversample = 1
	}
	if v.Height == 0 {
		v.Height = 1
	}
	b := src.Bounds()
	W, H := b.Dx(), b.Dy()
	S := v.Oversample
	w, h := W*S, H*S

	// 1. forma, i S × S prøver per pixel: dekninga lest bilineært
	alfa := make([]float64, W*H)
	var rgb [][3]float64
	if withColor {
		rgb = make([][3]float64, W*H)
	}
	// eit reint dekningsbilete vert lese beinveges, utan omveg um
	// ein farge for kvar pixel
	coverage, _ := src.(*image.Alpha)
	for y := 0; y < H; y++ {
		if coverage != nil && !withColor {
			rad := coverage.Pix[y*coverage.Stride:]
			for x := 0; x < W; x++ {
				alfa[y*W+x] = float64(rad[x]) / 255
			}
			continue
		}
		for x := 0; x < W; x++ {
			r, g, bl, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			i := y*W + x
			alfa[i] = float64(a) / 0xffff
			if a > 0 && withColor { // ikkje førehandsgangen
				rgb[i] = [3]float64{float64(r) / float64(a), float64(g) / float64(a), float64(bl) / float64(a)}
			}
		}
	}
	if v.Color != nil && withColor {
		r, g, bl, a := v.Color.RGBA()
		f := [3]float64{float64(r) / float64(a), float64(g) / float64(a), float64(bl) / float64(a)}
		for i := range rgb {
			rgb[i] = f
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
	body := make([]bool, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			body[y*w+x] = les((float64(x)+0.5)/float64(S), (float64(y)+0.5)/float64(S)) >= 0.5
		}
	}

	// 2. avstanden til kanten
	dist := insideDistance(body, w, h)
	thickness := 0.0
	for _, d := range dist {
		thickness = math.Max(thickness, d)
	}
	if thickness == 0 {
		return nil
	}
	whole := thickness // før ei tom gjer kroppen til ein slange
	glass := make([]bool, w*h)
	if v.Hollow {
		edge := math.Max(1, v.Edge*thickness)
		for i, d := range dist {
			if body[i] && d >= edge {
				body[i], glass[i] = false, true
			}
		}
		dist = insideDistance(body, w, h)
		thickness = edge / 2 // ein rund slange
	}

	// 3. høgda
	depth := v.Depth * thickness
	if v.DepthPx > 0 {
		depth = v.DepthPx * float64(S)
	}
	if v.Hollow {
		depth = thickness
	}
	depth = math.Max(depth, 0.5)
	height := make([]float64, w*h)
	if v.Profile == Balloon && !v.Hollow {
		u := balloon(body, w, h)
		for i := range u {
			height[i] = 2 * math.Sqrt(u[i]) * v.Height
		}
		dist = nil
	}
	for i, t := range dist {
		if body[i] {
			u := math.Min(t, depth) / depth
			if v.Profile == Chamfer {
				height[i] = depth * u // ei rett skråflate
			} else if v.Profile == Arc {
				height[i] = depth * math.Sin(u*math.Pi/2)
			} else {
				height[i] = depth * math.Sqrt(1-(1-u)*(1-u))
			}
			height[i] *= v.Height
		}
	}
	if r := int(math.Round(v.Smoothing * float64(S))); r > 0 {
		height = boxBlur(boxBlur(height, w, h, r), w, h, r)
	}
	return &field{W, H, S, w, h, alfa, rgb, body, glass, height, whole,
		nil}
}

// ved er høgda ved prøve (x, y), kanten halden utanfor.
func (f *field) ved(x, y int) float64 {
	x, y = max(0, min(f.w-1, x)), max(0, min(f.h-1, y))
	return f.height[y*f.w+x]
}

// Cushion gjer forma i src til ei pute, like stor som src.
func Cushion(src image.Image, v Val) *image.NRGBA {
	f := buildField(src, v)
	if f == nil {
		b := src.Bounds()
		return image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	}
	W, H, S, w := f.W, f.H, f.S, f.w
	alfa, rgb, body, glass := f.alfa, f.rgb, f.body, f.glass
	ved := f.ved

	// 4. ljoset
	lx, ly, lz := norm(v.LightDir[0], v.LightDir[1], v.LightDir[2])
	hx, hy, hz := norm(lx, ly, lz+1)
	out := image.NewNRGBA(image.Rect(0, 0, W, H))
	n := float64(S * S)
	for py := 0; py < H; py++ {
		for px := 0; px < W; px++ {
			c := rgb[py*W+px]
			if v.Color == nil && alfa[py*W+px] == 0 {
				c = neighbourColor(rgb, alfa, W, H, px, py)
			}
			skuggar := [][3]float64{darken(c, v.Darken), darken(c, 0.12), c, lighten(c, v.Lighten)}
			var sr, sg, sb, sa float64
			for sy := 0; sy < S; sy++ {
				for sx := 0; sx < S; sx++ {
					x, y := px*S+sx, py*S+sy
					i := y*w + x
					switch {
					case glass[i]:
						g, a := lighten(c, 0.82), 0.5
						if v.Night {
							g, a = darken(c, 0.7), 0.4
						}
						sr, sg, sb, sa = sr+g[0]*a, sg+g[1]*a, sb+g[2]*a, sa+a
					case body[i]:
						gx := (ved(x+1, y) - ved(x-1, y)) / 2
						gy := (ved(x, y+1) - ved(x, y-1)) / 2
						nx, ny, nz := norm(-gx, -gy, 1)
						diffuse := math.Max(0, nx*lx+ny*ly+nz*lz)
						gloss := math.Pow(math.Max(0, nx*hx+ny*hy+nz*hz), v.Sharpness)
						col := ramp(skuggar, []float64{0, 0.35, 0.75, 1}, diffuse)
						att := math.Max(0, ny) * (1 - nz) * v.BounceLight
						for k := range col {
							col[k] += (1 - col[k]) * (gloss*v.Gloss + att)
						}
						sr, sg, sb, sa = sr+col[0], sg+col[1], sb+col[2], sa+1
					}
				}
			}
			if sa <= 0 {
				continue
			}
			til := func(v float64) uint8 { return uint8(math.Min(255, v/sa*255+0.5)) }
			out.SetNRGBA(px, py, color.NRGBA{til(sr), til(sg), til(sb), uint8(sa/n*255 + 0.5)})
		}
	}
	return out
}

// balloon løyser ∇²u = −1 inne i forma, u = 0 utanfor, med Gauss–Seidel
// på eit grovt rutenett fyrst og so finare og finare (kvar gong dobbelt so
// fint, med det grove svaret som byrjing). For ein disk med radius R er
// u = (R² − r²)/4, so 2√u er ei halvkule.
func balloon(mask []bool, w, h int) []float64 {
	u := make([]float64, w*h)
	if w > 48 && h > 48 {
		cw, ch := w/2, h/2
		coarse := make([]bool, cw*ch)
		for y := 0; y < ch; y++ {
			for x := 0; x < cw; x++ {
				n := 0
				for _, i := range [4]int{2*y*w + 2*x, 2*y*w + 2*x + 1, (2*y+1)*w + 2*x, (2*y+1)*w + 2*x + 1} {
					if mask[i] {
						n++
					}
				}
				coarse[y*cw+x] = n >= 2
			}
		}
		cu := balloon(coarse, cw, ch)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if mask[y*w+x] {
					u[y*w+x] = 4 * cu[min(ch-1, y/2)*cw+min(cw-1, x/2)] // u veks med lengda i andre
				}
			}
		}
	}
	rounds := 40
	if w <= 48 || h <= 48 {
		rounds = 400
	}
	ved := func(x, y int) float64 {
		if x < 0 || y < 0 || x >= w || y >= h {
			return 0
		}
		return u[y*w+x]
	}
	for r := 0; r < rounds; r++ {
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if mask[y*w+x] {
					u[y*w+x] = (ved(x-1, y) + ved(x+1, y) + ved(x, y-1) + ved(x, y+1) + 1) / 4
				}
			}
		}
	}
	return u
}

// neighbourColor er fargen til den næraste dekte pikselen, for kanten som veks
// ut i ein pixel som var tom i src.
func neighbourColor(rgb [][3]float64, alfa []float64, W, H, x, y int) [3]float64 {
	for r := 1; r <= 3; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				xx, yy := x+dx, y+dy
				if xx >= 0 && yy >= 0 && xx < W && yy < H && alfa[yy*W+xx] > 0 {
					return rgb[yy*W+xx]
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

func lighten(c [3]float64, k float64) [3]float64 {
	return [3]float64{c[0] + (1-c[0])*k, c[1] + (1-c[1])*k, c[2] + (1-c[2])*k}
}

func darken(c [3]float64, k float64) [3]float64 {
	return [3]float64{c[0] * (1 - k), c[1] * (1 - k), c[2] * (1 - k)}
}

// rampe er ein overgang gjennom fargar ved stopp, ved t.
func ramp(cols [][3]float64, stop []float64, t float64) [3]float64 {
	t = math.Max(0, math.Min(1, t))
	for i := 1; i < len(stop); i++ {
		if t <= stop[i] {
			u := (t - stop[i-1]) / (stop[i] - stop[i-1])
			a, b := cols[i-1], cols[i]
			return [3]float64{a[0] + (b[0]-a[0])*u, a[1] + (b[1]-a[1])*u, a[2] + (b[2]-a[2])*u}
		}
	}
	return cols[len(cols)-1]
}

// boxBlur er ei boksutjamning med radius r, fyrst bortover, so nedover.
//
// Summen glid: for kvar ny prøve kjem éin verdi inn i vindauga og éin
// gjeng ut, so arbeidet er det same kor breitt vindauga er. Svaret vert
// lagt attende i v; tmp er arbeidsrom like stort som v.
func boxBlur(v []float64, w, h, r int) []float64 {
	tmp := make([]float64, len(v))
	slidingMean(v, tmp, w, h, 1, w, r) // bortover
	slidingMean(tmp, v, h, w, w, 1, r) // nedover
	return v
}

// glid jamnar ut n liner, kvar m lang: steg er avstanden mellom to
// prøver i ei line, hopp avstanden mellom to liner.
func slidingMean(inn, out []float64, m, n, step, stride, r int) {
	for l := 0; l < n; l++ {
		p := l * stride
		sum, nums := 0.0, 0
		for i := 0; i <= r && i < m; i++ { // vindauga kring den fyrste
			sum += inn[p+i*step]
			nums++
		}
		for i := 0; i < m; i++ {
			out[p+i*step] = sum / float64(nums)
			if j := i + r + 1; j < m {
				sum += inn[p+j*step]
				nums++
			}
			if j := i - r; j >= 0 {
				sum -= inn[p+j*step]
				nums--
			}
		}
	}
}

// insideDistance gjev for kvar prøve i forma kor langt ho ligg frå kanten,
// i prøver (0 utanfor): Felzenszwalb og Huttenlocher, fyrst langs kolonnane,
// so langs radene.
func insideDistance(mask []bool, w, h int) []float64 {
	const infinite = 1e12
	g := make([]float64, w*h)
	for i, inne := range mask {
		if inne {
			g[i] = infinite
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
