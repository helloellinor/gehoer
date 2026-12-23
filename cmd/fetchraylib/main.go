// fetchraylib makes raylib ready for the browser build
// (build-wasm.sh): the source of raylib 5.5 in build/raylib-5.5,
// fetched from GitHub when it is not there, with the three places the
// game needs otherwise than raylib has them. So a fresh clone builds:
// nothing mended by hand lives outside the repository.
//
// The three changes (each is left alone when it is already made):
//
//  1. platforms/rcore_web.c: the canvas in the screen's own pixels, as
//     the page lays it out, not in the page's points: sharp on a Retina
//     screen and on a phone.
//  2. external/miniaudio.h (0.11.21): with the sound on a thread of its
//     own (AudioWorklet) the page was never handed its device, and the
//     sound stopped at the first tap. Fixed upstream in 0.11.22.
//  3. external/miniaudio.h: what the sound asks of the browser is a C
//     struct, and miniaudio fills in the fields it knows. Emscripten has
//     since given it one more, renderSizeHint, and that one held what
//     lay on the stack before. Which number that is hangs on how the
//     whole game was compiled. It happened to be 0, the browser's own
//     choice, till some code was moved and it became 539120: Chrome
//     refuses that, and the game never started. Now the struct is
//     emptied first, so it is always 0.
//
// Run from the project folder: go run ./cmd/fetchraylib
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	dir = "build/raylib-5.5"
	// the sha256 of the archive at source, as fetched 2026-12-19:
	// unpacked, it is the build/raylib-5.5 the live release was built
	// from, file for file, save the changes. A tag moved or an
	// archive made anew by GitHub stops the build here; see what
	// changed before this is changed.
	sourceSHA256 = "aea98ecf5bc5c5e0b789a76de0083a21" +
		"a70457050ea4cc2aec7566935f5e258e"
	source = "https://github.com/raysan5/raylib/archive/refs/tags/5.5.tar.gz"
)

// change is one mended place: the file, what raylib has, what the game
// needs, and the built files that hang on it.
type change struct {
	file, from, to string
	objects        []string
}

var changes = []change{{
	file: "src/platforms/rcore_web.c",
	from: `    int width = EM_ASM_INT( return window.innerWidth; );
    int height = EM_ASM_INT( return window.innerHeight; );
`,
	to: `    // gehoer: the canvas in the screen's own pixels, not the page's points
    // (the canvas as the page lays it out, which may be less than the window)
    int width = EM_ASM_INT( return Math.round((Module.canvas.clientWidth || window.innerWidth)*(window.devicePixelRatio || 1)); );
    int height = EM_ASM_INT( return Math.round((Module.canvas.clientHeight || window.innerHeight)*(window.devicePixelRatio || 1)); );
`,
	objects: []string{"rcore.o"},
}, {
	file: "src/external/miniaudio.h",
	from: `                webaudio: emscriptenGetAudioObject($0),
                state:    1 /* 1 = ma_device_state_stopped */
            });
        }, pDevice->webaudio.audioContext);`,
	to: `                webaudio: emscriptenGetAudioObject($0),
                state:    1, /* 1 = ma_device_state_stopped */
                pDevice:  $1 /* gehoer: was missing (fixed in miniaudio 0.11.22) */
            });
        }, pDevice->webaudio.audioContext, pDevice);`,
	objects: []string{"raudio.o"},
}, {
	file: "src/external/miniaudio.h",
	from: `
        EmscriptenWebAudioCreateAttributes audioContextAttributes;
`,
	to: `
        /* gehoer: emptied, for it has a field not filled in below */
        EmscriptenWebAudioCreateAttributes audioContextAttributes = {0};
`,
	objects: []string{"raudio.o"},
}}

func main() {
	if _, err := os.Stat(filepath.Join(dir, "src", "raylib.h")); err != nil {
		fmt.Println("fetching raylib 5.5 from", source)
		if err := fetch(); err != nil {
			fmt.Fprintln(os.Stderr, "fetchraylib:", err)
			os.Exit(1)
		}
	}
	for _, c := range changes {
		if err := mend(c); err != nil {
			fmt.Fprintln(os.Stderr, "fetchraylib:", err)
			os.Exit(1)
		}
	}
}

// fetch unpacks raylib's source into dir, once its sum is the one
// pinned: nothing is written from an archive that is not.
func fetch() error {
	res, err := http.Get(source)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", source, res.Status)
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if err := checkSum(data, sourceSHA256); err != nil {
		return fmt.Errorf("%s: %v", source, err)
	}
	return unpack(data)
}

// checkSum reports whether data's sha256 is want, in hex.
func checkSum(data []byte, want string) error {
	got := fmt.Sprintf("%x", sha256.Sum256(data))
	if got != want {
		return fmt.Errorf("sha256 is %s, want %s", got, want)
	}
	return nil
}

// unpack lays raylib's source from a .tar.gz into dir. It is unpacked
// beside dir and put in its place when all of it is there: main takes a
// dir with raylib.h in it as whole, so half of one must never lie there.
func unpack(data []byte) error {
	part := dir + ".part"
	// what an earlier run may have left behind
	for _, old := range []string{part, dir} {
		if err := os.RemoveAll(old); err != nil {
			return err
		}
	}
	if err := unpackTo(part, data); err != nil {
		return err
	}
	return os.Rename(part, dir)
}

// unpackTo writes the files of a .tar.gz into the folder to.
func unpackTo(to string, data []byte) error {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return err
	}
	for tr := tar.NewReader(gz); ; {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		// raylib-5.5/src/… → <to>/src/…, and nothing that would
		// land outside it
		_, rest, ok := strings.Cut(h.Name, "/")
		if !ok || rest == "" || strings.Contains(rest, "..") {
			continue
		}
		path := filepath.Join(to, rest)
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(path, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			f, err := os.Create(path)
			if err != nil {
				return err
			}
			_, err = io.Copy(f, tr)
			// a full disk may first be told of here
			if err := errors.Join(err, f.Close()); err != nil {
				return err
			}
		}
	}
}

// mend makes one change, if it is not made already, and takes away the
// built files that were made from the file as it was.
func mend(c change) error {
	path := filepath.Join(dir, c.file)
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	s := string(data)
	if strings.Contains(s, c.to) {
		return nil // made already
	}
	if strings.Count(s, c.from) != 1 {
		return fmt.Errorf("%s: the place to patch was not found", c.file)
	}
	s = strings.Replace(s, c.from, c.to, 1)
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		return err
	}
	fmt.Println("patched", c.file)
	old, _ := filepath.Glob("build/tinyweb/rl*/*.o")
	for _, o := range old {
		for _, name := range c.objects {
			if filepath.Base(o) == name {
				os.Remove(o)
			}
		}
	}
	return nil
}
