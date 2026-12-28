package material

import (
	"image"
	"image/color"
	"math"
	"testing"

	"gehoer/internal/look"
)

// InsideDistance tells each point of a shape how far it is from the edge:
// across a band five wide it counts 1, 2, 3, 2, 1, and outside it is 0.
// All the depth in the game's pictures is made from it.
func TestInsideDistance(t *testing.T) {
	const w, h = 9, 40
	mask := make([]bool, w*h)
	for i := range mask {
		mask[i] = i%w >= 2 && i%w <= 6
	}
	d := InsideDistance(mask, w, h)
	row := d[h/2*w : (h/2+1)*w]
	for x, want := range []float64{0, 0, 1, 2, 3, 2, 1, 0, 0} {
		if math.Abs(row[x]-want) > 1e-9 {
			t.Errorf("column %d is %v from the edge, want %v",
				x, row[x], want)
		}
	}
}

// A clear pixel takes the colour of the nearest that is not, and stays
// clear; what is seen is not touched.
func TestColourTheClear(t *testing.T) {
	red, blue := color.RGBA{200, 0, 0, 255}, color.RGBA{0, 0, 200, 90}
	px := make([]color.RGBA, 7*3)
	px[7], px[13] = red, blue // the ends of the middle row
	colourTheClear(px, 7)
	if px[7] != red || px[13] != blue {
		t.Errorf("what is seen became %v and %v", px[7], px[13])
	}
	for i, c := range px {
		want := color.RGBA{200, 0, 0, 0}
		switch x := i % 7; {
		case i == 7 || i == 13 || x == 3: // seen, or as near to both
			continue
		case x > 3:
			want = color.RGBA{0, 0, 200, 0}
		}
		if c != want {
			t.Errorf("%d, %d is %v, want %v", i%7, i/7, c, want)
		}
	}
}

// The diamond's edge is as light as the diamond: how much of a pixel is
// covered stands in A alone. Multiplied into the colour too, it made a
// dark line round the corners.
func TestDiamondEdgeIsNotDark(t *testing.T) {
	const w, h = 96, 32
	px := diamondPixels(w, h, 12)
	darkest := uint8(255)
	for _, c := range px {
		if c.A == 255 {
			darkest = min(darkest, c.R)
		}
	}
	for i, c := range px {
		if c.R < darkest {
			t.Fatalf("%v at %d, %d; the darkest inside is %d", c,
				i%w, i/w, darkest)
		}
	}
}

// inkOf is how much of a 100 × 100 picture a shape covers, in points.
func inkOf(k SugarKey) (n int) {
	for i := range 100 * 100 {
		x, y := float64(i%100)+0.5, float64(i/100)+0.5
		if InShape(k, x, y, 100, 1) {
			n++
		}
	}
	return n
}

// Every shape keeps clear of the corners of its picture, so nothing is
// cut off, and is solid in the middle, but for the cog, which has a hole
// there.
func TestInShape(t *testing.T) {
	for name, k := range map[string]SugarKey{
		"ball": {}, "heart": {Heart: true}, "star": {Star: true},
		"flame": {Flame: true}, "cog": {Gear: true},
	} {
		for i := range 4 {
			x, y := float64(1+98*(i%2)), float64(1+98*(i/2))
			if InShape(k, x, y, 100, 1) {
				t.Errorf("%s reaches the corner %v, %v",
					name, x, y)
			}
		}
		if solid := InShape(k, 50, 50, 100, 1); solid == k.Gear {
			t.Errorf("%s: solid in the middle: %v", name, solid)
		}
	}
}

// Each flag more on a note is seen: an eighth must not look like a
// crotchet, nor a sixteenth like an eighth.
func TestNoteFlagsDiffer(t *testing.T) {
	seen := map[int]int{}
	for flags := range 5 {
		ink := inkOf(SugarKey{Note: true, Flags: flags})
		if other, ok := seen[ink]; ok {
			t.Errorf("a note with %d flags looks as one with %d",
				flags, other)
		}
		seen[ink] = flags
	}
}

// A picture with nothing in it becomes a picture with nothing in it, as
// large as it was: no crash, and no metal out of nothing.
func TestNothingStaysNothing(t *testing.T) {
	src := image.NewAlpha(image.Rect(0, 0, 7, 5))
	m, ok := MetalDefault("gold")
	if !ok {
		t.Fatal("there is no gold")
	}
	for name, img := range map[string]*image.NRGBA{
		"metal": Metal(src, m), "candy": Cushion(src, Default())} {
		if got := img.Bounds().Size(); got != image.Pt(7, 5) {
			t.Errorf("%s: became %v, want 7 × 5", name, got)
		}
		most := uint8(0)
		for _, v := range img.Pix {
			most = max(most, v)
		}
		if most != 0 {
			t.Errorf("%s: something was drawn", name)
		}
	}
}

// buttonEdges are how light a button's upper and lower edge are, the
// outermost four rows of each, in the middle of the button: above 0
// lighter than the button's own colour, below 0 darker.
func buttonEdges(kind int) (upper, lower int) {
	const n = 58
	px := buttonShadePixels(testButton(kind), n, n)
	light := func(y int) int {
		c := px[y*n+n/2]
		if c.R == 0 { // black: it darkens
			return -int(c.A)
		}
		return int(c.A)
	}
	for y := range 4 {
		upper += light(y)
		lower += light(n - 1 - y)
	}
	return upper, lower
}

// The light falls from the top left. So the upper edge of a raised button
// is light and its lower edge dark, and on a pressed one, a dent, it is
// the other way round. That is how one sees that it is pressed.
func TestPressedButtonIsLitTheOtherWay(t *testing.T) {
	if up, low := buttonEdges(shadeFlat); up <= 0 || low >= 0 {
		t.Errorf("at rest: upper edge %d, lower %d,"+
			" want light over dark", up, low)
	}
	if up, low := buttonEdges(shadeDent); up >= 0 || low <= 0 {
		t.Errorf("pressed: upper edge %d, lower %d,"+
			" want dark over light", up, low)
	}
	if buttonLookOf(true) == buttonLookOf(false) {
		t.Error("a pressed button looks as one at rest")
	}
}

// Large buttons of nearly the same size share a picture, so a round
// button that grows and shrinks does not stop the game to make a new one
// at every size. It is stretched by a sixteenth at most, which is not
// seen. A small one keeps its exact size.
func TestSteps(t *testing.T) {
	pictures := map[int]bool{}
	for size := float32(200); size <= 300; size++ {
		n := steps(size) // counted in half units
		pictures[n] = true
		if off := float32(n)/2/size - 1; off > 0.0625 ||
			off < -0.0625 {
			t.Errorf("%v is drawn from a picture of %v",
				size, float32(n)/2)
		}
	}
	if len(pictures) > 12 {
		t.Errorf("growing from 200 to 300 takes %d pictures",
			len(pictures))
	}
	if a, b := steps(10), steps(10.5); a != 20 || b != 21 {
		t.Errorf("10 and 10.5 became %d and %d, want 20 and 21", a, b)
	}
}

// A disc's picture is a disc, whatever size it is made in: its corners are
// half as large as it is wide, to the step they are counted in, and never
// larger: then two of its sides are cut off flat.
func TestDiscStaysRound(t *testing.T) {
	for d := float32(10); d <= 400; d += 0.1 {
		r := d / 2
		key, _ := buttonKeyOf(d, d, look.Corners{r, r, r, r}, shadeFlat)
		if off := key.w - 2*key.c[0]; off < 0 || off > 2 {
			t.Errorf("%v wide: a corner of %d in a picture of %d",
				d, key.c[0], key.w)
		}
	}
}

// A corner larger than half the button on purpose, such as the outermost
// one in a bar, stays as large as it is.
func TestLargeCornerStays(t *testing.T) {
	key, _ := buttonKeyOf(100, 60, look.Corners{50, 8, 8, 8}, shadeFlat)
	if key.c[0] != 100 {
		t.Errorf("the corner is %d, want 100", key.c[0])
	}
}

// Bronze, silver and gold are told apart by their colour: the colour the
// metal's text is written in differs by 30 steps or more, red, green and
// blue counted together.
func TestMedalsDiffer(t *testing.T) {
	d := func(a, b uint8) int { return int(max(a, b) - min(a, b)) }
	for i, name := range FaceMetals {
		next := FaceMetals[(i+1)%len(FaceMetals)]
		a, b := ChipColour(name), ChipColour(next)
		if n := d(a.R, b.R) + d(a.G, b.G) + d(a.B, b.B); n < 30 {
			t.Errorf("%s and %s are only %d apart", name, next, n)
		}
	}
}

// A note's stem stands flush with the right side of its head: where the
// head is widest, it ends where the stem does.
func TestNoteStemMeetsItsHead(t *testing.T) {
	const s = 2000.0
	right := func(y0, y1 float64) float64 {
		most := 0.0
		for y := y0 * s; y < y1*s; y += 2 {
			for x := s * 0.4; x < s*0.7; x++ {
				if InShape(SugarKey{Note: true}, x, y, s, 1) {
					most = max(most, x)
				}
			}
		}
		return most / s
	}
	stem := right(0.2, 0.6)
	head := right(0.718, 0.8) // under the stem's foot
	if off := math.Abs(stem - head); off > 0.001 {
		t.Errorf("the stem ends at %.4f of the picture, the head at "+
			"%.4f", stem, head)
	}
}
