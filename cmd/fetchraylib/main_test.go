package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/hex"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

// An unpacking that stops midway leaves no raylib: the next run would
// take the half for the whole, since it looks only for raylib.h, and the
// browser build would then stop at a file that is not there.
func TestHalfUnpackedIsNone(t *testing.T) {
	t.Chdir(t.TempDir())
	archive := raylibArchive(t)
	if err := unpack(archive[:len(archive)/2]); err == nil {
		t.Fatal("half an archive was unpacked without an error")
	}
	header := filepath.Join(dir, "src", "raylib.h")
	if _, err := os.Stat(header); err == nil {
		t.Errorf("%s is there after half an unpacking", header)
	}

	// and what the half left behind is not in the way of the whole
	if err := unpack(archive); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"raylib.h", "rcore.c"} {
		_, err := os.Stat(filepath.Join(dir, "src", name))
		if err != nil {
			t.Error(err)
		}
	}
}

// raylibArchive is a made-up archive as GitHub makes them: raylib.h
// first, then a file so large that half the archive ends within it.
func raylibArchive(t *testing.T) []byte {
	t.Helper()
	noise := rand.NewChaCha8([32]byte{}) // it does not compress
	large := make([]byte, 100_000)
	_, _ = noise.Read(large) // it never fails
	var archive bytes.Buffer
	gz := gzip.NewWriter(&archive)
	tw := tar.NewWriter(gz)
	for _, f := range []struct {
		name    string
		content []byte
	}{
		{"raylib-5.5/src/raylib.h", []byte("#define RAYLIB_H\n")},
		{"raylib-5.5/src/rcore.c", large},
	} {
		err := tw.WriteHeader(&tar.Header{Name: f.name, Mode: 0o644,
			Typeflag: tar.TypeReg, Size: int64(len(f.content))})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(f.content); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return archive.Bytes()
}

func TestCheckSum(t *testing.T) {
	// the sha256 of "abc" (FIPS 180-2, appendix B.1)
	const abc = "ba7816bf8f01cfea414140de5dae2223" +
		"b00361a396177a9cb410ff61f20015ad"
	if err := checkSum([]byte("abc"), abc); err != nil {
		t.Errorf("the right sum: %v", err)
	}
	if err := checkSum([]byte("abd"), abc); err == nil {
		t.Error("a wrong sum was taken")
	}
}

// The pinned sum is a whole sha256 in lower-case hex, as checkSum
// writes the one it gets: else no archive could ever match it.
func TestPinnedSumIsWellFormed(t *testing.T) {
	b, err := hex.DecodeString(sourceSHA256)
	if err != nil || len(b) != 32 {
		t.Fatalf("sourceSHA256 %q is not a sha256 in hex", sourceSHA256)
	}
	if hex.EncodeToString(b) != sourceSHA256 {
		t.Errorf("sourceSHA256 %q is not in lower case", sourceSHA256)
	}
}
