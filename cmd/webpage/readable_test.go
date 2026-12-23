package main

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"testing"
)

// The web pages' faint ink and the text on their brown buttons are read
// as easily as the game's text, 7 to 1, light and dark. The colours are
// named in each page's style, the light ones first and then, where the
// page has them, the dark. In each pair the text comes first.
func TestReadable(t *testing.T) {
	for _, page := range []struct {
		file  string
		pairs [][2]string
	}{
		{"web/index.html", [][2]string{
			{"blekk-svakt", "ark"},
			{"blekk-svakt", "flate"},
			{"paa-papp", "papp"},
		}},
		{"docs/pitch/index.html", [][2]string{
			{"blekk-svakt", "ark"},
			{"blekk-svakt", "kort"},
			{"paa-papp", "papp"},
		}},
		{"docs/pitch/deck.html", [][2]string{
			{"blekk-svakt", "flate"},
			{"papp", "flate"},
		}},
	} {
		b, err := os.ReadFile("../../" + page.file)
		if err != nil {
			t.Fatal(err)
		}
		for _, pair := range page.pairs {
			t.Run(page.file+" "+pair[0]+" on "+pair[1],
				func(t *testing.T) {
					readable(t, named(t, b, pair[0]),
						named(t, b, pair[1]))
				})
		}
	}
}

// readable tells of each theme where the text is under 7 to 1.
func readable(t *testing.T, text, ground []rgb) {
	if len(text) != len(ground) {
		t.Fatalf("%d of the text, %d of the ground", len(text),
			len(ground))
	}
	for i := range text {
		if c := contrast(text[i], ground[i]); c < 7 {
			t.Errorf("theme %d: %.2f to 1, want 7", i, c)
		}
	}
}

type rgb [3]uint8

// named is every value a page's style gives the colour --name.
func named(t *testing.T, page []byte, name string) []rgb {
	t.Helper()
	is := regexp.MustCompile(`--` + name + `: #([0-9a-f]{6});`)
	var out []rgb
	for _, found := range is.FindAllSubmatch(page, -1) {
		var c rgb
		if _, err := fmt.Sscanf(string(found[1]), "%02x%02x%02x",
			&c[0], &c[1], &c[2]); err != nil {
			t.Fatal(err)
		}
		out = append(out, c)
	}
	if out == nil {
		t.Fatalf("no colour --%s", name)
	}
	return out
}

// contrast is how much lighter one colour is than the other, from 1 to
// 21, as WCAG reckons it (internal/look has the same for the game).
func contrast(a, b rgb) float64 {
	light := func(c rgb) float64 {
		ch := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return 0.2126*ch(c[0]) + 0.7152*ch(c[1]) + 0.0722*ch(c[2])
	}
	la, lb := light(a), light(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}
