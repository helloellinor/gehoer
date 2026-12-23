package material

import (
	"bytes"
	"encoding/json"
	"image/color"
	"math"
	"os"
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
	return PuffPixels(ring(), ringSize, ringSize, 1, ink)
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
	if err != nil && os.Getenv("CI") != "" {
		t.Fatal(err) // skipped there, it would prove nothing
	}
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

// goldenWebMetals are the ring in the web page's two metals (METAL in
// web/loading.js), as they are meant to look (see golden).
var goldenWebMetals = []struct {
	name string
	f0   []float64
	want golden
}{
	{"dark, on the light paper", []float64{0.14, 0.15, 0.17}, `
00000000 00000000 09090a11 2c2e3153 292b2f53 08080911 00000000 00000000
00000000 24262848 838890f0 72777eff 70747cff 737881f0 18191c48 00000000
04050511 6e7279f0 383b41f5 0405067c 0303047c 37393ef5 4b5058f0 02020311
0f101153 5f636bff 0b0c0e7c 00000000 00000000 0b0c0e7c 4c5058ff 08090a53
08090953 43474eff 1314187c 00000000 00000000 292a2e7c 3b3e45ff 090a0c53
01010111 1b1d20f0 545860f5 3d41467c 44474b7c 62666df5 1b1e23f0 02020211
00000000 03030348 111214f0 303338ff 303237ff 14161af0 06070848 00000000
00000000 00000000 01000011 02020253 03030453 01010211 00000000 00000000
`},
	{"steel, in the dark", []float64{0.56, 0.57, 0.58}, `
00000000 00000000 0e0e0e11 46464753 44454553 0d0d0d11 00000000 00000000
00000000 3c3c3c48 cececff0 cbccccff cacbcbff c5c6c8f0 34343548 00000000
0b0b0b11 c2c3c3f0 98999af5 2b2c2c7c 21201e7c 91908ff5 aaacaef0 09090911
32323253 c3c4c4ff 3e40417c 00000000 00000000 3d3c3b7c b6b7b8ff 27282853
27272653 b2b2b2ff 47494a7c 00000000 00000000 5a5a5a7c a9aaabff 292a2b53
06060511 787775f0 b7b8b9f5 6768697c 6b6b6c7c bebfbff5 808183f0 08080811
00000000 15141348 62605ef0 959493ff 959595ff 707273f0 20212248 00000000
00000000 00000000 04030311 11100e53 17171753 06060711 00000000 00000000
`},
}

// The web page's loading picture is in metal, and keeps the letters' own
// edge (web/puff-worker.js). It needs node, which CI has.
func TestWebMetal(t *testing.T) {
	cover := ring()
	alpha := make([]int, len(cover))
	for i, c := range cover {
		alpha[i] = int(c*255 + 0.5)
	}
	for _, c := range goldenWebMetals {
		t.Run(c.name, func(t *testing.T) {
			web := webPuff(t, map[string]any{
				"id": 1, "alpha": alpha, "f0": c.f0,
				"w": ringSize, "h": ringSize,
				"depth": 5, "r": 1,
			})
			if len(web) != 4*len(cover) {
				t.Fatalf("%d bytes, want %d", len(web),
					4*len(cover))
			}
			px := make([]color.RGBA, len(cover))
			for i := range px {
				b := web[4*i:]
				px[i] = color.RGBA{b[0], b[1], b[2], b[3]}
				if d := int(b[3]) - alpha[i]; d < 0 || d > 1 {
					t.Fatalf("pixel %d is covered %d, "+
						"want %d", i, b[3], alpha[i])
				}
			}
			checkGolden(t, px, ringSize, ringSize, c.want)
		})
	}
}
