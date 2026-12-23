package material

import (
	"bytes"
	"encoding/json"
	"image/color"
	"math"
	"math/rand"
	"os/exec"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// ringSize is the side of the picture the golden puffs are made in.
const ringSize = 64

// ring is the cover of a thick ring, as an «o»: 1 where there is ink, 0
// where there is none, between at its soft edge.
func ring() []float64 {
	return coverOf(ringSize, ringSize, func(x, y float64) float64 {
		// 7 is half the stroke's width, 20 the middle of the stroke
		return 7.5 - math.Abs(math.Hypot(x, y)-20)
	})
}

// puffedRing is the ring puffed up in ink.
func puffedRing(ink rl.Color) []color.RGBA {
	return PuffPixels(ring(), ringSize, ringSize, 7, 1, ink)
}

// coverOf is a w × h picture's cover, by at, which is given how far each
// pixel's middle lies from the picture's.
func coverOf(w, h int, at func(x, y float64) float64) []float64 {
	cover := make([]float64, w*h)
	for i := range cover {
		x := float64(i%w) + 0.5 - float64(w)/2
		y := float64(i/w) + 0.5 - float64(h)/2
		cover[i] = max(0, min(1, at(x, y)))
	}
	return cover
}

// goldenPuffs are the puffed ring as it is meant to look (see golden).
var goldenPuffs = []struct {
	name string
	ink  rl.Color
	want golden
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

// Puffed ink looks as it did, in black and in pale ink. The price of
// golden's small means: letters 9 % higher are noticed, 3 % are not.
func TestGoldenPuff(t *testing.T) {
	for _, c := range goldenPuffs {
		t.Run(c.name, func(t *testing.T) {
			px := puffedRing(c.ink)
			checkGolden(t, px, ringSize, ringSize, c.want)
		})
	}
}

// The puff keeps the letters' own edge: each pixel is covered as much as
// the ink covers it, and where there is no ink nothing is drawn.
func TestPuffKeepsTheShape(t *testing.T) {
	cover := ring()
	for i, c := range puffedRing(rl.NewColor(3, 3, 3, 255)) {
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

// boxBlur evens out a bump and leaves what is even alone, also at the
// picture's edge, where there is nothing outside to take from.
func TestBoxBlur(t *testing.T) {
	const w, h = 7, 5
	even := slices.Repeat([]float64{3}, w*h)
	for i, v := range boxBlur(even, w, h, 2) {
		if math.Abs(v-3) > 1e-9 {
			t.Errorf("point %d of an even field became %v", i, v)
		}
	}
	bump := make([]float64, w*h)
	bump[2*w+3] = 9
	out := boxBlur(bump, w, h, 1)
	// nine points share it: itself and the eight round it
	for _, i := range []int{2*w + 3, 1*w + 2, 3*w + 4} {
		if math.Abs(out[i]-1) > 1e-9 {
			t.Errorf("point %d is %v, want 1", i, out[i])
		}
	}
	if d := out[2*w+5]; math.Abs(d) > 1e-9 {
		t.Errorf("two points away it is %v, want 0", d)
	}
}

// inkShape is a picture to puff up.
type inkShape struct {
	name  string
	w, h  int
	cover []float64
}

// inkShapes are ink of many kinds in pictures of many sizes: on both
// sides of 48, where balloon begins from a coarser grid, odd and even,
// narrow and wide, and with ink out to the edge.
func inkShapes() (all []inkShape) {
	noise := rand.New(rand.NewSource(1))
	kinds := []struct {
		name string
		at   func(x, y, size float64) float64
	}{
		{"nothing", func(x, y, size float64) float64 { return 0 }},
		{"all ink", func(x, y, size float64) float64 { return 1 }},
		{"a disc", func(x, y, size float64) float64 {
			return 0.4*size - math.Hypot(x, y)
		}},
		{"a ring", func(x, y, size float64) float64 {
			d := math.Hypot(x, y) - 0.33*size
			return 0.1*size - math.Abs(d)
		}},
		{"a staff", func(x, y, size float64) float64 {
			d := math.Mod(math.Abs(y), 9) - 4
			return 1.2 - math.Abs(d)
		}},
		{"noise", func(x, y, size float64) float64 {
			return noise.Float64() * 1.6
		}},
	}
	for _, size := range [][2]int{
		{1, 1}, {7, 5}, {48, 48}, {49, 49}, {48, 130}, {130, 48},
		{97, 50}, {128, 128}, {211, 163},
	} {
		w, h := size[0], size[1]
		for _, k := range kinds {
			at := func(x, y float64) float64 {
				return k.at(x, y, float64(min(w, h)))
			}
			all = append(all,
				inkShape{k.name, w, h, coverOf(w, h, at)})
		}
	}
	return all
}

// The two ways of working out a balloon give the same numbers, to the
// last digit.
func TestBalloonsAreEqual(t *testing.T) {
	for _, s := range inkShapes() {
		mask := make([]bool, len(s.cover))
		for i, c := range s.cover {
			mask[i] = c >= 0.5
		}
		ours := balloon(mask, s.w, s.h)
		kits := balloonOfKit(mask, s.w, s.h)
		if !slices.Equal(ours, kits) {
			t.Errorf("%s, %d × %d: up to %g apart",
				s.name, s.w, s.h, apart(ours, kits))
		}
	}
}

// The two blurs sum in different orders, so they may differ in the last
// digits. No pixel may show it.
func TestBlursLookEqual(t *testing.T) {
	for _, s := range inkShapes() {
		for _, r := range []int{1, 4} {
			compareBlurs(t, s, r)
		}
	}
}

// compareBlurs puffs s up with each blur at radius r, and compares.
func compareBlurs(t *testing.T, s inkShape, r int) {
	t.Helper()
	w, h := s.w, s.h
	height := puffHeight(s.cover, w, h, balloon)
	kits := blurOfKit(blurOfKit(height, w, h, r), w, h, r)
	ours := boxBlur(boxBlur(height, w, h, r), w, h, r)
	if d := apart(ours, kits); d > 1e-9 {
		t.Errorf("%s, %d × %d, radius %d: heights %g apart",
			s.name, w, h, r, d)
	}
	for _, g := range goldenPuffs {
		a := litInk(s.cover, ours, w, h, g.ink)
		b := litInk(s.cover, kits, w, h, g.ink)
		n := 0
		for i := range a {
			if a[i] != b[i] {
				n++
			}
		}
		if n > 0 {
			t.Errorf("%s, %d × %d, radius %d, %s: %d pixels differ",
				s.name, w, h, r, g.name, n)
		}
	}
}

// apart is the most two rows of numbers differ in one place.
func apart(a, b []float64) (most float64) {
	for i := range a {
		most = max(most, math.Abs(a[i]-b[i]))
	}
	return most
}

// runWorker is JavaScript that runs the web page's worker once: it reads
// the worker's path and what to post to it, and writes the pixels.
const runWorker = `
const fs = require("fs");
const { path, job } = JSON.parse(fs.readFileSync(0));
globalThis.postMessage = ({ px }) => fs.writeFileSync(1, px);
require("vm").runInThisContext(fs.readFileSync(path, "utf8"));
onmessage({ data: job });
`

// webPuff is the bytes the web page's worker answers job with.
func webPuff(t *testing.T, job map[string]any) []byte {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node to run the web page's code with")
	}
	in, err := json.Marshal(map[string]any{
		"path": "../../web/puff-worker.js", "job": job,
	})
	if err != nil {
		t.Fatal(err)
	}
	var wrong bytes.Buffer
	cmd := exec.Command(node, "-e", runWorker)
	cmd.Stdin, cmd.Stderr = bytes.NewReader(in), &wrong
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v: %s", err, wrong.String())
	}
	return out
}

// The web page puffs ink up as the game does (web/puff-worker.js, without
// a metal). The page's array of bytes rounds once more, so a colour may be
// one higher there. It needs node, which CI has.
func TestWebPuffsAlike(t *testing.T) {
	const w, h, smooth = 61, 57, 2
	cover := coverOf(w, h, func(x, y float64) float64 {
		return 7.5 - math.Abs(math.Hypot(x, y)-19)
	})
	alpha := make([]int, len(cover))
	for i, c := range cover {
		alpha[i] = int(c*255 + 0.5)
		cover[i] = float64(alpha[i]) / 255 // as the page gets it
	}
	for _, c := range goldenPuffs {
		t.Run(c.name, func(t *testing.T) {
			r, g, b := c.ink.R, c.ink.G, c.ink.B
			web := webPuff(t, map[string]any{
				"id": 1, "alpha": alpha, "w": w, "h": h,
				"r": smooth, "darkTheme": r > 127,
				"ink": []int{int(r), int(g), int(b)},
			})
			if len(web) != 4*w*h {
				t.Fatalf("%d bytes, want %d", len(web), 4*w*h)
			}
			px := PuffPixels(cover, w, h, 7, smooth, c.ink)
			most := 0
			for i, p := range px {
				if p.A == 0 { // no ink: nothing is seen
					continue
				}
				own := []uint8{p.R, p.G, p.B, p.A}
				for k, v := range own {
					d := int(web[4*i+k]) - int(v)
					most = max(most, d, -d)
				}
			}
			if most > 1 {
				t.Errorf("up to %d of 255 off the game's", most)
			}
		})
	}
}
