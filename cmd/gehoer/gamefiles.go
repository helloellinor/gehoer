//go:build !tinyweb

package main

import (
	"io/fs"
	"os"
	"path/filepath"
)

// writeFiles writes every file of from into the folder to, each at its own
// path, over what is there. A file that cannot be written does not stop the
// others: on a full phone the game may do without one, and cannot do
// without all. The first thing that went wrong is returned.
func writeFiles(from fs.FS, to string) error {
	var first error
	note := func(err error) {
		if first == nil {
			first = err
		}
	}
	write := func(path string) error {
		data, err := fs.ReadFile(from, path)
		if err != nil {
			return err
		}
		target := filepath.Join(to, path)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	}
	each := func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			note(err)
		} else if !d.IsDir() {
			note(write(path))
		}
		return nil // and on to the next
	}
	note(fs.WalkDir(from, ".", each))
	return first
}
