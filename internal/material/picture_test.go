package material

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"testing"

	"gehoer/internal/look"
)

// The golden pictures: what the game's candy, metal and buttons look
// like, kept here so small that they fit in the code. See golden for what
// one is, and what to do when one fails.

// golden is a picture as it is meant to look, made very small: 8 rows of 8
// fields, each the mean colour of its part of the picture, written as red,
// green, blue and cover (how little is seen through it), two hexadecimal
// digits each. Red, green and blue are weighed by the cover, so 00000000
// is a field with nothing in it.
//
// Why not a fingerprint of every pixel? A Mac (arm64) and CI's Linux
// (amd64) round the last digit of a sum differently, so some pixels may
// differ by one, and an exact fingerprint would not be the same on both.
// The mean of a field hides that, and still moves when the shape, the
// light or the colour does. One step up or down is allowed.
//
// When one fails, the look of the game has changed. If you did not mean
// to change it, find out what did. If you did, look at the new picture in
// the game first (go run ./cmd/preview OUT mac), then paste the rows the
// test prints in place of the old ones.
type golden string

// goldenOf makes a picture, w wide and h high, small.
func goldenOf(px []color.RGBA, w, h int) golden {
	var s strings.Builder
	for i := range 64 {
		col, row := i%8, i/8
		if col == 0 {
			s.WriteString("\n")
		} else {
			s.WriteString(" ")
		}
		s.WriteString(meanOf(px, w, w*col/8, h*row/8, w*(col+1)/8,
			h*(row+1)/8))
	}
	return golden(s.String())
}

// meanOf is the mean colour from (x0, y0) up to (x1, y1) in a picture w
// wide, as golden writes it.
func meanOf(px []color.RGBA, w, x0, y0, x1, y1 int) string {
	var r, g, b, a float64
	for y := y0; y < y1; y++ {
		for _, c := range px[y*w+x0 : y*w+x1] {
			cover := float64(c.A) / 255
			r += float64(c.R) * cover
			g += float64(c.G) * cover
			b += float64(c.B) * cover
			a += float64(c.A)
		}
	}
	n := float64((x1 - x0) * (y1 - y0))
	return fmt.Sprintf("%02x%02x%02x%02x", int(r/n+0.5),
		int(g/n+0.5), int(b/n+0.5), int(a/n+0.5))
}

// numbers are the 256 numbers of a golden picture.
func (g golden) numbers(t *testing.T) (out []int) {
	t.Helper()
	for _, field := range strings.Fields(string(g)) {
		v, err := strconv.ParseUint(field, 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, int(v>>24), int(v>>16&255), int(v>>8&255),
			int(v&255))
	}
	if len(out) != 256 {
		t.Fatalf("%d numbers in a golden picture, want 256", len(out))
	}
	return out
}

// checkGolden fails when the picture px is not as want has it.
func checkGolden(t *testing.T, px []color.RGBA, w, h int, want golden) {
	t.Helper()
	if len(px) != w*h {
		t.Fatalf("%d pixels, want %d × %d", len(px), w, h)
	}
	got := goldenOf(px, w, h)
	a, b := got.numbers(t), want.numbers(t)
	worst, at := 0, 0
	for i := range a {
		if d := max(a[i]-b[i], b[i]-a[i]); d > worst {
			worst, at = d, i
		}
	}
	if worst > 1 {
		t.Errorf("the picture has changed, most in row %d, field %d:"+
			" by %d of 255. It is now:%s",
			at/32+1, at/4%8+1, worst, got)
	}
}

// goldenCandy are the candy shapes, 128 × 128, each on nothing.
var goldenCandy = []struct {
	name string
	key  SugarKey
	want golden
}{
	{"green ball, a right answer",
		SugarKey{Colour: look.Right, Filled: true}, `
00000000 00000000 0c13091c 2a441f64 243f1864 0911061c 00000000 00000000
00000000 2b40225b 80b66bf7 7fb968ff 65aa49ff 539637f7 1b30125b 00000000
0b12071c 78b161f7 9cc889ff aad09aff 63a947ff 559c39ff 46802ff7 060b041c
24401864 6eaf53ff 84bb6eff 84bb6eff 59a13cff 529637ff 437a2dff 14250e64
223d1864 5aa13eff 5aa23dff 579e3aff 539738ff 4b8832ff 3b6928ff 16270f64
0a10071c 55923df7 55973bff 519237ff 4a8432ff 3f6d2cff 3c642cf7 070b051c
00000000 1d2d165b 4b7838f7 467434ff 416b30ff 426933f7 1a27145b 00000000
00000000 00000000 090d071c 1f2e1a64 1f2e1a64 090d071c 00000000 00000000
`},
	{"empty ball, a rim round pale glass",
		SugarKey{Colour: look.Right}, `
00000000 00000000 10150d1c 2f462564 27421c64 0a12071c 00000000 00000000
00000000 3042285b 688d59d2 657b5da7 667c5da7 5b8a48d2 1e37145b 00000000
0d140b1c 628a52d2 71786e81 71786e80 71786e80 71786e81 5b8c48d2 080f051c
28421d64 647a5ba7 71786e80 71786e80 71786e80 71786e80 6a8560a7 1e371464
233f1864 657d5ca7 71786e80 71786e80 71786e80 71786e80 6f8865a7 1d351464
0a11071c 5a8b47d2 71786e81 71786e80 71786e80 71786e81 6b935ad2 070c051c
00000000 1e36155b 5b8c48d2 6e8763a7 768c6da7 719762d2 1e31175b 00000000
00000000 00000000 080e061c 1f371664 1f351664 080d061c 00000000 00000000
`},
	{"empty ball in the dark theme, its glass dark",
		SugarKey{Colour: look.Right, Night: true}, `
00000000 00000000 10150d1c 2f462564 27421c64 0a12071c 00000000 00000000
00000000 3042285b 4a703bcb 1f351595 20371695 3d6d2acb 1e37145b 00000000
0d140b1c 446d34cb 0b140767 0b140766 0b140766 0b140767 3e6f2acb 080f051c
28421d64 1d351495 0b140766 0b140766 0b140766 0b140766 24401895 1e371464
233f1864 1f381495 0b140766 0b140766 0b140766 0b140766 28431e95 1d351464
0a11071c 3d6e29cb 0b140767 0b140766 0b140766 0b140867 4d763ccb 070c051c
00000000 1e36155b 3e6f2acb 27421c95 2f462595 547a44cb 1e31175b 00000000
00000000 00000000 080e061c 1f371664 1f351664 080d061c 00000000 00000000
`},
	{"red heart, a life",
		SugarKey{Colour: look.Wrong, Filled: true, Heart: true}, `
00000000 01000001 1a07081f 04010105 04010105 1a06071f 01000001 00000000
0b04040d b45054ca e0555cff b52930de c65a5fde de4c53ff 9d2329ca 0702020d
53161962 e15d64ff e05e64ff d93840ff eb9297ff dc5056ff bb2930ff 330b0d62
3e101250 cd3139ff d02f36ff d53139ff d4353cff c02b32ff 93242aff 290c0d50
01000002 6e2225a2 c53138ff cf2e36ff c02b32ff 93252bff 561c1fa2 01000002
00000000 02010103 6e2225a3 c53138ff 94262bff 561d1fa3 02010103 00000000
00000000 00000000 02010103 6e2225a3 571d1fa3 02010103 00000000 00000000
00000000 00000000 00000000 02010103 02010103 00000000 00000000 00000000
`},
	{"gold star",
		SugarKey{Colour: look.Star, Filled: true, Star: true}, `
00000000 00000000 00000000 35290f37 2a1e0637 00000000 00000000 00000000
00000000 00000000 00000000 bd943ec3 9a6f15c3 00000000 00000000 00000000
1a14061c 8567268a ae8836b4 f9cd6eff e4a51fff aa7f22b4 8160198a 130e031c
0806020b 9a7320be ecb338ff f3b738ff efae22ff d29b26ff 77591abe 0705020b
00000000 0605020a dba32bec ecac24ff e8a81fff a57919ec 0604020a 00000000
00000000 09060109 e2a930fc a0771ff2 ba8922f2 be8a1bfc 05040109 00000000
00000000 120d0314 5c461787 0d0a0414 0d0a0414 59431487 0c090214 00000000
00000000 00000000 00000000 00000000 00000000 00000000 00000000 00000000
`},
	{"polished metal ball",
		SugarKey{Colour: look.Star, Filled: true, Metal: true}, `
00000000 00000000 1b170f1c 60563f64 5b513c64 17140d1c 00000000 00000000
00000000 584d345b f7ebc0f7 fffadfff f8ecd1ff d6c49cf7 4239265b 00000000
1612091c f4d893f7 fff2c0ff ffefc4ff f4e1b7ff ddc89bff b39b67f7 0e0c061c
362b1464 cda95dff dbb86dff d6b46cff caa965ff b59858ff 917841ff 231c0d64
34280c64 ba8c2aff bd8e29ff b38626ff a77d24ff 997321ff 84631fff 271d0a64
120e051c a17c2bf7 8b681fff 795a18ff 705417ff 6f541aff 806224f7 0f0c051c
00000000 3429125b 715925f7 5a451aff 574319ff 6a5323f7 3127115b 00000000
00000000 00000000 100d071c 33291564 33291564 100d071c 00000000 00000000
`},
}

// The candy balls, hearts and stars look as they did.
func TestGoldenCandy(t *testing.T) {
	for _, c := range goldenCandy {
		t.Run(c.name, func(t *testing.T) {
			px := sugarPixels(c.key)
			checkGolden(t, px, sugarPx, sugarPx, c.want)
		})
	}
}

// goldenMetal are shapes in satin metal, as the processor works them out.
// (With a window the graphics card may light them instead; that is not
// tested here.)
var goldenMetal = []struct {
	name string
	key  SugarKey
	want golden
}{
	{"gold medal, half a ball",
		SugarKey{Filled: true, Satin: "gold"}, `
00000000 00000000 1514131c 4b463f64 4a453d64 1514131c 00000000 00000000
00000000 433e365b c6b383f7 d9c683ff d4bf7aff b8a06ef7 3e38315b 00000000
1413121c b49963f7 ddca7eff e7d78fff ddc97cff c5a751ff 9a7848f7 1211101c
433b3364 aa7c2fff d1b65fff e0cd7fff d4bb69ff a77923ff 8c5a1cff 39312a64
3e362e64 865217ff 935c10ff 996516ff 905a10ff 9b6715ff 8b5b1cff 342c2664
12110f1c 6c4829f7 5b2b04ff 592a03ff 723f07ff 87540fff 76522cf7 0f0e0d1c
00000000 2b241d5b 4e3019f7 401e05ff 572f0aff 654322f7 29221c5b 00000000
00000000 00000000 0d0b0a1c 251e1864 251e1864 0d0b0a1c 00000000 00000000
`},
	{"steel cog, the settings",
		SugarKey{Filled: true, Gear: true, Satin: "steel"}, `
00000000 00000000 00000000 29292936 25252636 00000000 00000000 00000000
00000000 43444457 4848495c 969797bb 88898bbb 4a4b4b5c 3d3e3e57 00000000
00000000 2b2b2a5c cccdcdff a6a6a6fe a2a2a1fe c5c6c7ff 2c2d2d5c 00000000
26262636 969697bb adaeaefe 1111122c 0c0c0b2c aeaeadfe 88898abb 22222236
16161536 555452bb aeafb0fe 1e1e1e2c 2223232c b7b7b7fe 595a5abb 16171736
00000000 3c3c3c5c 9d9c9cff b6b7b7fe b7b8b8fe 969696ff 3435365c 00000000
00000000 23222157 1f1f1f5c 52514fbb 575858bb 1b1b195c 25262657 00000000
00000000 00000000 00000000 12111036 13131336 00000000 00000000 00000000
`},
	{"star struck into a bronze plate",
		SugarKey{Filled: true, Star: true, Emboss: true,
			Satin: "bronze"}, `
00000000 00000000 00000000 0a060237 09050237 00000000 00000000 00000000
00000000 00000000 00000000 2a1b0dc3 291a0cc3 00000000 00000000 00000000
0503011c 1a10078a 23160ab4 3c2915ff 3c2915ff 23160ab4 190f078a 0503011c
0302010b 2f2213be 3d2a16ff 3d2a16ff 3d2a16ff 3d2a16ff 322617be 0303020b
00000000 0202010a 372513ec 3d2a16ff 3d2a16ff 382715ec 0302020a 00000000
00000000 02010009 392613fc 3c2c19f2 3c2b18f2 3a2714fc 01010009 00000000
00000000 04020114 231b1187 06050414 06040314 231b1087 04030114 00000000
00000000 00000000 00000000 00000000 00000000 00000000 00000000 00000000
`},
}

// The medals and the other metal things look as they did.
func TestGoldenMetal(t *testing.T) {
	was := GpuMetal
	GpuMetal = false // the graphics card needs a window
	defer func() { GpuMetal = was }()
	for _, c := range goldenMetal {
		t.Run(c.name, func(t *testing.T) {
			px := satinSugarPixels(c.key)
			checkGolden(t, px, sugarPx, sugarPx, c.want)
		})
	}
}

// goldenButtons are the light and shade laid over a button, whatever its
// colour: white where it is lighter than the button, black where it is
// darker, clear where it is the button's own colour. The button is 58 × 58
// pixels, with corners of 12 units.
var goldenButtons = []struct {
	name string
	kind int
	want golden
}{
	{"at rest", shadeFlat, `
00000000 0e0e0e0e 13131313 0c0c0c0c 0b0b0b0c 04040405 00000002 00000000
0c0c0c0c 0d0d0d0e 00000004 00000004 00000004 00000004 00000004 00000006
0d0d0d0d 00000004 00000004 00000004 00000004 00000004 00000004 0000000c
03030304 00000004 00000004 00000004 00000004 00000004 00000004 00000011
03030304 00000004 00000004 00000004 00000004 00000004 00000004 00000011
00000003 00000004 00000004 00000004 00000004 00000004 00000004 00000014
00000004 00000006 00000004 00000004 00000004 00000004 00000009 00000014
00000000 00000007 0000000d 00000011 00000011 00000014 00000014 00000001
`},
	{"pressed, a dent", shadeDent, `
00000000 00000013 0000001a 00000017 00000017 00000012 0000000b 00000000
00000012 00000010 00000005 00000004 00000004 00000004 00000006 00000006
00000017 00000005 00000004 00000004 00000004 00000004 00000004 00000004
00000013 00000004 00000004 00000004 00000004 00000004 00000004 02020204
00000013 00000004 00000004 00000004 00000004 00000004 00000004 03030304
0000000d 00000004 00000004 00000004 00000004 00000004 00000004 0b0b0b0b
00000006 00000004 00000004 00000004 00000004 00000004 06060607 10101010
00000000 00000001 05050505 0c0c0c0d 0c0c0c0d 11111112 13131313 01010101
`},
}

// The buttons look as they did, at rest and pressed.
func TestGoldenButtons(t *testing.T) {
	for _, c := range goldenButtons {
		t.Run(c.name, func(t *testing.T) {
			px := buttonShadePixels(testButton(c.kind), 58, 58)
			checkGolden(t, px, 58, 58, c.want)
		})
	}
}

// testButton is a button with corners of 12 units, in the shape kind.
func testButton(kind int) buttonKey {
	return buttonKey{c: [4]int{24, 24, 24, 24},
		edge: half2(buttonEdge), shadeKind: kind}
}
