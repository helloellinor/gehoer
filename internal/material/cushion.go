// Package material turns a flat shape into something with depth: the
// «sugar» of the studio, as Gehør draws balls, stars and flames
// (candy.go), the buttons (button.go, puff.go) and metal (metal.go).
// Cushion and Metal come from pute, a tool of the studio's own for
// trying such shapes out.
//
// A cushion is made in four steps:
//
//  1. The shape is what is covered in the picture (alpha ≥ ½), taken as
//     Oversample × Oversample samples a pixel, so the edge is soft.
//  2. Every sample inside the shape gets its distance to the edge (an
//     exact Euclidean distance transform).
//  3. The distance becomes height: a quarter circle (Sphere) or a sine
//     arc (Arc) that rises from the edge and tops out Depth in. × Height.
//  4. The normal of the height field meets one light from the top left:
//     shade and light in the shape's own colour (Darken, Lighten), a gloss
//     (Gloss, Sharpness), and a little light back from below (BounceLight).
//
// More puff: Depth up towards 1 (the shape is then fully round where it
// is thickest), and after that Height over 1 (steeper edges, stronger
// shade and gloss). A narrow or angular shape (a star, a letter) gets a
// sharp ridge along its middle when Depth reaches its thickness; for a
// rounder one the profile is Balloon: it has no ridge.
package material

import (
	"image"
	"image/color"
	"math"

	"gehoer/internal/threads"
)

// Profile is how the height rises from the edge.
type Profile int

const (
	Sphere Profile = iota // a quarter circle: round as a ball (the candy)
	// Arc: a sine arc: a softer, flatter edge (the puffed name in Gehør)
	Arc
	// Balloon: the shape blown up like a balloon (Poisson's equation, then
	// its square root): no ridge along the middle, however narrow and
	// angular the shape; a disc becomes an exact hemisphere. Depth does
	// not apply; Height does.
	Balloon
	// Chamfer: a straight slope from the edge up to a flat top, like a
	// coin or a cast block. Height is the slope (1 = 45°).
	Chamfer
)

// Params steers the cushion. Default gives the candy of Gehør.
type Params struct {
	// Depth is how far in from the edge the cushion tops out, as a share
	// of the shape's thickest half-width (the greatest distance inside it).
	// 1: fully round where the shape is thickest. Less: a flat top with
	// rounded edges. If DepthPx is set, it applies instead.
	Depth float64
	// DepthPx is the depth in pixels of the finished picture, when it is to
	// be the same for many shapes (as in Gehør, where it follows the size).
	DepthPx float64
	// Height multiplies the height: over 1, steeper edges, stronger light
	// and shade.
	Height  float64
	Profile Profile
	// Smoothing is the radius of a soft blur of the height, in pixels of the
	// finished picture, so the light runs evenly along thin strokes (letters).
	Smoothing float64

	// LightDir is the direction towards the light: x right, y down, z
	// towards us.
	LightDir [3]float64
	// Darken and Lighten: how much darker the shaded side and how much lighter
	// the lit side is than the colour itself (0–1).
	Darken, Lighten float64
	Gloss           float64 // how strong the gloss is
	Sharpness       float64 // how small and sharp the gloss is (an exponent)
	BounceLight     float64 // light back from below, on the lower edge

	// Hollow: only a puffed rim round glass, as the empty ones in Gehør.
	Hollow bool
	// Edge is the width of a hollow one's rim, as a share of the thickest
	// half-width.
	Edge float64
	// Night: the glass of a hollow one is dark, for the dark theme.
	Night bool

	// Color: the whole shape in one colour. Nil: each pixel keeps its own.
	Color color.Color
	// Oversample is how many samples there are along each side of a pixel.
	Oversample int
}

// Default is the candy of Gehør, with the ball's depth.
func Default() Params {
	return Params{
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

// field is the shape as a height field, S × S samples a pixel: what the
// cushion and the metal share.
type field struct {
	W, H, S, w, h int
	alpha         []float64    // each pixel's coverage
	rgb           [][3]float64 // each pixel's colour
	body, glass   []bool       // each sample: in the shape, in the glass
	height        []float64    // each sample's height
	thickness     float64      // the thickest half-width, in samples
	sink          []float64    // metal: how deeply embossed, 0–1 (nil: not)
}

// buildField reads the shape in src and raises it (steps 1–3). Nil: no shape.
func buildField(src image.Image, v Params) *field {
	return buildFieldWith(src, v, true)
}

// buildFieldWith is buildField; without withColor the shape's colours are
// not read (metal has no colour of its own): three numbers a pixel saved.
func buildFieldWith(src image.Image, v Params, withColor bool) *field {
	if v.Oversample < 1 {
		v.Oversample = 1
	}
	if v.Height == 0 {
		v.Height = 1
	}
	W, H, S := src.Bounds().Dx(), src.Bounds().Dy(), v.Oversample
	f := &field{W: W, H: H, S: S, w: W * S, h: H * S}

	// 1. the shape
	f.alpha = readCover(src, !withColor)
	if withColor {
		f.rgb = readColours(src, v.Color)
	}
	f.sampleBody()

	// 2. the distance to the edge
	dist := InsideDistance(f.body, f.w, f.h)
	for _, d := range dist {
		f.thickness = math.Max(f.thickness, d)
	}
	if f.thickness == 0 {
		return nil
	}
	depth := v.Depth * f.thickness
	if v.DepthPx > 0 {
		depth = v.DepthPx * float64(S)
	}
	f.glass = make([]bool, len(f.body))
	if v.Hollow {
		rim := math.Max(1, v.Edge*f.thickness)
		splitRim(f.body, f.glass, dist, rim)
		dist = InsideDistance(f.body, f.w, f.h)
		depth = rim / 2 // a round tube
	}

	// 3. the height
	if v.Profile == Balloon && !v.Hollow {
		f.height = balloon(f.body, f.w, f.h)
		for i, u := range f.height {
			f.height[i] = 2 * math.Sqrt(u)
		}
	} else {
		f.height = domeHeight(f.body, dist, math.Max(depth, 0.5),
			v.Profile)
	}
	for i := range f.height {
		f.height[i] *= v.Height
	}
	if r := int(math.Round(v.Smoothing * float64(S))); r > 0 {
		f.height = boxBlur(f.height, f.w, f.h, r)
		f.height = boxBlur(f.height, f.w, f.h, r)
	}
	return f
}

// readCover is how much of each pixel in src the shape covers, 0–1. A
// plain coverage picture can be read straight, without making a colour
// of each pixel first.
func readCover(src image.Image, straight bool) []float64 {
	b := src.Bounds()
	W, H := b.Dx(), b.Dy()
	alpha := make([]float64, W*H)
	if cover, ok := src.(*image.Alpha); ok && straight {
		for y := range H {
			row := cover.Pix[y*cover.Stride:]
			for x := range W {
				alpha[y*W+x] = float64(row[x]) / 255
			}
		}
		return alpha
	}
	for y := range H {
		for x := range W {
			_, _, _, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			alpha[y*W+x] = float64(a) / 0xffff
		}
	}
	return alpha
}

// readColours is the colour of each pixel in src, or one in them all.
// RGBA gives colours already multiplied by the coverage; that is divided
// out again.
func readColours(src image.Image, one color.Color) [][3]float64 {
	b := src.Bounds()
	W, H := b.Dx(), b.Dy()
	rgb := make([][3]float64, W*H)
	for y := range H {
		for x := range W {
			c := one
			if c == nil {
				c = src.At(b.Min.X+x, b.Min.Y+y)
			}
			r, g, bl, a := c.RGBA()
			if a > 0 {
				rgb[y*W+x] = [3]float64{float64(r) / float64(a),
					float64(g) / float64(a),
					float64(bl) / float64(a)}
			}
		}
	}
	return rgb
}

// sampleBody finds the samples that lie in the shape: those at least
// half covered.
func (f *field) sampleBody() {
	f.body = make([]bool, f.w*f.h)
	s := float64(f.S)
	threads.For(f.h, func(_, lo, hi int) { // a kernel: rows of its own
		for y := lo; y < hi; y++ {
			fy := (float64(y) + 0.5) / s
			for x := range f.w {
				fx := (float64(x) + 0.5) / s
				f.body[y*f.w+x] = f.coverAt(fx, fy) >= 0.5
			}
		}
	})
}

// coverAt is the coverage at the point (fx, fy), in pixels: a blend of
// the four pixels whose middles lie round it.
func (f *field) coverAt(fx, fy float64) float64 {
	fx, fy = fx-0.5, fy-0.5
	x0, y0 := int(math.Floor(fx)), int(math.Floor(fy))
	tx, ty := fx-float64(x0), fy-float64(y0)
	p := func(x, y int) float64 {
		if x < 0 || y < 0 || x >= f.W || y >= f.H {
			return 0
		}
		return f.alpha[y*f.W+x]
	}
	return (p(x0, y0)*(1-tx)+p(x0+1, y0)*tx)*(1-ty) +
		(p(x0, y0+1)*(1-tx)+p(x0+1, y0+1)*tx)*ty
}

// splitRim makes a full shape an empty one: what lies rim or more from
// the edge goes from body to glass. dist is each sample's distance to
// the edge.
func splitRim(body, glass []bool, dist []float64, rim float64) {
	for i, d := range dist {
		if body[i] && d >= rim {
			body[i], glass[i] = false, true
		}
	}
}

// domeHeight is the height of each sample in body. It rises from the
// edge as the profile says and is flat from depth and inwards. (Balloon
// has no curve of its own here: it rises as Sphere does.)
func domeHeight(body []bool, dist []float64, depth float64,
	p Profile) []float64 {
	height := make([]float64, len(body))
	for i, t := range dist {
		if !body[i] {
			continue
		}
		u := math.Min(t, depth) / depth
		switch p {
		case Chamfer:
			height[i] = depth * u // a straight slope
		case Arc:
			height[i] = depth * math.Sin(u*math.Pi/2)
		default:
			height[i] = depth * math.Sqrt(1-(1-u)*(1-u))
		}
	}
	return height
}

// at is the height at sample (x, y), the edge held beyond it.
func (f *field) at(x, y int) float64 {
	x, y = max(0, min(f.w-1, x)), max(0, min(f.h-1, y))
	return f.height[y*f.w+x]
}

// Cushion turns the shape in src into a cushion, as large as src.
func Cushion(src image.Image, v Params) *image.NRGBA {
	f := buildField(src, v)
	if f == nil {
		b := src.Bounds()
		return image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	}
	W, H, S, w := f.W, f.H, f.S, f.w
	alpha, rgb, body, glass := f.alpha, f.rgb, f.body, f.glass
	at := f.at

	// 4. the light
	lx, ly, lz := norm(v.LightDir[0], v.LightDir[1], v.LightDir[2])
	hx, hy, hz := norm(lx, ly, lz+1)
	out := image.NewNRGBA(image.Rect(0, 0, W, H))
	n := float64(S * S)
	for py := 0; py < H; py++ {
		for px := 0; px < W; px++ {
			c := rgb[py*W+px]
			if v.Color == nil && alpha[py*W+px] == 0 {
				c = neighbourColor(rgb, alpha, W, H, px, py)
			}
			shades := [][3]float64{darken(c, v.Darken),
				darken(c, 0.12), c, lighten(c, v.Lighten)}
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
						gx := (at(x+1, y) - at(x-1, y)) / 2
						gy := (at(x, y+1) - at(x, y-1)) / 2
						nx, ny, nz := norm(-gx, -gy, 1)
						diffuse := math.Max(0, nx*lx+ny*ly+nz*lz)
						gloss := math.Pow(math.Max(0,
							nx*hx+ny*hy+nz*hz),
							v.Sharpness)
						col := Ramp(shades, []float64{
							0, 0.35, 0.75, 1,
						}, diffuse)
						bounce := math.Max(0, ny) * (1 - nz) * v.BounceLight
						for k := range col {
							col[k] += (1 - col[k]) * (gloss*v.Gloss + bounce)
						}
						sr, sg, sb, sa = sr+col[0], sg+col[1], sb+col[2], sa+1
					}
				}
			}
			if sa <= 0 {
				continue
			}
			toByte := func(v float64) uint8 {
				return uint8(math.Min(255, v/sa*255+0.5))
			}
			out.SetNRGBA(px, py, color.NRGBA{toByte(sr),
				toByte(sg), toByte(sb), uint8(sa/n*255 + 0.5)})
		}
	}
	return out
}

// balloon solves ∇²u = −1 inside the shape, u = 0 outside, by Gauss–Seidel
// on a coarse grid first and then finer and finer (twice as fine each
// time, with the coarse answer to begin from). For a disc of radius R,
// u = (R² − r²)/4, so 2√u is a hemisphere.
func balloon(mask []bool, w, h int) []float64 {
	u := make([]float64, w*h)
	if w > 48 && h > 48 {
		cw, ch := w/2, h/2
		coarse := make([]bool, cw*ch)
		for y := 0; y < ch; y++ {
			for x := 0; x < cw; x++ {
				n := 0
				for _, i := range [4]int{
					2*y*w + 2*x, 2*y*w + 2*x + 1,
					(2*y+1)*w + 2*x, (2*y+1)*w + 2*x + 1,
				} {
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
					// u grows with the length squared
					u[y*w+x] = 4 * cu[min(ch-1, y/2)*cw+
						min(cw-1, x/2)]
				}
			}
		}
	}
	rounds := 40
	if w <= 48 || h <= 48 {
		rounds = 400
	}
	at := func(x, y int) float64 {
		if x < 0 || y < 0 || x >= w || y >= h {
			return 0
		}
		return u[y*w+x]
	}
	for r := 0; r < rounds; r++ {
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if mask[y*w+x] {
					u[y*w+x] = (at(x-1, y) + at(x+1, y) +
						at(x, y-1) + at(x, y+1) + 1) / 4
				}
			}
		}
	}
	return u
}

// neighbourColor is the colour of the nearest covered pixel, for the edge
// that grows out into a pixel which was empty in src.
func neighbourColor(rgb [][3]float64, alpha []float64,
	W, H, x, y int) [3]float64 {
	for r := 1; r <= 3; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				xx, yy := x+dx, y+dy
				if xx >= 0 && yy >= 0 && xx < W && yy < H &&
					alpha[yy*W+xx] > 0 {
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

// Ramp is a blend through colours at stops, at t.
func Ramp(cols [][3]float64, stop []float64, t float64) [3]float64 {
	t = math.Max(0, math.Min(1, t))
	for i := 1; i < len(stop); i++ {
		if t <= stop[i] {
			u := (t - stop[i-1]) / (stop[i] - stop[i-1])
			a, b := cols[i-1], cols[i]
			return [3]float64{a[0] + (b[0]-a[0])*u,
				a[1] + (b[1]-a[1])*u, a[2] + (b[2]-a[2])*u}
		}
	}
	return cols[len(cols)-1]
}

// boxBlur is a box blur of radius r, first across, then down.
//
// The sum slides: for each new sample one value comes into the window
// and one leaves, so the work is the same however wide the window is.
// The answer is put back in v, and v is returned.
func boxBlur(v []float64, w, h, r int) []float64 {
	scratch := make([]float64, len(v))
	// kernels: each thread smooths lines of its own (threads.For)
	threads.For(h, func(_, lo, hi int) { // across
		slidingMean(v, scratch, w, lo, hi, 1, w, r)
	})
	threads.For(w, func(_, lo, hi int) { // down
		slidingMean(scratch, v, h, lo, hi, w, 1, r)
	})
	return v
}

// slidingMean smooths lines lo to hi, each m long: step is the distance
// between two samples of a line, stride the distance between two lines.
// A kernel: it allocates nothing.
func slidingMean(inn, out []float64, m, lo, hi, step, stride, r int) {
	for l := lo; l < hi; l++ {
		p := l * stride
		sum, nums := 0.0, 0
		for i := 0; i <= r && i < m; i++ { // the window round the first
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

// InsideDistance gives, for each sample in the shape, how far it lies
// from the edge, in samples (0 outside): Felzenszwalb and Huttenlocher,
// first along the columns, then along the rows.
func InsideDistance(mask []bool, w, h int) []float64 {
	const infinite = 1e12
	g := make([]float64, w*h)
	for i, inside := range mask {
		if inside {
			g[i] = infinite
		}
	}
	// working room for each thread: kernels may not allocate
	n, c := max(w, h), threads.Count()
	fs, ds := make([]float64, c*n), make([]float64, c*n)
	zs, vs := make([]float64, c*(n+1)), make([]int, c*n)
	room := func(k int) (f, d, z []float64, v []int) {
		return fs[k*n : (k+1)*n], ds[k*n : (k+1)*n],
			zs[k*(n+1) : (k+1)*(n+1)], vs[k*n : (k+1)*n]
	}
	threads.For(w, func(k, lo, hi int) { // the columns
		f, d, z, v := room(k)
		for x := lo; x < hi; x++ {
			for y := 0; y < h; y++ {
				f[y] = g[y*w+x]
			}
			edt1(f[:h], d[:h], v[:h], z[:h+1])
			for y := 0; y < h; y++ {
				g[y*w+x] = d[y]
			}
		}
	})
	threads.For(h, func(k, lo, hi int) { // the rows
		f, d, z, v := room(k)
		for y := lo; y < hi; y++ {
			copy(f[:w], g[y*w:(y+1)*w])
			edt1(f[:w], d[:w], v[:w], z[:w+1])
			for x := 0; x < w; x++ {
				g[y*w+x] = math.Sqrt(d[x])
			}
		}
	})
	return g
}

// edt1 is the squared distance along one line.
func edt1(f, d []float64, v []int, z []float64) {
	n := len(f)
	k := 0
	v[0] = 0
	z[0], z[1] = math.Inf(-1), math.Inf(1)
	for q := 1; q < n; q++ {
		var s float64
		for {
			p := v[k]
			s = ((f[q] + float64(q*q)) - (f[p] + float64(p*p))) /
				float64(2*q-2*p)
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
