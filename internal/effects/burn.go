package effects

import (
	"math"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Words burnt into the piano's wood (Popup.Wood). Each letter is red-hot as
// it is written, glows on the wood round it, and cools to a burn with the
// grain showing through.
//
// The letters, a line round them and their glow are drawn once, as the words
// come, each in a row of one picture as large as the wood. A frame then lays
// strips of that picture over the wood in the colours the letters now have:
// two for the cold ones and three for each that is still hot, all of one
// texture. The strips end where the wood does, and so does the glow.

// burning is the picture of the words now in the wood. It is kept, and drawn
// over for the next ones, for as long as the wood has the same size.
type burning struct {
	rt   rl.RenderTexture2D
	w, h int32        // a row, in pixels
	at   rl.Rectangle // the row on the canvas, on whole pixels
}

// A row is one of the three in the picture, by where it begins, counted in
// rows, and how large it is drawn. Between them is room for what reaches out
// of one.
type row struct{ top, scale float32 }

var (
	letterRow = row{0, 1}
	edgeRow   = row{1.25, 1}
	// a glow has nothing sharp in it, so half the pixels do
	glowRow = row{2.5, 0.5}
)

// burnRows is how many rows high the picture is.
const burnRows = 3.25

// top is where the row r begins in the picture, on a whole pixel.
func (b *burning) top(r row) float32 {
	return float32(int(r.top * float32(b.h)))
}

// The reach of the line round the letters, of the cut's lit or dark rim, and
// of the glow, as shares of the size the letters are drawn at.
const (
	edgeReach = 0.024
	rimReach  = 0.028
	glowReach = 0.17
)

// make draws the words of p, in the font f, into the picture.
func (b *burning) make(f rl.Font, p *Popup) {
	if f.Texture.ID == 0 || p.Wood.Height <= 0 {
		return // no window, or no wood
	}
	view, offset := look.ViewScale()
	dots := look.DrawScale()
	scale := view * dots // pixels to a canvas unit
	w := int32(math.Ceil(float64(p.Wood.Width * scale)))
	h := int32(math.Ceil(float64(p.Wood.Height * scale)))
	if b.rt.ID == 0 || b.w != w || b.h != h {
		if b.rt.ID != 0 {
			rl.UnloadRenderTexture(b.rt)
		}
		b.w, b.h = w, h
		b.rt = rl.LoadRenderTexture(w, int32(burnRows*float32(h)))
		rl.SetTextureFilter(b.rt.Texture, rl.FilterBilinear)
		rl.SetTextureWrap(b.rt.Texture, rl.WrapClamp)
	}
	snap := func(v, offset float32) float32 {
		offset *= dots
		whole := math.Round(float64(offset + v*scale))
		return (float32(whole) - offset) / scale
	}
	b.at = rl.NewRectangle(snap(p.Wood.X, offset.X),
		snap(p.Wood.Y, offset.Y), float32(w)/scale, float32(h)/scale)

	size := p.Size * look.TextScale()
	caps := float32(rl.GetGlyphInfo(f, 'H').OffsetY) * size /
		float32(f.BaseSize)
	x := (p.lineX(f, 0) - b.at.X) * scale
	y := (p.Y - caps - b.at.Y) * scale
	size *= scale
	write := func(r row, dx, dy float64, alpha uint8) {
		rl.DrawTextEx(f, p.Text, rl.NewVector2(
			(x+float32(dx))*r.scale,
			b.top(r)+(y+float32(dy))*r.scale),
			size*r.scale, 0, rl.NewColor(255, 255, 255, alpha))
	}
	round := func(r row, copies int, reach float64, alpha uint8) {
		for i := range copies {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) /
				float64(copies))
			write(r, cos*reach, sin*reach, alpha)
		}
	}
	rl.BeginTextureMode(b.rt)
	// white all over, so the soft edges stay white
	rl.ClearBackground(rl.NewColor(255, 255, 255, 0))
	const srcAlpha, rest, one, add = 0x0302, 0x0303, 1, 0x8006
	rl.SetBlendFactorsSeparate(srcAlpha, rest, one, rest, add, add)
	rl.BeginBlendMode(rl.BlendCustomSeparate)
	write(letterRow, 0, 0, 255)
	write(edgeRow, 0, 0, 255)
	round(edgeRow, 12, float64(size*edgeReach), 255)
	const rings = 4
	for ring := rings; ring > 0; ring-- {
		round(glowRow, 12, float64(size)*glowReach*
			float64(ring)/rings, 14)
	}
	rl.EndBlendMode()
	rl.EndTextureMode()
}

// CarryBurnt moves the words in the wood with it, and reports whether they
// then stand right: not when the wood has another size, for which they must
// be burnt anew.
func (s *Stage) CarryBurnt(wood rl.Rectangle) bool {
	for i := range s.Popups {
		p := &s.Popups[i]
		if !p.burnt() {
			continue
		}
		if !near(p.Wood.Width, wood.Width) ||
			!near(p.Wood.Height, wood.Height) {
			return false
		}
		by := rl.NewVector2(wood.X-p.Wood.X, wood.Y-p.Wood.Y)
		p.X, p.Y, p.Wood = p.X+by.X, p.Y+by.Y, wood
		at := &s.burning.at
		at.X, at.Y = at.X+by.X, at.Y+by.Y
		s.FlashCentre = rl.Vector2Add(s.FlashCentre, by)
	}
	return true
}

// near reports whether two measures are the same but for a rounding.
func near(a, b float32) bool { return max(a-b, b-a) < 0.05 }

// brand is how a burn looks in a wood: the letters' own colour, and that of
// the rim of the cut, which lies a little under them, or over.
type brand struct {
	ink, rim rl.Color
	down     float32
}

var (
	// burnt black-brown in pale wood, the lower edge of the cut in the
	// light
	inPale = brand{rl.NewColor(52, 28, 14, 228),
		rl.NewColor(255, 232, 200, 170), 1}
	// dark wood is burnt through to the pale wood in it, and the upper
	// edge of the cut lies in the shade
	inDark = brand{rl.NewColor(232, 194, 146, 235),
		rl.NewColor(20, 11, 6, 230), -1}
)

// brandNow is how a burn looks in the wood of the theme.
func brandNow() brand {
	w := look.Wood
	if int(w.R)+int(w.G)+int(w.B) < 3*100 {
		return inDark
	}
	return inPale
}

// The colours of what is hot: a letter as it is written and on its way to
// cold, its glow, and the char that one which stays hot has burnt round it.
var (
	whiteHot = rl.NewColor(255, 222, 116, 255)
	redHot   = rl.NewColor(214, 50, 24, 255)
	glowing  = rl.NewColor(255, 120, 30, 255)
	charred  = rl.NewColor(30, 12, 6, 255)
)

// cooling is how long a letter takes from written to cold, in seconds.
const cooling = 0.28

// heat is how hot letter i is, t seconds after the first was written: 1 as
// it is written, 0 when it is cold.
func (p *Popup) heat(i int, t float64) float32 {
	if i < 0 {
		return 0
	}
	if p.Hot {
		return 1
	}
	return 1 - float32(min(1, max(0, (t-float64(i)/typeRate)/cooling)))
}

// hotInk is the colour of a letter so hot, in a wood where it is cold as
// cold.
func hotInk(cold rl.Color, heat float32) rl.Color {
	if heat > 0.5 {
		return look.Mix(redHot, whiteHot, heat*2-1)
	}
	return look.Mix(cold, redHot, heat*2)
}

// drawBurnt lays the letters written so far over the wood, t seconds after
// the first was written; alpha is how much of them is left as they go.
func (p *Popup) drawBurnt(b *burning, f rl.Font, t, alpha float64) {
	n := min(len(p.letters), int(t*typeRate)+1)
	if b.rt.ID == 0 || n == 0 {
		return
	}
	size := p.Size * look.TextScale()
	left := p.lineX(f, 0) - b.at.X
	// edge is where letter i begins, from the wood's left end
	edge := func(i int) float32 {
		wide := p.lines[0].wide
		if i < len(p.letters) {
			wide = p.letters[i].left
		}
		return left + wide*size/float32(f.BaseSize)
	}
	fade := func(c rl.Color, by float32) rl.Color {
		c.A = uint8(float64(c.A) * alpha * float64(by))
		return c
	}
	hot := n // the first letter that is still hot
	for hot > 0 && p.heat(hot-1, t) > 0 {
		hot--
	}
	rl.SetTexture(b.rt.Texture.ID)
	rl.Begin(rl.Quads)
	defer func() {
		rl.End()
		rl.SetTexture(0)
	}()
	reach := size * glowReach
	// warm lays the glow's row in colour c, as strong as the letters are
	// hot: even from one to the next, and out to nothing at both ends
	warm := func(c rl.Color) {
		before := p.heat(hot-1, t)
		if hot == 0 {
			before = p.heat(0, t)
			b.strip(glowRow, edge(0)-reach, edge(0), 0,
				fade(c, 0), fade(c, before))
		}
		for i := hot; i < n; i++ {
			now := p.heat(i, t)
			b.strip(glowRow, edge(i), edge(i+1), 0,
				fade(c, before), fade(c, now))
			before = now
		}
		b.strip(glowRow, edge(n), edge(n)+reach, 0, fade(c, before),
			fade(c, 0))
	}
	cold := brandNow()
	if p.Hot {
		// it stays hot, and is read by the char round it
		warm(charred)
		warm(charred)
	} else {
		if hot < n {
			warm(glowing)
		}
		rim, ink := fade(cold.rim, 1), fade(cold.ink, 1)
		b.strip(letterRow, edge(0), edge(n), size*rimReach*cold.down,
			rim, rim)
		b.strip(letterRow, edge(0), edge(hot), 0, ink, ink)
	}
	for i := hot; i < n; i++ {
		h := p.heat(i, t)
		line, ink := fade(charred, h), fade(hotInk(cold.ink, h), 1)
		b.strip(edgeRow, edge(i), edge(i+1), 0, line, line)
		b.strip(letterRow, edge(i), edge(i+1), 0, ink, ink)
	}
}

// strip lays one row of the picture over the wood from x0 to x1, counted
// from its left end, down units lower: in the colour c0 at the left and c1
// at the right.
func (b *burning) strip(r row, x0, x1, down float32, c0, c1 rl.Color) {
	x0, x1 = max(0, x0), min(b.at.Width, x1)
	if x1 <= x0 || c0.A == 0 && c1.A == 0 {
		return
	}
	u0, u1 := x0/b.at.Width*r.scale, x1/b.at.Width*r.scale
	// a render texture is upside down
	high := float32(b.rt.Texture.Height)
	v0 := 1 - b.top(r)/high
	v1 := v0 - r.scale*float32(b.h)/high
	y0 := b.at.Y + down
	y1 := y0 + b.at.Height
	x0, x1 = b.at.X+x0, b.at.X+x1
	rl.Color4ub(c0.R, c0.G, c0.B, c0.A)
	rl.TexCoord2f(u0, v0)
	rl.Vertex2f(x0, y0)
	rl.TexCoord2f(u0, v1)
	rl.Vertex2f(x0, y1)
	rl.Color4ub(c1.R, c1.G, c1.B, c1.A)
	rl.TexCoord2f(u1, v1)
	rl.Vertex2f(x1, y1)
	rl.TexCoord2f(u1, v0)
	rl.Vertex2f(x1, y0)
}
