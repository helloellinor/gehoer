// previewcompare compares two folders of pictures made by cmd/preview,
// screen by screen. A change that is only a move of code must give the
// same pictures as before it, to the pixel.
//
//	go run ./cmd/previewcompare <before> <after> [side-by-side]
//
// Given a third folder, it saves there a picture of each screen that
// differs: before to the left, after to the right, with a red frame round
// what is not the same. A screen that is in one folder only has an empty
// side. scripts/preview-diff.sh makes the two folders and runs this.
//
// Each screen gets a line: identical, or how many pixels differ and the
// area they lie within. The exit code is 0 when all are identical, 1
// when any differs or is in one folder only, and 2 when the folders
// cannot be compared.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func main() {
	if len(os.Args) != 3 && len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr,
			"usage: previewcompare <before> <after> [side-by-side]")
		os.Exit(2)
	}
	beside := ""
	if len(os.Args) == 4 {
		beside = os.Args[3]
	}
	same, err := compareFolders(os.Stdout, os.Args[1], os.Args[2], beside)
	if err != nil {
		fmt.Fprintln(os.Stderr, "previewcompare:", err)
		os.Exit(2)
	}
	if !same {
		os.Exit(1)
	}
}

// compareFolders writes a line to w for every picture in either folder,
// then a sum, and tells whether all of them were identical. Taking an
// io.Writer rather than printing lets the test read the report. The
// screens that differ are saved side by side in the folder beside, unless
// it is "".
func compareFolders(w io.Writer, before, after, beside string) (bool,
	error) {
	old, err := pictureNames(before)
	if err != nil {
		return false, err
	}
	now, err := pictureNames(after)
	if err != nil {
		return false, err
	}
	// two empty folders are alike, but prove nothing
	if len(old) == 0 && len(now) == 0 {
		return false, errors.New("no pictures in either folder")
	}
	names := slices.Concat(old, now)
	slices.Sort(names)
	names = slices.Compact(names) // drops neighbours that are equal
	identical := 0
	for _, name := range names {
		var verdict string
		switch {
		case !slices.Contains(now, name):
			verdict = "only in " + before
			if err := saveAlone(before, beside, name, true); err != nil {
				return false, err
			}
		case !slices.Contains(old, name):
			verdict = "only in " + after
			if err := saveAlone(after, beside, name, false); err != nil {
				return false, err
			}
		default:
			d, err := compareFiles(filepath.Join(before, name),
				filepath.Join(after, name),
				beside, name)
			if err != nil {
				return false, err
			}
			verdict = d.String()
			if d == (difference{}) {
				identical++
			}
		}
		fmt.Fprintf(w, "%s: %s\n", name, verdict)
	}
	fmt.Fprintf(w, "%d of %d identical\n", identical, len(names))
	return identical == len(names), nil
}

// pictureNames lists the PNG files in folder.
func pictureNames(folder string) ([]string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".png") {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

// difference is how two pictures differ. Its zero value, with nothing
// filled in, means they are identical.
type difference struct {
	pixels int             // how many pixels are not the same
	area   image.Rectangle // the smallest box round them all
	// the two sizes, only when they are not the same: the pixels are
	// then not counted
	before, after image.Point
}

// String makes difference a fmt.Stringer: what fmt prints for it.
func (d difference) String() string {
	switch {
	case d.before != d.after:
		return fmt.Sprintf("size %v became %v", d.before, d.after)
	case d.pixels == 0:
		return "identical"
	}
	return fmt.Sprintf("%d pixels differ, within %dx%d at %d,%d",
		d.pixels, d.area.Dx(), d.area.Dy(), d.area.Min.X, d.area.Min.Y)
}

// compareFiles compares two picture files. Files with the same bytes
// hold the same picture, so only the others are unpacked. When the
// pictures differ they are saved as beside/name, unless beside is "".
func compareFiles(before, after, beside, name string) (difference,
	error) {
	a, err := os.ReadFile(before)
	if err != nil {
		return difference{}, err
	}
	b, err := os.ReadFile(after)
	if err != nil {
		return difference{}, err
	}
	if bytes.Equal(a, b) && len(a) > 0 {
		return difference{}, nil
	}
	old, err := png.Decode(bytes.NewReader(a))
	if err != nil {
		return difference{}, fmt.Errorf("%s: %w", before, err)
	}
	now, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return difference{}, fmt.Errorf("%s: %w", after, err)
	}
	d := comparePictures(old, now)
	if beside != "" && d != (difference{}) {
		err = savePicture(filepath.Join(beside, name),
			sideBySide(old, now, d.area))
	}
	return d, err
}

// saveAlone saves folder/name as beside/name, with nothing where the
// other picture would have been: to the right when it is gone, to the
// left when it is new. It does nothing when beside is "".
func saveAlone(folder, beside, name string, gone bool) error {
	if beside == "" {
		return nil
	}
	file := filepath.Join(folder, name)
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	m, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	// the empty side is clear all over, so the grey behind shows
	var old, now image.Image = image.NewNRGBA(m.Bounds()), m
	if gone {
		old, now = now, old
	}
	return savePicture(filepath.Join(beside, name),
		sideBySide(old, now, image.Rectangle{}))
}

// comparePictures counts the pixels that differ, however little, and
// finds the box round them.
func comparePictures(old, now image.Image) difference {
	r, s := old.Bounds(), now.Bounds()
	if r.Size() != s.Size() {
		return difference{before: r.Size(), after: s.Size()}
	}
	var d difference
	for y := range r.Dy() {
		for x := range r.Dx() {
			a := pixel(old, r.Min.X+x, r.Min.Y+y)
			b := pixel(now, s.Min.X+x, s.Min.Y+y)
			if a == b {
				continue
			}
			d.pixels++
			// Union grows the box to take the pixel in
			d.area = d.area.Union(image.Rect(x, y, x+1, y+1))
		}
	}
	return d
}

// pixel is the colour at x, y with its cover kept apart (not
// premultiplied), so two pictures stored in different ways compare
// alike.
func pixel(m image.Image, x, y int) color.NRGBA {
	return color.NRGBAModel.Convert(m.At(x, y)).(color.NRGBA)
}

// sideBySide lays two pictures beside each other, with a red frame round
// area in both.
func sideBySide(old, now image.Image, area image.Rectangle) image.Image {
	const gap = 40
	a, b := old.Bounds().Size(), now.Bounds().Size()
	m := image.NewNRGBA(image.Rect(0, 0, a.X+gap+b.X, max(a.Y, b.Y)))
	grey := image.NewUniform(color.Gray{Y: 128})
	draw.Draw(m, m.Bounds(), grey, image.Point{}, draw.Src)
	for _, side := range []struct {
		picture image.Image
		at      image.Point // its top left corner
	}{{old, image.Point{}}, {now, image.Pt(a.X+gap, 0)}} {
		r := side.picture.Bounds()
		draw.Draw(m, r.Sub(r.Min).Add(side.at), side.picture, r.Min,
			draw.Over)
		if !area.Empty() {
			drawFrame(m, area.Add(side.at))
		}
	}
	return m
}

// drawFrame draws a red frame just outside r.
func drawFrame(m draw.Image, r image.Rectangle) {
	const thick = 4
	red := image.NewUniform(color.NRGBA{R: 255, A: 255})
	o := r.Inset(-thick) // a negative inset makes it larger
	for _, bar := range []image.Rectangle{
		image.Rect(o.Min.X, o.Min.Y, o.Max.X, r.Min.Y), // above
		image.Rect(o.Min.X, r.Max.Y, o.Max.X, o.Max.Y), // below
		image.Rect(o.Min.X, r.Min.Y, r.Min.X, r.Max.Y), // left
		image.Rect(r.Max.X, r.Min.Y, o.Max.X, r.Max.Y), // right
	} {
		draw.Draw(m, bar, red, image.Point{}, draw.Src)
	}
}

// savePicture writes m as a PNG file, making its folder if need be.
func savePicture(file string, m image.Image) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, m); err != nil {
		return err
	}
	return os.WriteFile(file, buf.Bytes(), 0o644)
}
