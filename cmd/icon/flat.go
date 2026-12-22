package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

// The Mac's icon is 824 px of art in a 1024 px square, with a margin
// around it.
const (
	full = 1024
	art  = 824
)

// flat crops the Mac's margin off the icon at src, lays it on the paper
// colour (the pixel at 412, 60 of the art), and writes it at the sizes a
// phone asks for into dir.
func flat(src, dir string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	im, err := png.Decode(f)
	f.Close()
	if err != nil {
		return err
	}
	if b := im.Bounds(); b.Dx() != full || b.Dy() != full {
		return fmt.Errorf("%s is %dx%d, want %dx%d",
			src, b.Dx(), b.Dy(), full, full)
	}
	m := (full - art) / 2
	paper := color.NRGBAModel.Convert(im.At(m+412, m+60)).(color.NRGBA)
	sq := image.NewNRGBA(image.Rect(0, 0, art, art))
	for y := 0; y < art; y++ {
		for x := 0; x < art; x++ {
			c := color.NRGBAModel.Convert(im.At(m+x, m+y)).(color.NRGBA)
			a := uint32(c.A)
			blend := func(v, p uint8) uint8 {
				return uint8((uint32(v)*a +
					uint32(p)*(255-a) + 127) / 255)
			}
			sq.SetNRGBA(x, y, color.NRGBA{blend(c.R, paper.R),
				blend(c.G, paper.G), blend(c.B, paper.B), 255})
		}
	}
	for _, size := range []int{180, 192, 512} {
		to := filepath.Join(dir, fmt.Sprintf("ikon-%d.png", size))
		if err := writePNG(to, shrink(sq, size)); err != nil {
			return err
		}
	}
	return nil
}

// shrink scales the square down to size: each new pixel is the average of
// the part of the old ones it covers, weighed by how much of each it
// covers (an area filter, which is what a shrink wants).
func shrink(src *image.NRGBA, size int) *image.NRGBA {
	n := src.Bounds().Dx()
	scale := float64(n) / float64(size)
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	for dy := 0; dy < size; dy++ {
		y0, y1 := float64(dy)*scale, float64(dy+1)*scale
		for dx := 0; dx < size; dx++ {
			x0, x1 := float64(dx)*scale, float64(dx+1)*scale
			var r, g, b, w float64
			for sy := int(y0); sy < n && float64(sy) < y1; sy++ {
				hy := min(y1, float64(sy+1)) - max(y0, float64(sy))
				for sx := int(x0); sx < n && float64(sx) < x1; sx++ {
					hx := min(x1, float64(sx+1)) - max(x0, float64(sx))
					c := src.NRGBAAt(sx, sy)
					k := hx * hy
					r += float64(c.R) * k
					g += float64(c.G) * k
					b += float64(c.B) * k
					w += k
				}
			}
			dst.SetNRGBA(dx, dy, color.NRGBA{uint8(r/w + .5),
				uint8(g/w + .5), uint8(b/w + .5), 255})
		}
	}
	return dst
}

func writePNG(path string, im image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, im); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
