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

type SugarKey struct {
	Colour   rl.Color
	Filled   bool
	Heart    bool
	Star     bool
	Flame    bool
	Core     bool // the yellow heart of the flame, drawn over it
	Gear     bool // a cog, for the settings
	Note     bool // a note, for the score
	Metal    bool // polished metal (gold, silver, bronze), not candy
	Bevelled bool // that metal bevelled, as the score box (metalLook 1)
	Blend    bool // mirror and bevel together (metalLook 2)
	Flags    int  // the note's flags: 0 a crotchet, 1 an eighth … 4
	Hub      bool // the cog round the camera: a wide hub
	Night    bool // an empty one in the dark theme: its glass dark, not pale
	Emboss   bool // satin metal as a plate, the shape struck into it
	// Satin: in this Satin metal (Satin.go), not candy
	Satin string
}

// bakeName is the key as it names its baked picture: written as %+v
// wrote it when the fields had small letters, so the pictures baked
// then are found still.
func (k SugarKey) bakeName() string {
	return fmt.Sprintf("{c:%+v filled:%v heart:%v star:%v flame:%v"+
		" core:%v gear:%v note:%v metal:%v bevelled:%v blend:%v"+
		" flags:%v hub:%v night:%v emboss:%v satin:%v}",
		k.Colour, k.Filled, k.Heart, k.Star, k.Flame, k.Core, k.Gear,
		k.Note, k.Metal, k.Bevelled, k.Blend, k.Flags, k.Hub, k.Night,
		k.Emboss, k.Satin)
}

var SugarCache = map[SugarKey]rl.Texture2D{}

type rgba struct{ r, g, b, a float64 } // premultiplied

func solid(c [3]float64, a float64) rgba {
	return rgba{c[0] * a, c[1] * a, c[2] * a, a}
}

func Light(c rl.Color, k float64) [3]float64 {
	f := func(v uint8) float64 { x := float64(v) / 255; return x + (1-x)*k }
	return [3]float64{f(c.R), f(c.G), f(c.B)}
}

func Dark(c rl.Color, k float64) [3]float64 {
	f := func(v uint8) float64 { return float64(v) / 255 * (1 - k) }
	return [3]float64{f(c.R), f(c.G), f(c.B)}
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

// InShape reports whether a point (in texture pixels) lies in the shape of
// size s, scaled by f about its middle (f < 1 for the inner edge of a rim).
func InShape(key SugarKey, x, y, s, f float64) bool {
	r := s / 2 * 0.86
	cx, cy := s/2, s/2
	x, y = cx+(x-cx)/f, cy+(y-cy)/f
	switch {
	case key.Heart:
		return heartDist(x, y, cx, cy, r) <= 0
	case key.Flame:
		return inFlame(x, y, cx, cy, r, key.Core)
	case key.Note:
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
		if key.Flags == 1 {
			return inFlag(x, y, cx, cy, r) // the eighth note's own
		}
		for k := range key.Flags {
			// more: thin ones, each lower down the stem, with room
			// between them
			if inThinFlag(x, y-r*0.27*float64(k), cx, cy, r) {
				return true
			}
		}
		return false
	case key.Gear:
		// eight rounded teeth round a ring, a hole in the middle
		d := math.Hypot(x-cx, y-cy)
		a := math.Atan2(y-cy, x-cx)
		hole, teeth, broad := 0.3, 8.0, 0.15
		if key.Hub {
			// round the camera: more teeth, and broader, so it
			// reads as a cog and not a sun
			hole, teeth, broad = GearHub, 10, 0.5
		}
		t := math.Max(0, math.Min(1, (math.Cos(teeth*a)+broad)*1.6))
		return d <= r*(0.74+0.26*t) && d >= r*hole
	case key.Star:
		round := r * 0.1
		return polyDist(x, y+r*0.05, starCorners(cx, cy, r-round))-round <= 0
	}
	return math.Hypot(x-cx, y-cy) <= r
}

// flamePoints are the outline of a flame, in units of its radius, y down:
// a round foot, the main tongue leaning up to the right, a smaller tongue
// on the left.
var flamePoints = [][2]float64{
	{0, 0.95}, {0.5, 0.84}, {0.78, 0.5}, {0.82, 0.08}, {0.66, -0.3},
	{0.44, -0.6}, {0.34, -1.0}, {0.12, -0.62}, {-0.04, -0.34},
	{-0.2, -0.46}, {-0.36, -0.76}, {-0.52, -0.42}, {-0.76, -0.08},
	{-0.82, 0.3}, {-0.66, 0.68}, {-0.36, 0.9},
}

// smooth rounds a closed outline by cutting its corners (Chaikin), n times.
func smooth(p [][2]float64, n int) [][2]float64 {
	for ; n > 0; n-- {
		q := make([][2]float64, 0, 2*len(p))
		for i := range p {
			a, b := p[i], p[(i+1)%len(p)]
			q = append(q,
				[2]float64{0.75*a[0] + 0.25*b[0],
					0.75*a[1] + 0.25*b[1]},
				[2]float64{0.25*a[0] + 0.75*b[0],
					0.25*a[1] + 0.75*b[1]})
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

// insideDistance is material.InsideDistance on a square of side n.
func insideDistance(mask []bool, n int) []float64 {
	return InsideDistance(mask, n, n)
}

// SugarTexture paints a ball, heart or star once: the mask of the shape,
// its height as a cushion, the light on that cushion, and 4 × 4 samples a
// pixel taken together.
func SugarTexture(key SugarKey) rl.Texture2D {
	if t, ok := SugarCache[key]; ok {
		return t
	}
	if key.Satin != "" { // metal: worked out by pute
		t := satinSugar(key)
		if t.ID != 0 { // 0: still worked out (bake.Later)
			SugarCache[key] = t
		}
		return t
	}
	name := look.NewFingerprint()
	name.Text(key.bakeName())
	work := func() []color.RGBA { return sugarPixels(key) }
	px := bake.Later(MarkMetal(fmt.Sprintf("candy-%x", uint64(name))),
		sugarPx, sugarPx, work)
	if px == nil {
		return rl.Texture2D{} // not done yet: drawn when it is
	}
	t := bake.PixelTexture(sugarPx, sugarPx, px)
	rl.GenTextureMipmaps(&t)
	rl.SetTextureFilter(t, rl.FilterTrilinear)
	SugarCache[key] = t
	return t
}

// sugarPixels works sugarTexture's picture out. No raylib in it: it
// runs on a thread of its own (bake.Later).
func sugarPixels(key SugarKey) []color.RGBA {
	p := newCandyPainter(key)
	pixels := look.BlankPixels(sugarPx, sugarPx,
		rl.NewColor(key.Colour.R, key.Colour.G, key.Colour.B, 0))
	threads.For(sugarPx, func(_, lo, hi int) { // a kernel: rows
		for y := lo; y < hi; y++ {
			for x := range sugarPx {
				if sum := p.sumPixel(x, y); sum.a > 0 {
					pixels[y*sugarPx+x] = sum.pixel()
				}
			}
		}
	})
	return pixels
}

// sampleShape tells for each of the square's samples if it lies in
// key's shape.
func sampleShape(key SugarKey) []bool {
	in := make([]bool, sugarN*sugarN)
	threads.For(sugarN, func(_, lo, hi int) { // a kernel: rows
		for y := lo; y < hi; y++ {
			row := in[y*sugarN:]
			fy := (float64(y) + 0.5) / sugarSS
			for x := range sugarN {
				fx := (float64(x) + 0.5) / sugarSS
				row[x] = InShape(key, fx, fy, sugarPx, 1)
			}
		}
	})
	return in
}

// candyPainter is what every sample of a candy picture needs. All of it
// is made before the kernel runs, for a kernel must allocate nothing.
type candyPainter struct {
	key    SugarKey
	body   []bool    // what is puffed up: the whole shape, or the rim
	inside []bool    // the glass inside an empty one
	height []float64 // each sample's height
	glass  rgba      // the glass's colour
	light  [3]float64
	half   [3]float64 // between the light and the eye, for the shine
	shades [][3]float64
	stops  []float64
}

// newCandyPainter raises key's shape and sets its light.
func newCandyPainter(key SugarKey) *candyPainter {
	r := float64(sugarPx) / 2 * 0.86 * sugarSS // in samples
	p := &candyPainter{key: key, body: sampleShape(key),
		inside: make([]bool, sugarN*sugarN)}
	depth := r * sugarDepth(key)
	if !key.Filled {
		rim := r * 0.2 // the same width all round
		splitRim(p.body, p.inside, insideDistance(p.body, sugarN),
			rim)
		depth = rim / 2 // a round tube
	}
	p.height = domeHeight(p.body, insideDistance(p.body, sugarN),
		depth, Sphere)

	p.glass = solid(Light(key.Colour, 0.82), 0.5)
	if key.Night { // in the dark, dark glass
		p.glass = solid(Dark(key.Colour, 0.7), 0.4)
	}
	lx, ly, lz := norm(-0.45, -0.6, 0.66) // top left, towards us
	hx, hy, hz := norm(lx, ly, lz+1)
	p.light, p.half = [3]float64{lx, ly, lz}, [3]float64{hx, hy, hz}
	p.shades = [][3]float64{Dark(key.Colour, 0.42),
		Dark(key.Colour, 0.12), Light(key.Colour, 0),
		Light(key.Colour, 0.3)}
	p.stops = []float64{0, 0.35, 0.75, 1}
	return p
}

// sumPixel adds up the samples of the pixel (px, py).
func (p *candyPainter) sumPixel(px, py int) rgba {
	var sum rgba
	for sy := range sugarSS {
		for sx := range sugarSS {
			x, y := px*sugarSS+sx, py*sugarSS+sy
			switch i := y*sugarN + x; {
			case p.inside[i]:
				sum = sum.plus(p.glass)
			case p.body[i]:
				sum = sum.plus(p.sample(x, y))
			}
		}
	}
	return sum
}

// sample is the colour of the puffed surface at the sample (x, y).
func (p *candyPainter) sample(x, y int) rgba {
	gx := (p.at(x+1, y) - p.at(x-1, y)) / 2
	gy := (p.at(x, y+1) - p.at(x, y-1)) / 2
	nx, ny, nz := norm(-gx, -gy, 1)
	col, shine := p.paint(nx, ny, nz)
	// light thrown back from below, onto the lower edge
	back := math.Max(0, ny) * (1 - nz) * 0.22
	for k := range col {
		col[k] += (1 - col[k]) * (shine*0.85 + back)
	}
	return rgba{col[0], col[1], col[2], 1}
}

// at is the height at the sample (x, y), the edge held beyond it.
func (p *candyPainter) at(x, y int) float64 {
	x, y = max(0, min(sugarN-1, x)), max(0, min(sugarN-1, y))
	return p.height[y*sugarN+x]
}

// paint is the colour where the surface faces (nx, ny, nz), and its
// shine: candy lit from the top left, or polished metal.
func (p *candyPainter) paint(nx, ny, nz float64) (
	col [3]float64, shine float64) {
	if p.key.Metal { // it has its own glint
		if p.key.Bevelled {
			return bevelShade(p.key.Colour, nx, ny, nz), 0
		}
		if p.key.Blend {
			rim := math.Max(0, (0.45-nz)/0.45) // the edge
			return blendShade(p.key.Colour, nx, ny, nz, rim), 0
		}
		return metalShade(p.key.Colour, nx, ny, nz), 0
	}
	l, h := p.light, p.half
	diffuse := math.Max(0, nx*l[0]+ny*l[1]+nz*l[2])
	shine = math.Pow(math.Max(0, nx*h[0]+ny*h[1]+nz*h[2]), 60)
	return Ramp(p.shades, p.stops, diffuse), shine
}

// plus is c and d added together.
func (c rgba) plus(d rgba) rgba {
	return rgba{c.r + d.r, c.g + d.g, c.b + d.b, c.a + d.a}
}

// pixel is the mean of a pixel's samples, added up in c, as a colour
// that is not premultiplied. c must cover something.
func (c rgba) pixel() color.RGBA {
	const samples = sugarSS * sugarSS
	a := c.a / samples
	to := func(v float64) uint8 {
		return uint8(math.Min(255, v/samples/a*255+0.5))
	}
	return rl.NewColor(to(c.r), to(c.g), to(c.b), uint8(a*255+0.5))
}

// metalShade is the colour of polished metal c where its surface faces
// (nx, ny, nz): it mirrors a bright sky above and a dark floor below,
// with a sharp dark band at the horizon, as metal does; candy only
// lights up. The sky's light is the metal's own colour, nearly white.
func metalShade(c rl.Color, nx, ny, nz float64) [3]float64 {
	// the eye looks along -z: the reflected ray's height is -2·nz·ny
	up := -2 * nz * ny // > 0: it sees the sky
	stops := [][3]float64{
		Dark(c, 0.55),  // the floor, far below
		Light(c, 0.1),  // the floor near the horizon
		Dark(c, 0.72),  // the horizon: the darkest band
		Light(c, 0.35), // the sky low
		Light(c, 0.85), // the sky high: nearly white
	}
	t := math.Max(0, math.Min(1, (up+1)/2))
	col := Ramp(stops, []float64{0, 0.42, 0.5, 0.6, 1}, t)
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
		Dark(c, 0.35),  // the floor
		Light(c, 0.05), // near the horizon
		Dark(c, 0.25),  // the horizon, soft
		Light(c, 0.3),  // the sky low
		Light(c, 0.7),  // the sky high
	}
	t := math.Max(0, math.Min(1, (up+1)/2))
	col := Ramp(stops, []float64{0, 0.3, 0.5, 0.7, 1}, t)
	body := math.Max(0, -0.45*nx-0.6*ny+0.66*nz)
	for k := range col {
		col[k] *= 0.75 + 0.3*body
	}
	if edge > 0 {
		toLight := -nx - ny
		if toLight > 0 {
			col = mixIn(col, [3]float64{1, 1, 1}, 0.55*edge)
		} else {
			col = mixIn(col, Dark(c, 0.55), 0.6*edge)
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
	col := Ramp([][3]float64{Light(c, 0.45), Light(c, 0), Dark(c, 0.15)},
		[]float64{0, 0.5, 1}, (ny*nz+1)/2)
	if nz < 0.8 { // the bevel
		if -nx-ny > 0 {
			return mixIn(col, [3]float64{1, 1, 1}, 0.6)
		}
		return mixIn(col, Dark(c, 0.55), 0.7)
	}
	return col
}

// DrawSugar draws a candy shape whose body has radius r at (cx, cy).
func DrawSugar(cx, cy, r float32, key SugarKey, tint rl.Color) {
	key.Night = look.Dark && !key.Filled
	size := 2 * r / 0.86
	if sugarShaderOn && sugarByShader(key) &&
		drawSugarQuad(cx-size/2, cy-size/2, size, key, tint) {
		return // by the graphics card (candyshader.go)
	}
	t := SugarTexture(key)
	if t.ID == 0 {
		return // worked out on a thread: drawn when it is done
	}
	rl.DrawTexturePro(t, rl.NewRectangle(0, 0, sugarPx, sugarPx),
		rl.NewRectangle(cx-size/2, cy-size/2, size, size),
		rl.Vector2{}, 0, tint)
}

func DrawSugarHeart(cx, cy, r float32, c rl.Color, filled bool) {
	key := SugarKey{Colour: c, Filled: filled, Heart: true}
	DrawSugar(cx, cy, r, key, rl.White)
}

func DrawSugarBall(cx, cy, r float32, c rl.Color, filled bool) {
	DrawSugar(cx, cy, r, SugarKey{Colour: c, Filled: filled}, rl.White)
}

func DrawSugarStar(cx, cy, r float32, filled bool) {
	key := SugarKey{Colour: look.Star, Filled: filled, Star: true}
	DrawSugar(cx, cy, r, key, rl.White)
}

// DrawStarOf draws the star that stands by a count of n stars, on home
// and in an exercise: empty while there are none, as a ball is a ring
// until it is won. A star's points reach out from a small body, so it is
// drawn a little larger than r to look as large as the glyphs beside it.
func DrawStarOf(cx, cy, r float32, n int) {
	DrawSugarStar(cx, cy, r*1.12, n > 0)
}

// DrawSugarBar draws a stick of candy in r: a ball cut in half for its two
// ends, its middle drawn out between them, so it is lit like the balls.
// Upright when r is taller than wide.
func DrawSugarBar(r rl.Rectangle, c rl.Color) {
	t := SugarTexture(SugarKey{Colour: c, Filled: true})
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
		rl.DrawTexturePro(t, rl.NewRectangle(0, 0, n, half),
			rl.NewRectangle(x, top, s, s/2),
			rl.Vector2{}, 0, rl.White)
		rl.DrawTexturePro(t, rl.NewRectangle(0, half-0.5, n, 1),
			rl.NewRectangle(x, top+s/2, s, bottom-top-s),
			rl.Vector2{}, 0, rl.White)
		rl.DrawTexturePro(t, rl.NewRectangle(0, half, n, half),
			rl.NewRectangle(x, bottom-s/2, s, s/2),
			rl.Vector2{}, 0, rl.White)
		return
	}
	s := r.Height / 0.86
	p := (s - r.Height) / 2
	y := r.Y - p
	r.Width = max(r.Width, r.Height)
	left, right := r.X-p, r.X+r.Width+p
	rl.DrawTexturePro(t, rl.NewRectangle(0, 0, half, n),
		rl.NewRectangle(left, y, s/2, s),
		rl.Vector2{}, 0, rl.White)
	rl.DrawTexturePro(t, rl.NewRectangle(half-0.5, 0, 1, n),
		rl.NewRectangle(left+s/2, y, right-left-s, s),
		rl.Vector2{}, 0, rl.White)
	rl.DrawTexturePro(t, rl.NewRectangle(half, 0, half, n),
		rl.NewRectangle(right-s/2, y, s/2, s),
		rl.Vector2{}, 0, rl.White)
}
