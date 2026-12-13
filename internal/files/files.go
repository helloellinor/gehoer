// Package fil reads the program's own files: from disk, or from the files
// built into the program when it runs in a web browser.
package files

import (
	"io/fs"
	"os"
)

// Inne holds the built-in files. Nil means read from disk.
var Inne fs.FS

// Les reads a whole file.
func Les(path string) ([]byte, error) {
	if Inne != nil {
		return fs.ReadFile(Inne, path)
	}
	return os.ReadFile(path)
}

// Namn are the names of the files in a folder; none when it is not there.
func Namn(dir string) []string {
	var es []fs.DirEntry
	if Inne != nil {
		es, _ = fs.ReadDir(Inne, dir)
	} else {
		es, _ = os.ReadDir(dir)
	}
	names := make([]string, len(es))
	for i, e := range es {
		names[i] = e.Name()
	}
	return names
}

// Finst tells whether the file is there.
func Finst(path string) bool {
	var err error
	if Inne != nil {
		_, err = fs.Stat(Inne, path)
	} else {
		_, err = os.Stat(path)
	}
	return err == nil
}
