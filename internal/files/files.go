// Package files reads the program's own files: from disk, or from the files
// built into the program when it runs in a web browser.
package files

import (
	"errors"
	"io/fs"
	"log"
	"os"
)

// Embedded holds the built-in files. Nil means read from disk.
var Embedded fs.FS

// Read reads a whole file.
func Read(path string) ([]byte, error) {
	if Embedded != nil {
		return fs.ReadFile(Embedded, path)
	}
	return os.ReadFile(path)
}

// Names are the names of the files in a folder; none when it is not there.
// A folder that is there and cannot be read is told of in the log.
func Names(dir string) []string {
	var es []fs.DirEntry
	var err error
	if Embedded != nil {
		es, err = fs.ReadDir(Embedded, dir)
	} else {
		es, err = os.ReadDir(dir)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("files: listing %s: %v", dir, err)
	}
	names := make([]string, len(es))
	for i, e := range es {
		names[i] = e.Name()
	}
	return names
}

// Exists tells whether the file is there.
func Exists(path string) bool {
	var err error
	if Embedded != nil {
		_, err = fs.Stat(Embedded, path)
	} else {
		_, err = os.Stat(path)
	}
	return err == nil
}
