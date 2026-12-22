// previewcompare compares two folders of pictures made by cmd/preview,
// screen by screen. A change that is only a move of code must give the
// same pictures as before it, to the pixel.
//
//	go run ./cmd/previewcompare <before> <after>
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
	"image/png"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr,
			"usage: previewcompare <before> <after>")
		os.Exit(2)
	}
	same, err := compareFolders(os.Stdout, os.Args[1], os.Args[2])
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
// io.Writer rather than printing lets the test read the report.
func compareFolders(w io.Writer, before, after string) (bool, error) {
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
		case !slices.Contains(old, name):
			verdict = "only in " + after
		default:
			d, err := compareFiles(filepath.Join(before, name),
				filepath.Join(after, name))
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
// hold the same picture, so only the others are unpacked.
func compareFiles(before, after string) (difference, error) {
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
	return comparePictures(old, now), nil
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
