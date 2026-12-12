package game

import (
	"image"
	"image/color"
	"os"
	"strconv"

	"gehoer/pute"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A proposal, for pictures only (Sak 134): the ordinary buttons raised
// as the same shape as the metal box, pute's Knapp (a flat top, its edge
// rounded off), in their own colours, in place of the three flat layers
// the shader draws. GEHOER_FRAMLEGG_KNAPP=<depth> turns it on: the
// depth of the rounded edge, as a share of the button's half height
// (the metal box has 0.24). Not used unless set.

var framleggKnapp, _ = strconv.ParseFloat(
	os.Getenv("GEHOER_FRAMLEGG_KNAPP"), 64)

// GEHOER_FRAMLEGG_TRYKT=<1|2|3>: every button as pressed, for a picture
// of that state: 1 the same shape, sunk, without its glow (as today);
// 2 flatter too, as if pushed in; 3 flatter and a little darker.
var framleggTrykt, _ = strconv.Atoi(os.Getenv("GEHOER_FRAMLEGG_TRYKT"))

type knappKey struct {
	w, h  int
	c     [4]int
	fill  rl.Color
	trykt int
}

var knappCache = map[knappKey]rl.Texture2D{}

// drawKnapp draws the button r as a Knapp in fill, and tells whether the
// proposal is on.
func drawKnapp(r rl.Rectangle, c corners, fill rl.Color,
	pressed bool) bool {
	if framleggKnapp <= 0 {
		return false
	}
	scale, _ := viewScale()
	scale *= DrawScale()
	key := knappKey{w: int(r.Width * scale), h: int(r.Height * scale),
		fill: fill}
	if pressed {
		key.trykt = max(1, framleggTrykt)
	}
	if key.trykt == 3 {
		key.fill = mix(fill, rl.Black, 0.07)
	}
	for i := range c {
		key.c[i] = int(c[i] * scale)
	}
	if key.w < 4 || key.h < 4 {
		return false
	}
	t, ok := knappCache[key]
	if !ok {
		t = knappTexture(key)
		knappCache[key] = t
	}
	src := rl.NewRectangle(0, 0, float32(key.w), float32(key.h))
	rl.DrawTexturePro(t, src, r, rl.Vector2{}, 0, rl.White)
	return true
}

// knappTexture works the button out with pute: the shape in its colour,
// raised, lit softly from above, without the sugar's shine.
func knappTexture(key knappKey) rl.Texture2D {
	w, h := key.w, key.h
	f := key.fill
	src := image.NewNRGBA(image.Rect(0, 0, w+2, h+2))
	for y := range h {
		for x := range w {
			a := cover4(x, y, w, h, key.c)
			if a <= 0 {
				continue
			}
			src.SetNRGBA(x+1, y+1,
				color.NRGBA{f.R, f.G, f.B, u8(a)})
		}
	}
	v := pute.Standard()
	v.Profil, v.Djupn, v.Hoegd = pute.Kule, framleggKnapp, 1
	if key.trykt >= 2 { // pushed in: less of it stands up
		v.Djupn, v.Hoegd = framleggKnapp*0.45, 0.6
	}
	v.Glans = 0
	v.Overs = 2
	img := pute.Pute(src, v)
	img = img.SubImage(image.Rect(1, 1, w+1, h+1)).(*image.NRGBA)
	t := pixelTexture(w, h, pixelsOf(img))
	rl.SetTextureFilter(t, rl.FilterBilinear)
	return t
}

// cover4 is cornerCover with a radius of its own at each corner: top
// left, top right, bottom right, bottom left.
func cover4(x, y, w, h int, c [4]int) float64 {
	i := 0
	switch left, top := x < w/2, y < h/2; {
	case !left && top:
		i = 1
	case !left && !top:
		i = 2
	case left && !top:
		i = 3
	}
	return cornerCover(x, y, w, h, c[i])
}
