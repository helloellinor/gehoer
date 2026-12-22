package kit

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The puffed name: letters blown up like balloons and lit from the top
// left (PuffPixels).

// ringSize is the side of the picture these tests puff up.
const ringSize = 64

// ring is the cover of a thick ring, as an «o»: 1 where there is ink, 0
// where there is none, between at its soft edge.
func ring() []float64 {
	cover := make([]float64, ringSize*ringSize)
	for i := range cover {
		x := float64(i%ringSize) + 0.5 - ringSize/2
		y := float64(i/ringSize) + 0.5 - ringSize/2
		// 7 is half the stroke's width, 20 the middle of the stroke
		d := 7 - math.Abs(math.Hypot(x, y)-20)
		cover[i] = max(0, min(1, d+0.5))
	}
	return cover
}

// goldenPuffs are the puffed ring as it is meant to look, made very small:
// 8 × 8 fields, each the mean of its part of the picture, written as red,
// green, blue and cover, two hexadecimal digits each.
//
// They are means, and not a fingerprint of every pixel, since a Mac and
// CI's Linux round the last digit differently: some pixels may differ by
// one. One step up or down is allowed. The price is that a very small
// change slips by: letters 9 % higher are noticed, 3 % higher are not.
//
// When one fails, puffed letters look different. If you did not mean it,
// find out what did it. If you did, look at the new letters in the game
// (go run ./cmd/preview OUT mac), then paste the rows the test prints in
// place of the old ones. (internal/material keeps its pictures the same
// way, in picture_test.go.)
var goldenPuffs = []struct {
	name string
	ink  rl.Color
	want string
}{
	{"black ink, glossy as liquorice", rl.NewColor(3, 3, 3, 255), `
00000000 00000000 05050511 18181853 11111153 02020211 00000000 00000000
00000000 1a1a1a48 6d6d6df0 444444ff 2c2c2cff 242424f0 07070748 00000000
04040411 595959f0 1a1a1af5 0808087b 0909097b 1d1d1df5 171717f0 01010111
12121253 333333ff 0404047b 00000000 00000000 1111117b 202020ff 02020253
0c0c0c53 252525ff 0505057b 00000000 00000000 2020207b 232323ff 02020253
02020211 1f1f1ff0 1f1f1ff5 1616167b 2a2a2a7b 5d5d5df5 0f0f0ff0 01010111
00000000 06060648 171717f0 242424ff 2c2c2cff 111111f0 04040448 00000000
00000000 00000000 01010111 06060653 06060653 01010111 00000000 00000000
`},
	{"pale ink, shaded both ways", rl.NewColor(208, 204, 196, 255), `
00000000 00000000 0e0e0e11 47464453 45434153 0d0d0d11 00000000 00000000
00000000 3f3e3d48 d4d2cdf0 d1cec7ff ccc8c1ff bfbcb4f0 37353348 00000000
0e0e0d11 d0cdc8f0 a5a29cf5 43423f7b 4948457b bab6aff5 b3b0a9f0 0b0b0a11
45444153 cecac3ff 43413f7b 00000000 00000000 615f5c7b c5c2baff 2f2e2c53
42413e53 cac6beff 4f4d4a7b 00000000 00000000 6866637b c1bdb6ff 2a292753
0d0d0c11 bab7b0f0 bfbbb4f5 65635f7b 6b69677b d3d0cbf5 95938df0 09090911
00000000 33323048 a9a6a0f0 c3c0b8ff c0bdb6ff 95928df0 26252448 00000000
00000000 00000000 0a0a0911 2c2b2953 2b2a2953 09090911 00000000 00000000
`},
}

// Puffed letters look as they did, in black and in pale ink.
func TestGoldenPuff(t *testing.T) {
	for _, c := range goldenPuffs {
		t.Run(c.name, func(t *testing.T) {
			got := smallPicture(PuffPixels(ring(), ringSize,
				ringSize, 7, 1, c.ink))
			if !sameSmall(got, c.want) {
				t.Errorf("changed. It is now:%s", got)
			}
		})
	}
}

// smallPicture makes a picture of ringSize small, as goldenPuffs has it.
func smallPicture(px []color.RGBA) (small string) {
	const side = ringSize / 8
	for i := range 64 {
		var r, g, b, a float64
		for k := range side * side {
			x, y := i%8*side+k%side, i/8*side+k/side
			c := px[y*ringSize+x]
			cover := float64(c.A) / 255
			r += float64(c.R) * cover
			g += float64(c.G) * cover
			b += float64(c.B) * cover
			a += float64(c.A)
		}
		between := " "
		if i%8 == 0 {
			between = "\n"
		}
		const n = side * side
		small += between + fmt.Sprintf("%02x%02x%02x%02x",
			int(r/n+0.5), int(g/n+0.5), int(b/n+0.5),
			int(a/n+0.5))
	}
	return small
}

// sameSmall tells whether two small pictures are the same, but for one
// step up or down in each number.
func sameSmall(a, b string) bool {
	x := strings.Join(strings.Fields(a), "")
	y := strings.Join(strings.Fields(b), "")
	if len(x) != len(y) {
		return false
	}
	for i := 0; i < len(x); i += 2 {
		p, errP := strconv.ParseInt(x[i:i+2], 16, 32)
		q, errQ := strconv.ParseInt(y[i:i+2], 16, 32)
		if errP != nil || errQ != nil || max(p-q, q-p) > 1 {
			return false
		}
	}
	return true
}

// The puff keeps the letters' own edge: each pixel is covered as much as
// the ink covers it, and where there is no ink nothing is drawn.
func TestPuffKeepsTheShape(t *testing.T) {
	cover := ring()
	px := PuffPixels(cover, ringSize, ringSize, 7, 1,
		rl.NewColor(3, 3, 3, 255))
	for i, c := range px {
		if d := float64(c.A)/255 - cover[i]; math.Abs(d) > 0.003 {
			t.Fatalf("pixel %d, %d is covered %d of 255, want %.0f",
				i%ringSize, i/ringSize, c.A, 255*cover[i])
		}
	}
}

// A round disc blown up as a balloon becomes half a ball: as high in the
// middle as it is wide from there to the edge.
func TestBalloonOfADiscIsHalfABall(t *testing.T) {
	const n, r = 41, 15.0
	mask := make([]bool, n*n)
	for i := range mask {
		x, y := float64(i%n-n/2), float64(i/n-n/2)
		mask[i] = math.Hypot(x, y) < r
	}
	u := balloon(mask, n, n)
	if top := 2 * math.Sqrt(u[n/2*n+n/2]); math.Abs(top-r) > 0.5 {
		t.Errorf("the middle is %.2f high, want about %v", top, r)
	}
	if u[0] != 0 {
		t.Errorf("outside the disc it is %v high, want 0", u[0])
	}
}

// halve makes four pixels into one. A clear pixel has no colour to give:
// red beside nothing becomes a thinner red, never a darker one, or every
// letter would have a dirty edge.
func TestHalveKeepsTheColourAtAnEdge(t *testing.T) {
	red, none := color.RGBA{200, 0, 0, 255}, color.RGBA{}
	px, w, h := halve([]color.RGBA{
		red, none, red, red,
		none, none, red, red,
	}, 4, 2)
	want := []color.RGBA{{200, 0, 0, 64}, red}
	if w != 2 || h != 1 || !slices.Equal(px, want) {
		t.Errorf("%v, %d × %d, want %v, 2 × 1", px, w, h, want)
	}
}

// blur evens out a bump and leaves what is even alone, also at the
// picture's edge, where there is nothing outside to take from.
func TestBlur(t *testing.T) {
	const w, h = 7, 5
	even := slices.Repeat([]float64{3}, w*h)
	for i, v := range blur(even, w, h, 2) {
		if math.Abs(v-3) > 1e-9 {
			t.Errorf("point %d of an even field became %v", i, v)
		}
	}
	bump := make([]float64, w*h)
	bump[2*w+3] = 9
	out := blur(bump, w, h, 1)
	// nine points share it: itself and the eight round it
	for _, i := range []int{2*w + 3, 1*w + 2, 3*w + 4} {
		if math.Abs(out[i]-1) > 1e-9 {
			t.Errorf("point %d is %v, want 1", i, out[i])
		}
	}
	if out[2*w+5] != 0 {
		t.Errorf("two points away it is %v, want 0", out[2*w+5])
	}
}
