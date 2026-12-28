package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// A phone that has what raylib asks for gets that, and any other the best
// it has; one that has nothing is told why. The C is tried in C, against a
// stand-in for EGL.
func TestDisplay(t *testing.T) {
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("no C compiler")
	}
	bin := filepath.Join(t.TempDir(), "display")
	out, err := exec.Command(cc, "-Wall", "-Werror", "-o", bin,
		"testdata/display_test.c").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := exec.Command(bin).CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
}
