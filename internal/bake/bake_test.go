package bake

import (
	"image/color"
	"os"
	"slices"
	"testing"
	"testing/fstest"

	"gehoer/internal/files"
)

// The preview takes its pictures after a few frames: with
// WaitForPictures the first asking must give the picture, never nil.
func TestLaterWaits(t *testing.T) {
	WaitForPictures = true
	defer func() { WaitForPictures = false }()
	want := color.RGBA{1, 2, 3, 4}
	px := Later("test-waits", 1, 1, func() []color.RGBA {
		return []color.RGBA{want}
	})
	if len(px) != 1 || px[0] != want {
		t.Fatalf("got %v, want one pixel %v", px, want)
	}
}

// A picture written by the bake is read back pixel for pixel, though the
// file holds only the part of it that is not clear.
func TestBakedPictureComesBack(t *testing.T) {
	bakedList = nil
	defer func() { files.Embedded, bakedList = nil, nil }()

	const w, h = 5, 4
	want := make([]color.RGBA, w*h)
	want[1*w+2] = color.RGBA{10, 20, 30, 255}
	want[2*w+3] = color.RGBA{200, 100, 50, 128} // half clear

	// bake it into a folder, and hand the game that folder's files
	dir := t.TempDir()
	t.Setenv("GEHOER_BAKE", dir)
	Picture("test-picture", w, h, func() []color.RGBA { return want })
	made, err := os.ReadDir(dir)
	if err != nil || len(made) != 1 {
		t.Fatalf("the bake wrote %v (%v), want one file", made, err)
	}
	// the files of the last bake are found by this name: another would
	// lose them all, and the game would work every picture out
	name := made[0].Name()
	if want := "test-picture-5x4@2,1,2,2.png"; name != want {
		t.Errorf("the file is named %s, want %s", name, want)
	}
	data, err := os.ReadFile(dir + "/" + name)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GEHOER_BAKE", "")
	files.Embedded = fstest.MapFS{
		bakedDir + "/" + name:           {Data: data},
		bakedDir + "/not-a-picture.txt": {Data: []byte("x")},
	}
	got := Picture("test-picture", w, h, func() []color.RGBA {
		t.Error("worked out again, though it is baked")
		return want
	})
	if !slices.Equal(got, want) {
		t.Errorf("came back as %v, want %v", got, want)
	}

	// another size is another picture: it is worked out
	worked := false
	Picture("test-picture", w, h+1, func() []color.RGBA {
		worked = true
		return make([]color.RGBA, w*(h+1))
	})
	if !worked {
		t.Error("used the baked picture at another size")
	}
}
