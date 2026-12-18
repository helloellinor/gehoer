// fetchraylib makes raylib ready for the browser build
// (build-wasm.sh): the source of raylib 5.5 in build/raylib-5.5,
// fetched from GitHub when it is not there, with the two lines the game
// needs otherwise than raylib has them. So a fresh clone builds: nothing
// mended by hand lives outside the repository.
//
// The two changes (each is left alone when it is already made):
//
//  1. platforms/rcore_web.c: the canvas in the screen's own pixels, as
//     the page lays it out, not in the page's points: sharp on a Retina
//     screen and on a phone.
//  2. external/miniaudio.h (0.11.21): with the sound on a thread of its
//     own (AudioWorklet) the page was never handed its device, and the
//     sound stopped at the first tap. Fixed upstream in 0.11.22.
//
// Run from the project folder: go run ./cmd/fetchraylib
package main

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	dir    = "build/raylib-5.5"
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

// fetch unpacks raylib's source into dir.
func fetch() error {
	res, err := http.Get(source)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", source, res.Status)
	}
	gz, err := gzip.NewReader(res.Body)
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
		// raylib-5.5/src/… → build/raylib-5.5/src/…, and nothing
		// that would land outside it
		_, rest, ok := strings.Cut(h.Name, "/")
		if !ok || rest == "" || strings.Contains(rest, "..") {
			continue
		}
		path := filepath.Join(dir, rest)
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
			f.Close()
			if err != nil {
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
