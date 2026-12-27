// patchraylib makes raylib-go ready for the Android builds: a copy of
// the module in build/raylib-android, with a few places changed, and
// build/android.mod, a go.mod that has the game built with the copy.
// It is to Android what fetchraylib and build/tinyrl are to the browser:
// nothing mended by hand lies outside the repository, and the Mac and
// Linux builds keep the module as it is.
//
// The changes are in changes.go, each with its reason. The C they call is
// in native/, and is laid in the copy beside raylib's own.
//
// Run from the project folder: go run ./cmd/patchraylib
// (scripts/raylib-android.sh does, for every script that builds for
// Android).
package main

import (
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	module = "github.com/gen2brain/raylib-go/raylib"
	dir    = "build/raylib-android"
	mod    = "build/android.mod"
	sum    = "build/android.sum"
)

// native is the C the changes call.
//
//go:embed native/*.h
var native embed.FS

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "patchraylib:", err)
		os.Exit(1)
	}
}

func run() error {
	from, err := moduleDir()
	if err != nil {
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := patchedCopy(from, dir); err != nil {
		return err
	}
	return writeMod()
}

// moduleDir is where Go keeps raylib-go, fetched first if it must be.
func moduleDir() (string, error) {
	get := exec.Command("go", "mod", "download", module)
	get.Stderr = os.Stderr
	if err := get.Run(); err != nil {
		return "", fmt.Errorf("go mod download: %w", err)
	}
	list := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", module)
	list.Stderr = os.Stderr
	out, err := list.Output()
	if err != nil {
		return "", fmt.Errorf("go list: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// patchedCopy copies raylib-go from from to to, which must not be there,
// lays native/ in it and makes the changes.
func patchedCopy(from, to string) error {
	if err := os.CopyFS(to, os.DirFS(from)); err != nil {
		return err
	}
	files, err := native.ReadDir("native")
	if err != nil {
		return err
	}
	for _, f := range files {
		data, err := native.ReadFile("native/" + f.Name())
		if err != nil {
			return err
		}
		path := filepath.Join(to, "gehoer_"+f.Name())
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return err
		}
	}
	for _, c := range changes {
		if err := c.make(to); err != nil {
			return err
		}
	}
	return nil
}

// make makes the change in the copy at root. The place must be there
// exactly once: with another raylib-go the build stops here, and does not
// go on with a change left out.
func (c change) make(root string) error {
	path := filepath.Join(root, c.file)
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	s := string(data)
	if n := strings.Count(s, c.from); n != 1 {
		return fmt.Errorf("%s: the place to patch is there %d times, "+
			"not once: %s", c.file, n, c.why)
	}
	s = strings.Replace(s, c.from, c.to, 1)
	return os.WriteFile(path, []byte(s), 0o644)
}

// writeMod writes the go.mod that has the copy in raylib-go's place, for
// go build -modfile, and its go.sum beside it.
func writeMod() error {
	data, err := os.ReadFile("go.mod")
	if err != nil {
		return err
	}
	data = fmt.Appendf(data, "\nreplace %s => ./%s\n", module, dir)
	if err := os.WriteFile(mod, data, 0o644); err != nil {
		return err
	}
	if data, err = os.ReadFile("go.sum"); err != nil {
		return err
	}
	return os.WriteFile(sum, data, 0o644)
}
