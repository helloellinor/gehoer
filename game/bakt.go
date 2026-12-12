package game

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gehoer/fil"
)

// Baked pictures. The game's metal is worked out point by point (pute):
// a moment's work for a computer, but half a second to a second for each
// picture in a browser on a phone, where it stopped the game the first
// time a combo came (Sak 135). So the build works them out and keeps
// them as PNGs in assets/bakt (package-web.sh), and the game reads a
// picture from there when it is there, and works it out when it is not.
//
// A file is named <name>-<w>x<h>@<x>,<y>,<bw>,<bh>.png: the picture's
// name and size, and the part of it the file holds, which is all of it
// that is not clear.

const baktMappe = "assets/bakt"

// GEHOER_BAK=<folder>: every picture is worked out, and written there
var bakUt = os.Getenv("GEHOER_BAK")

// baktFil is a baked picture's file and the part of the picture it holds.
type baktFil struct {
	fil        string
	x, y, w, h int
}

var baktListe map[string]baktFil // by name and size; nil until read

// lesBakt lists the baked pictures, once.
func lesBakt() {
	baktListe = map[string]baktFil{}
	for _, n := range fil.Namn(baktMappe) {
		key, part, ok := strings.Cut(strings.TrimSuffix(n, ".png"), "@")
		if !ok {
			continue
		}
		b := baktFil{fil: baktMappe + "/" + n}
		_, err := fmt.Sscanf(part, "%d,%d,%d,%d",
			&b.x, &b.y, &b.w, &b.h)
		if err == nil {
			baktListe[key] = b
		}
	}
}

// baked is the picture named name, w × h: read from the baked ones, or
// worked out by lag; name tells everything lag's picture hangs on.
func baked(name string, w, h int, lag func() []color.RGBA) []color.RGBA {
	// the metal's measures are part of the name: a picture baked
	// with others is not this one (Sak 163)
	key := fmt.Sprintf("%s-%s-%dx%d", name, metalMark(), w, h)
	if bakUt != "" {
		px := lag()
		skrivBakt(key, w, h, px)
		return px
	}
	if baktListe == nil {
		lesBakt()
	}
	t0 := time.Now()
	how := "rekna ut"
	var px []color.RGBA
	if b, ok := baktListe[key]; ok {
		px, how = lesBaktFil(b, w, h), "bakt"
	}
	if px == nil {
		px, how = lag(), "rekna ut"
	}
	ms := time.Since(t0).Milliseconds()
	if len(baktLogg) < 64 {
		baktLogg = append(baktLogg,
			fmt.Sprintf("%s: %s, %d ms", key, how, ms))
	}
	if how == "rekna ut" {
		reknaUt = append(reknaUt, fmt.Sprintf("%s %d ms", key, ms))
	}
	return px
}

// reknaUt are the pictures worked out while the game ran, each with the
// time it took: every one is a wait the first time it is shown.
var reknaUt []string

// WorkedOut is reknaUt, for a tool that looks for such waits (forsyn).
func WorkedOut() []string { return reknaUt }

// baktLogg tells of each picture whether it was baked or worked out, and
// how long that took: for a test to read (gehoerStode, fasit_js.go)
var baktLogg []string

// lesBaktFil reads a baked file into its place in a clear picture.
func lesBaktFil(b baktFil, w, h int) []color.RGBA {
	data, err := fil.Les(b.fil)
	if err != nil {
		return nil
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	var pix []uint8
	var stride int
	switch n := img.(type) {
	case *image.NRGBA:
		pix, stride = n.Pix, n.Stride
	case *image.RGBA: // a picture with nothing see-through in it
		pix, stride = n.Pix, n.Stride
	default:
		return nil
	}
	r := img.Bounds()
	if r.Dx() != b.w || r.Dy() != b.h || b.x+b.w > w || b.y+b.h > h {
		return nil
	}
	px := make([]color.RGBA, w*h)
	for y := range b.h {
		row := pix[y*stride:]
		for x := range b.w {
			px[(b.y+y)*w+b.x+x] = color.RGBA{row[4*x], row[4*x+1],
				row[4*x+2], row[4*x+3]}
		}
	}
	return px
}

// skrivBakt writes the part of a picture that is not clear. The four
// bytes of a pixel are kept as they are, premultiplied or not.
func skrivBakt(key string, w, h int, px []color.RGBA) {
	x0, y0, x1, y1 := w, h, 0, 0
	for i, c := range px {
		if c.A == 0 {
			continue
		}
		x, y := i%w, i/w
		x0, y0 = min(x0, x), min(y0, y)
		x1, y1 = max(x1, x+1), max(y1, y+1)
	}
	if x1 <= x0 {
		return
	}
	img := image.NewNRGBA(image.Rect(0, 0, x1-x0, y1-y0))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := px[y*w+x]
			img.SetNRGBA(x-x0, y-y0, color.NRGBA(c))
		}
	}
	var buf bytes.Buffer
	if png.Encode(&buf, img) != nil {
		return
	}
	name := fmt.Sprintf("%s@%d,%d,%d,%d.png", key, x0, y0, x1-x0, y1-y0)
	os.WriteFile(filepath.Join(bakUt, name), buf.Bytes(), 0o644)
}
