package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writePicture saves a grey picture, w × h, with the given points white.
func writePicture(t *testing.T, folder, name string, w, h int,
	white ...image.Point) {
	t.Helper() // a failure is told at the caller's line
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range m.Pix {
		m.Pix[i] = 128
	}
	for _, p := range white {
		m.Set(p.X, p.Y, color.White)
	}
	f, err := os.Create(filepath.Join(folder, name))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, m); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestCompareFolders(t *testing.T) {
	before, after := t.TempDir(), t.TempDir()
	beside := filepath.Join(t.TempDir(), "beside")
	writePicture(t, before, "a.png", 8, 8)
	writePicture(t, after, "a.png", 8, 8)
	var out strings.Builder
	same, err := compareFolders(&out, before, after, beside)
	if err != nil || !same {
		t.Fatalf("same = %v, err = %v:\n%s", same, err, &out)
	}

	writePicture(t, before, "b.png", 8, 8)
	writePicture(t, after, "b.png", 8, 8,
		image.Pt(2, 3), image.Pt(5, 4))
	writePicture(t, before, "c.png", 8, 8)
	writePicture(t, after, "c.png", 8, 9)
	writePicture(t, before, "gone.png", 8, 8, image.Pt(1, 1))
	writePicture(t, after, "new.png", 8, 8, image.Pt(1, 1))
	out.Reset()
	same, err = compareFolders(&out, before, after, beside)
	if err != nil || same {
		t.Fatalf("same = %v, err = %v", same, err)
	}
	want := strings.Join([]string{
		"a.png: identical",
		"b.png: 2 pixels differ, within 4x2 at 2,3",
		"c.png: size (8,8) became (8,9)",
		"gone.png: only in " + before,
		"new.png: only in " + after,
		"1 of 5 identical",
		"",
	}, "\n")
	if out.String() != want {
		t.Errorf("got:\n%swant:\n%s", &out, want)
	}
	// only what differs is laid side by side
	saved, err := pictureNames(beside)
	if err != nil ||
		strings.Join(saved, " ") != "b.png c.png gone.png new.png" {
		t.Errorf("side by side: %v, err = %v", saved, err)
	}
	// the white point is to the left in what is gone, and to the right,
	// past the gap, in what is new
	for name, want := range map[string][2]bool{
		"gone.png": {true, false},
		"new.png":  {false, true},
	} {
		f, err := os.Open(filepath.Join(beside, name))
		if err != nil {
			t.Fatal(err)
		}
		m, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		right := m.Bounds().Dx() - 8
		got := [2]bool{pixel(m, 1, 1) == white,
			pixel(m, right+1, 1) == white}
		if got != want {
			t.Errorf("%s: white to the left and right: %v, want %v",
				name, got, want)
		}
	}
}

// Nothing to compare, or a picture that cannot be read, must never pass
// as identical.
func TestCompareFoldersRefuses(t *testing.T) {
	var out strings.Builder
	if _, err := compareFolders(&out, t.TempDir(),
		t.TempDir(), ""); err == nil {
		t.Error("two empty folders passed")
	}
	before, after := t.TempDir(), t.TempDir()
	for _, folder := range []string{before, after} {
		file := filepath.Join(folder, "a.png")
		if err := os.WriteFile(file, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := compareFolders(&out, before, after, ""); err == nil {
		t.Error("two empty files passed")
	}
}
