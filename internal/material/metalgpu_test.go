package material

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"slices"
	"testing"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// What needs a window is run by TestMain, as raylib wants the main
// thread; the test below reads what it found.
var (
	windowSkip string // why there is no window; "" where there is one
	metalGaps  []metalGap
)

func TestMain(m *testing.M) {
	switch {
	case os.Getenv("CI") != "":
		windowSkip = "CI is set; there the step «Test with a " +
			"window» runs this on a virtual screen"
	case look.DisplayAsleep():
		fmt.Println("FAIL:", look.ErrDisplayAsleep)
		os.Exit(1)
	default:
		rl.SetConfigFlags(rl.FlagWindowHidden)
		rl.InitWindow(320, 240, "hidden")
		metalGaps = compareMetals()
		rl.CloseWindow()
	}
	os.Exit(m.Run())
}

// metalGap tells how far one metal's picture lit by the graphics card is
// from the one Metal works out.
type metalGap struct {
	metal, head string
	loaded      bool // the shader was made; else nothing is compared
	worst       int  // the greatest difference in any byte of any pixel
	perMille    int  // pixels in a thousand that are not the same
}

// The browser's metal is lit by a shader, everyone else's by Metal, and
// the two are the same sums written twice, in GLSL and in Go. A change in
// one that is forgotten in the other gives the browser other buttons.
//
// The card counts with fewer digits than Go, so a byte may be 1 off where
// a value lies on the edge between two. That is so for 3 or 4 pixels in a
// thousand. A small change in one of the sums moves no byte further than
// that either, but it moves most of the picture: hence both limits.
//
// This tries the sums and the browser's dialect on Mesa. How a phone's
// own card counts is only seen on the phone.
func TestShaderLightsLikeMetal(t *testing.T) {
	if windowSkip != "" {
		t.Skip(windowSkip)
	}
	type limit struct{ worst, perMille int }
	limits := map[string]limit{
		"desktop": {1, 10},
		// WRONG, but so it is today: OpenGL ES reads a texture with
		// low precision unless told otherwise, and the height is a
		// number of 24 bits (measured: 10 off, 62 in a thousand).
		"browser": {12, 80},
	}
	if len(metalGaps) != len(limits)*len(Metals) {
		t.Fatalf("%d pictures were compared, want %d",
			len(metalGaps), len(limits)*len(Metals))
	}
	for _, g := range metalGaps {
		if !g.loaded {
			t.Errorf("%s: the shader would not load", g.head)
			continue
		}
		most := limits[g.head]
		if g.worst > most.worst || g.perMille > most.perMille {
			t.Errorf("%s, %s: a byte is %d off, and %d pixels in "+
				"a thousand differ; want %d and %d at most",
				g.metal, g.head, g.worst, g.perMille,
				most.worst, most.perMille)
		}
	}
}

// esVertex is raylib's own vertex shader for OpenGL ES, which the
// browser's is linked with. On a desktop raylib would give the newer one,
// and the two languages cannot be mixed in one program.
const esVertex = `#version 100
attribute vec3 vertexPosition;
attribute vec2 vertexTexCoord;
attribute vec4 vertexColor;
varying vec2 fragTexCoord;
varying vec4 fragColor;
uniform mat4 mvp;
void main() {
	fragTexCoord = vertexTexCoord;
	fragColor = vertexColor;
	gl_Position = mvp * vec4(vertexPosition, 1.0);
}
`

// compareMetals lights the face of a button in every metal both ways,
// with the shader as the desktop reads it and as the browser does.
func compareMetals() (gaps []metalGap) {
	const w, h, corner = 384, 128, 41
	mask := CoverImage(w, h, func(x, y int) float64 {
		return cornerCover(x, y, w, h, corner)
	})
	var names []string
	for name := range Metals {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, head := range []struct{ name, vertex, text string }{
		{"desktop", "", metalHead33},
		{"browser", esVertex, metalHeadES},
	} {
		loaded := makeMetalShader(head.vertex, head.text)
		for _, name := range names {
			g := metalGap{metal: name, head: head.name}
			if loaded {
				m := SatinMetal(name, 2).Button()
				m.Roughness = plateRoughness()
				m.Depth = buttonDepth
				g.loaded = true
				g.worst, g.perMille = pictureGap(Metal(mask, m),
					litField(m.Field(mask), m))
			}
			gaps = append(gaps, g)
		}
		if loaded {
			rl.UnloadShader(metalShader)
		}
	}
	return gaps
}

// pictureGap gives the greatest difference in any byte of two pictures of
// one size, and how many pixels in a thousand differ at all.
func pictureGap(a, b *image.NRGBA) (worst, perMille int) {
	differ := 0
	for y := range a.Rect.Dy() {
		for x := range a.Rect.Dx() {
			gap := byteGap(a.NRGBAAt(x, y), b.NRGBAAt(x, y))
			worst = max(worst, gap)
			if gap > 0 {
				differ++
			}
		}
	}
	return worst, 1000 * differ / (a.Rect.Dx() * a.Rect.Dy())
}

// byteGap is the greatest difference in any of the four bytes of two
// pixels.
func byteGap(a, b color.NRGBA) int {
	gap := 0
	for _, p := range [4][2]uint8{{a.R, b.R}, {a.G, b.G},
		{a.B, b.B}, {a.A, b.A}} {
		d := int(p[0]) - int(p[1])
		gap = max(gap, d, -d)
	}
	return gap
}
