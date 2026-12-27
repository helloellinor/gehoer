package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// When the player comes back, a dead stream is opened again, and only
// then; and never by two at once. The C is tried in C, against a stand-in
// for Android.
func TestResume(t *testing.T) {
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("no C compiler")
	}
	bin := filepath.Join(t.TempDir(), "resume")
	out, err := exec.Command(cc, "-Wall", "-Werror", "-Wno-unused-function",
		"-pthread", "-o", bin, "testdata/resume_test.c").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := exec.Command(bin).CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
}
