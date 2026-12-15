package game

import (
	"fmt"
	"image/color"
	"math"

	"gehoer/internal/threads"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Sugar: the candy ball, heart and star of the studio (the ball and heart
// first came from Kommunikator, Sukkerkule.kt). All three are made the same
// way, so they belong to one world: the flat shape is blown up like a
// cushion from its edge (a ball becomes a sphere), and one light from the
// top left falls on it. The shading, the shine and the soft light that
// comes back from below all follow the shape itself. Filled is active; the
// empty one is a puffed rim around pale glass. Each is painted once into a
// texture.

const (
	sugarPx = 128 // the texture size
	sugarSS = 4   // samples along each side of a pixel
	sugarN  = sugarPx * sugarSS
)

type sugarKey struct {
	c        rl.Color
	filled   bool
	heart    bool
	star     bool
	flame    bool
	core     bool // the yellow heart of the flame, drawn over it
	gear     bool // a cog, for the settings
	note     bool // a note, for the score
	metal    bool // polished metal (gold, silver, bronze), not candy
	bevelled bool // that metal bevelled, as the score box (metalLook 1)
	blend    bool // mirror and bevel together (metalLook 2)
	flags    int  // the note's flags: 0 a crotchet, 1 an eighth … 4
	hub      bool // the cog round the camera: a wide hub
	night    bool // an empty one in the dark theme: its glass dark, not pale
	emboss   bool // satin metal as a plate, the shape struck into it
	// satin: in this satin metal (satin.go), not candy
	satin string
}

var sugarCache = map[sugarKey]rl.Texture2D{}

type rgba struct{ r, g, b, a float64 } // premultiplied

func (d rgba) over(s rgba) rgba {
	k := 1 - s.a
	return rgba{s.r + d.r*k, s.g + d.g*k, s.b + d.b*k, s.a + d.a*k}
}

func solid(c [3]float64, a float64) rgba { return rgba{c[0] * a, c[1] * a, c[2] * a, a} }

func light(c rl.Color, k float64) [3]float64 {
	f := func(v uint8) float64 { x := float64(v) / 255; return x + (1-x)*k }
	return [3]float64{f(c.R), f(c.G), f(c.B)}
}

func dark(c rl.Color, k float64) [3]float64 {
	f := func(v uint8) float64 { return float64(v) / 255 * (1 - k) }
	return [3]float64{f(c.R), f(c.G), f(c.B)}
}

// ramp is a gradient through colours at stops, at t.
func ramp(cols [][3]float64, stops []float64, t float64) [3]float64 {
	t = math.Max(0, math.Min(1, t))
	for i := 1; i < len(stops); i++ {
		if t <= stops[i] {
			u := (t - stops[i-1]) / (stops[i] - stops[i-1])
			a, b := cols[i-1], cols[i]
			return [3]float64{a[0] + (b[0]-a[0])*u, a[1] + (b[1]-a[1])*u, a[2] + (b[2]-a[2])*u}
		}
	}
	return cols[len(cols)-1]
}

// heartDist is the signed distance to the heart: a square on its point with
// a circle on each upper side, as wide as the ball.
func heartDist(x, y, cx, cy, r float64) float64 {
	k := r / 1.207
	my := cy + k*0.1035
	rr := k / math.Sqrt2
	dia := (math.Abs(x-cx) + math.Abs(y-my) - k) / math.Sqrt2
	c1 := math.Hypot(x-(cx-k/2), y-(my-k/2)) - rr
	c2 := math.Hypot(x-(cx+k/2), y-(my-k/2)) - rr
	return math.Min(dia, math.Min(c1, c2))
}

// starCorners are the ten corners of a five-pointed star.
func starCorners(cx, cy, r float64) [10][2]float64 {
	var p [10][2]float64
	for i := range p {
		rad := r
		if i%2 == 1 {
			rad *= 0.5
		}
		a := -math.Pi/2 + float64(i)*math.Pi/5
		p[i] = [2]float64{cx + rad*math.Cos(a), cy + rad*math.Sin(a)}
	}
	return p
}

// polyDist is the signed distance to a polygon, negative inside.
func polyDist(x, y float64, p [10][2]float64) float64 {
	d, inside := math.Inf(1), false
	for i, j := 0, len(p)-1; i < len(p); j, i = i, i+1 {
		ax, ay, bx, by := p[j][0], p[j][1], p[i][0], p[i][1]
		ex, ey := bx-ax, by-ay
		t := math.Max(0, math.Min(1, ((x-ax)*ex+(y-ay)*ey)/(ex*ex+ey*ey)))
		d = math.Min(d, math.Hypot(x-ax-t*ex, y-ay-t*ey))
		if (ay > y) != (by > y) && x < ax+(y-ay)/(by-ay)*ex {
			inside = !inside
		}
	}
	if inside {
		return -d
	}
	return d
}

// inShape reports whether a point (in texture pixels) lies in the shape of
// size s, scaled by f about its middle (f < 1 for the inner edge of a rim).
func inShape(key sugarKey, x, y, s, f float64) bool {
	r := s / 2 * 0.86
	cx, cy := s/2, s/2
	x, y = cx+(x-cx)/f, cy+(y-cy)/f
	switch {
	case key.heart:
		return heartDist(x, y, cx, cy, r) <= 0
	case key.flame:
		return inFlame(x, y, cx, cy, r, key.core)
	case key.note:
		// a note: a tilted head, its stem up the right, and its flags
		// one under the other down the stem
		hx, hy := cx-r*0.28, cy+r*0.58
		a := -0.35
		dx, dy := x-hx, y-hy
		u := (dx*math.Cos(a) + dy*math.Sin(a)) / (r * 0.42)
		v := (-dx*math.Sin(a) + dy*math.Cos(a)) / (r * 0.3)
		if u*u+v*v <= 1 {
			return true
		}
		if x >= cx+r*0.02 && x <= cx+r*0.17 && y >= cy-r*0.98 && y <= cy+r*0.5 {
			return true
		}
		if key.flags == 1 {
			return inFlag(x, y, cx, cy, r) // the eighth note's own
		}
		for k := range key.flags {
			// more: thin ones, each lower down the stem, with room
			// between them
			if inThinFlag(x, y-r*0.27*float64(k), cx, cy, r) {
				return true
			}
		}
		return false
	case key.gear:
		// eight rounded teeth round a ring, a hole in the middle
		d := math.Hypot(x-cx, y-cy)
		a := math.Atan2(y-cy, x-cx)
		hole, teeth, broad := 0.3, 8.0, 0.15
		if key.hub {
			// round the camera: more teeth, and broader, so it reads as a cog and not a sun
			hole, teeth, broad = gearHub, 10, 0.5
		}
		t := math.Max(0, math.Min(1, (math.Cos(teeth*a)+broad)*1.6))
		return d <= r*(0.74+0.26*t) && d >= r*hole
	case key.star:
		round := r * 0.1
		return polyDist(x, y+r*0.05, starCorners(cx, cy, r-round))-round <= 0
	}
	return math.Hypot(x-cx, y-cy) <= r
}

// flamePoints are the outline of a flame, in units of its radius, y down:
// a round foot, the main tongue leaning up to the right, a smaller tongue
// on the left.
var flamePoints = [][2]float64{
	{0, 0.95}, {0.5, 0.84}, {0.78, 0.5}, {0.82, 0.08}, {0.66, -0.3}, {0.44, -0.6}, {0.34, -1.0},
	{0.12, -0.62}, {-0.04, -0.34}, {-0.2, -0.46}, {-0.36, -0.76}, {-0.52, -0.42}, {-0.76, -0.08},
	{-0.82, 0.3}, {-0.66, 0.68}, {-0.36, 0.9},
}

// smooth rounds a closed outline by cutting its corners (Chaikin), n times.
func smooth(p [][2]float64, n int) [][2]float64 {
	for ; n > 0; n-- {
		q := make([][2]float64, 0, 2*len(p))
		for i := range p {
			a, b := p[i], p[(i+1)%len(p)]
			q = append(q, [2]float64{0.75*a[0] + 0.25*b[0], 0.75*a[1] + 0.25*b[1]},
				[2]float64{0.25*a[0] + 0.75*b[0], 0.25*a[1] + 0.75*b[1]})
		}
		p = q
	}
	return p
}

var flameSmooth = smooth(flamePoints, 4)

// inFlame reports whether a point lies in the flame, or its yellow core:
// smaller, lower, and without the side tongue's full reach.
func inFlame(x, y, cx, cy, r float64, core bool) bool {
	s, dy := r, 0.0
	if core {
		s, dy = r*0.5, r*0.42
	}
	// the point moved into the flame's own units, so its outline is never
	// rebuilt: this runs for every sample of every pixel
	return inPoly((x-cx)/s, (y-cy-dy)/s, flameSmooth)
}

// inPoly reports whether a point lies inside a closed outline.
// inFlag reports whether (x, y) is in the top flag of a note of radius r
// at (cx, cy): it leaves the top of the stem and curls down to the right.
func inFlag(x, y, cx, cy, r float64) bool {
	return inPoly(x, y, [][2]float64{
		{cx + r*0.1, cy - r*0.98}, {cx + r*0.5, cy - r*0.6},
		{cx + r*0.66, cy - r*0.2}, {cx + r*0.55, cy + r*0.1},
		{cx + r*0.5, cy - r*0.22}, {cx + r*0.15, cy - r*0.5},
	})
}

// inThinFlag is a narrower, shorter flag, for a note of two flags or
// more: thin enough that the ones under it stand apart.
func inThinFlag(x, y, cx, cy, r float64) bool {
	t := cy - r*0.98 // the top of the stem
	return inPoly(x, y, [][2]float64{
		{cx + r*0.1, t}, {cx + r*0.42, t + r*0.2},
		{cx + r*0.56, t + r*0.42}, {cx + r*0.5, t + r*0.62},
		{cx + r*0.45, t + r*0.42}, {cx + r*0.15, t + r*0.15},
	})
}

func inPoly(x, y float64, p [][2]float64) bool {
	in := false
	for i, j := 0, len(p)-1; i < len(p); j, i = i, i+1 {
		ax, ay, bx, by := p[j][0], p[j][1], p[i][0], p[i][1]
		if (ay > y) != (by > y) && x < ax+(y-ay)/(by-ay)*(bx-ax) {
			in = !in
		}
	}
	return in
}

// edt1 is the squared distance transform of one line (Felzenszwalb).
func edt1(f []float64, d []float64, v []int, z []float64) {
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

// insideDistance gives, for every sample in the mask, how far it lies from
// the edge of the shape, in samples (0 outside).
func insideDistance(mask []bool, n int) []float64 {
	const inf = 1e12
	g := make([]float64, n*n)
	for i, in := range mask {
		if in {
			g[i] = inf
		}
	}
	// working room for each thread: kernels may not allocate (Sak 235)
	c := threads.Count()
	fs, ds := make([]float64, c*n), make([]float64, c*n)
	zs, vs := make([]float64, c*(n+1)), make([]int, c*n)
	room := func(k int) (f, d, z []float64, v []int) {
		return fs[k*n : (k+1)*n], ds[k*n : (k+1)*n],
			zs[k*(n+1) : (k+1)*(n+1)], vs[k*n : (k+1)*n]
	}
	threads.For(n, func(k, lo, hi int) { // the columns
		f, d, z, v := room(k)
		for x := lo; x < hi; x++ {
			for y := 0; y < n; y++ {
				f[y] = g[y*n+x]
			}
			edt1(f, d, v, z)
			for y := 0; y < n; y++ {
				g[y*n+x] = d[y]
			}
		}
	})
	threads.For(n, func(k, lo, hi int) { // the rows
		f, d, z, v := room(k)
		for y := lo; y < hi; y++ {
			copy(f, g[y*n:(y+1)*n])
			edt1(f, d, v, z)
			for x := 0; x < n; x++ {
				g[y*n+x] = math.Sqrt(d[x])
			}
		}
	})
	return g
}

// sugarTexture paints a ball, heart or star once: the mask of the shape,
// its height as a cushion, the light on that cushion, and 4 × 4 samples a
// pixel taken together.
func sugarTexture(key sugarKey) rl.Texture2D {
	if t, ok := sugarCache[key]; ok {
		return t
	}
	if key.satin != "" { // metal: worked out by pute
		t := satinSugar(key)
		if t.ID != 0 { // 0: still worked out (bakedLater)
			sugarCache[key] = t
		}
		return t
	}
	name := fingerprint(14695981039346656037)
	name.text(fmt.Sprintf("%+v", key))
	work := func() []color.RGBA { return sugarPixels(key) }
	px := bakedLater(fmt.Sprintf("candy-%x", uint64(name)),
		sugarPx, sugarPx, work)
	if px == nil {
		return rl.Texture2D{} // not done yet: drawn when it is
	}
	t := pixelTexture(sugarPx, sugarPx, px)
	rl.GenTextureMipmaps(&t)
	rl.SetTextureFilter(t, rl.FilterTrilinear)
	sugarCache[key] = t
	return t
}

// sugarPixels works sugarTexture's picture out. No raylib in it: it
// runs on a thread of its own (bakedLater).
func sugarPixels(key sugarKey) []color.RGBA {
	const n, s = sugarN, float64(sugarPx)
	r := s / 2 * 0.86
	body := make([]bool, n*n)            // what is puffed up: the whole shape, or the rim
	glass := make([]bool, n*n)           // the pale glass inside an empty one
	threads.For(n, func(_, lo, hi int) { // a kernel: rows of its own
		for y := lo; y < hi; y++ {
			py := (float64(y) + 0.5) / sugarSS
			for x := 0; x < n; x++ {
				px := (float64(x) + 0.5) / sugarSS
				body[y*n+x] = inShape(key, px, py, s, 1)
			}
		}
	})
	rim := r * 0.2 * sugarSS // the width of an empty one's rim, the same all round
	if !key.filled {
		// the rim is all that lies within its width of the edge; the rest is glass
		for i, d := range insideDistance(body, n) {
			if body[i] && d >= rim {
				body[i], glass[i] = false, true
			}
		}
	}
	dist := insideDistance(body, n)
	// how deep the cushion is: a ball is a sphere; a heart and a star are
	// puffed less; an empty rim is a round tube
	depth := r * sugarSS
	switch {
	case !key.filled:
		depth = rim / 2
	case key.heart:
		depth = r * 0.62 * sugarSS
	case key.star:
		depth = r * 0.42 * sugarSS
	case key.flame:
		depth = r * 0.5 * sugarSS
	case key.gear:
		depth = r * 0.22 * sugarSS
	case key.note:
		depth = r * 0.16 * sugarSS
	}
	height := make([]float64, n*n)
	for i, t := range dist {
		if body[i] {
			u := math.Min(t, depth) / depth
			height[i] = depth * math.Sqrt(1-(1-u)*(1-u))
		}
	}
	at := func(x, y int) float64 {
		x, y = max(0, min(n-1, x)), max(0, min(n-1, y))
		return height[y*n+x]
	}
	lx, ly, lz := -0.45, -0.6, 0.66 // the light: top left, towards us
	ll := math.Sqrt(lx*lx + ly*ly + lz*lz)
	lx, ly, lz = lx/ll, ly/ll, lz/ll
	hx, hy, hz := lx, ly, lz+1
	hl := math.Sqrt(hx*hx + hy*hy + hz*hz)
	hx, hy, hz = hx/hl, hy/hl, hz/hl
	shades := [][3]float64{dark(key.c, 0.42), dark(key.c, 0.12),
		light(key.c, 0), light(key.c, 0.3)}
	stops := []float64{0, 0.35, 0.75, 1} // made here: kernels cannot
	// paint is the colour where the surface faces (nx, ny, nz), and its
	// shine: candy lit from the top left, or polished metal
	paint := func(nx, ny, nz float64) ([3]float64, float64) {
		if key.metal {
			if key.bevelled {
				return bevelShade(key.c, nx, ny, nz), 0
			}
			if key.blend {
				rim := math.Max(0, (0.45-nz)/0.45) // the edge
				return blendShade(key.c, nx, ny, nz, rim), 0
			}
			return metalShade(key.c, nx, ny, nz), 0 // its own glint
		}
		diffuse := math.Max(0, nx*lx+ny*ly+nz*lz)
		spec := math.Pow(math.Max(0, nx*hx+ny*hy+nz*hz), 60)
		return ramp(shades, stops, diffuse), spec
	}

	pixels := blankPixels(sugarPx, sugarPx, rl.NewColor(key.c.R, key.c.G, key.c.B, 0))
	threads.For(sugarPx, func(_, lo, hi int) { // a kernel: rows
		for py := lo; py < hi; py++ {
			for px := 0; px < sugarPx; px++ {
				var sum rgba
				for sy := 0; sy < sugarSS; sy++ {
					for sx := 0; sx < sugarSS; sx++ {
						x, y := px*sugarSS+sx, py*sugarSS+sy
						i := y*n + x
						switch {
						case glass[i]:
							c := solid(light(key.c, 0.82), 0.5)
							if key.night {
								c = solid(dark(key.c, 0.7), 0.4) // in the dark, dark glass
							}
							sum = rgba{sum.r + c.r, sum.g + c.g, sum.b + c.b, sum.a + c.a}
						case body[i]:
							gx := (at(x+1, y) - at(x-1, y)) / 2
							gy := (at(x, y+1) - at(x, y-1)) / 2
							nx, ny, nz := -gx, -gy, 1.0
							nl := math.Sqrt(nx*nx + ny*ny + nz*nz)
							nx, ny, nz = nx/nl, ny/nl, nz/nl
							col, spec := paint(nx, ny, nz)
							// light thrown back from below, onto the lower edge
							back := math.Max(0, ny) * (1 - nz) * 0.22
							for k := range col {
								col[k] += (1 - col[k]) * (spec*0.85 + back)
							}
							sum = rgba{sum.r + col[0], sum.g + col[1], sum.b + col[2], sum.a + 1}
						}
					}
				}
				a := sum.a / (sugarSS * sugarSS)
				if a <= 0 {
					continue
				}
				to := func(v float64) uint8 { return uint8(math.Min(255, v/(sugarSS*sugarSS)/a*255+0.5)) }
				pixels[py*sugarPx+px] = rl.NewColor(to(sum.r), to(sum.g), to(sum.b), uint8(a*255+0.5))
			}
		}
	})
	return pixels
}

// metalShade is the colour of polished metal c where its surface faces
// (nx, ny, nz): it mirrors a bright sky above and a dark floor below,
// with a sharp dark band at the horizon, as metal does; candy only
// lights up. The sky's light is the metal's own colour, nearly white.
func metalShade(c rl.Color, nx, ny, nz float64) [3]float64 {
	// the eye looks along -z: the reflected ray's height is -2·nz·ny
	up := -2 * nz * ny // > 0: it sees the sky
	stops := [][3]float64{
		dark(c, 0.55),  // the floor, far below
		light(c, 0.1),  // the floor near the horizon
		dark(c, 0.72),  // the horizon: the darkest band
		light(c, 0.35), // the sky low
		light(c, 0.85), // the sky high: nearly white
	}
	t := math.Max(0, math.Min(1, (up+1)/2))
	col := ramp(stops, []float64{0, 0.42, 0.5, 0.6, 1}, t)
	// the body: lit from the top left, darker turned away, so it reads
	// round and not as a flat disc
	body := math.Max(0, -0.45*nx-0.6*ny+0.66*nz)
	// a hard white glint where it faces the light square on
	glint := math.Pow(math.Max(0, nz*0.6-ny*0.55-nx*0.4), 18)
	for k := range col {
		col[k] *= 0.62 + 0.45*body
		col[k] += (1 - col[k]) * math.Min(1, glint)
	}
	return col
}

// blendShade is the two together (metalLook 2): the mirror of
// metalShade with its horizon softened, and round the edge the bevel of
// Fasa, bright where it turns to the top left, dark where it turns away.
// edge is how near the rim it is, 0 inside to 1 at it.
func blendShade(c rl.Color, nx, ny, nz, edge float64) [3]float64 {
	up := -2 * nz * ny
	stops := [][3]float64{
		dark(c, 0.35),  // the floor
		light(c, 0.05), // near the horizon
		dark(c, 0.25),  // the horizon, soft
		light(c, 0.3),  // the sky low
		light(c, 0.7),  // the sky high
	}
	t := math.Max(0, math.Min(1, (up+1)/2))
	col := ramp(stops, []float64{0, 0.3, 0.5, 0.7, 1}, t)
	body := math.Max(0, -0.45*nx-0.6*ny+0.66*nz)
	for k := range col {
		col[k] *= 0.75 + 0.3*body
	}
	if edge > 0 {
		toLight := -nx - ny
		if toLight > 0 {
			col = mixIn(col, [3]float64{1, 1, 1}, 0.55*edge)
		} else {
			col = mixIn(col, dark(c, 0.55), 0.6*edge)
		}
	}
	glint := math.Pow(math.Max(0, nz*0.6-ny*0.55-nx*0.4), 24)
	return mixIn(col, [3]float64{1, 1, 1}, math.Min(1, glint))
}

// bevelShade is metal c bevelled as the score box (Fasa) where a ball
// faces (nx, ny, nz): its face a soft gradient from light at the top,
// and round its edge a bevel, bright where it turns to the top left,
// dark where it turns away.
func bevelShade(c rl.Color, nx, ny, nz float64) [3]float64 {
	col := ramp([][3]float64{light(c, 0.45), light(c, 0), dark(c, 0.15)},
		[]float64{0, 0.5, 1}, (ny*nz+1)/2)
	if nz < 0.8 { // the bevel
		if -nx-ny > 0 {
			return mixIn(col, [3]float64{1, 1, 1}, 0.6)
		}
		return mixIn(col, dark(c, 0.55), 0.7)
	}
	return col
}

// drawSugar draws a candy shape whose body has radius r at (cx, cy).
func drawSugar(cx, cy, r float32, key sugarKey, tint rl.Color) {
	key.night = darkTheme && !key.filled
	size := 2 * r / 0.86
	if sugarShaderOn && sugarByShader(key) &&
		drawSugarQuad(cx-size/2, cy-size/2, size, key, tint) {
		return // by the graphics card (candyshader.go)
	}
	t := sugarTexture(key)
	if t.ID == 0 {
		return // worked out on a thread: drawn when it is done
	}
	rl.DrawTexturePro(t, rl.NewRectangle(0, 0, sugarPx, sugarPx), rl.NewRectangle(cx-size/2, cy-size/2, size, size), rl.Vector2{}, 0, tint)
}

func drawSugarHeart(cx, cy, r float32, c rl.Color, filled bool) {
	drawSugar(cx, cy, r, sugarKey{c: c, filled: filled, heart: true}, rl.White)
}

func drawSugarBall(cx, cy, r float32, c rl.Color, filled bool) {
	drawSugar(cx, cy, r, sugarKey{c: c, filled: filled}, rl.White)
}

func drawSugarStar(cx, cy, r float32, filled bool) {
	drawSugar(cx, cy, r, sugarKey{c: colStar, filled: filled, star: true}, rl.White)
}

// drawSugarBar draws a stick of candy in r: a ball cut in half for its two
// ends, its middle drawn out between them, so it is lit like the balls.
// Upright when r is taller than wide.
func drawSugarBar(r rl.Rectangle, c rl.Color) {
	t := sugarTexture(sugarKey{c: c, filled: true})
	if t.ID == 0 {
		return // worked out on a thread: drawn when it is done
	}
	const half, n = sugarPx / 2, sugarPx
	if r.Height > r.Width {
		// standing: the ends at the top and the bottom
		s := r.Width / 0.86 // the texture's size for a body this wide
		p := (s - r.Width) / 2
		x := r.X - p
		r.Height = max(r.Height, r.Width)
		top, bottom := r.Y-p, r.Y+r.Height+p
		rl.DrawTexturePro(t, rl.NewRectangle(0, 0, n, half), rl.NewRectangle(x, top, s, s/2), rl.Vector2{}, 0, rl.White)
		rl.DrawTexturePro(t, rl.NewRectangle(0, half-0.5, n, 1), rl.NewRectangle(x, top+s/2, s, bottom-top-s), rl.Vector2{}, 0, rl.White)
		rl.DrawTexturePro(t, rl.NewRectangle(0, half, n, half), rl.NewRectangle(x, bottom-s/2, s, s/2), rl.Vector2{}, 0, rl.White)
		return
	}
	s := r.Height / 0.86
	p := (s - r.Height) / 2
	y := r.Y - p
	r.Width = max(r.Width, r.Height)
	left, right := r.X-p, r.X+r.Width+p
	rl.DrawTexturePro(t, rl.NewRectangle(0, 0, half, n), rl.NewRectangle(left, y, s/2, s), rl.Vector2{}, 0, rl.White)
	rl.DrawTexturePro(t, rl.NewRectangle(half-0.5, 0, 1, n), rl.NewRectangle(left+s/2, y, right-left-s, s), rl.Vector2{}, 0, rl.White)
	rl.DrawTexturePro(t, rl.NewRectangle(half, 0, half, n), rl.NewRectangle(right-s/2, y, s/2, s), rl.Vector2{}, 0, rl.White)
}
