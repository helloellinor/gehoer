//go:build js

package files

import (
	"bytes"
	"io"
	"io/fs"
	"syscall/js"
)

// In the browser the saved state lives in localStorage, one entry per file,
// keyed by its path. It stays in that browser until the site data is cleared.

var lager = js.Global().Get("localStorage")

// Mappe is the folder the game keeps its saved state in.
func Mappe() (string, error) { return "/gehoer-lagra", nil }

// Hent reads a saved file.
func Hent(path string) ([]byte, error) {
	if lager.IsUndefined() || lager.IsNull() {
		return nil, fs.ErrNotExist
	}
	v := lager.Call("getItem", path)
	if v.IsNull() {
		return nil, fs.ErrNotExist
	}
	return []byte(v.String()), nil
}

// Opna opens a saved file for reading.
func Opna(path string) (io.ReadCloser, error) {
	data, err := Hent(path)
	if err != nil {
		return nil, err
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

// Lagra saves a whole file.
func Lagra(path string, data []byte) {
	if lager.IsUndefined() || lager.IsNull() {
		return
	}
	// a full or blocked storage throws; the game goes on without saving
	defer func() { recover() }()
	lager.Call("setItem", path, string(data))
}

// LeggTil adds data to the end of a saved file.
func LeggTil(path string, data []byte) {
	old, _ := Hent(path)
	Lagra(path, append(old, data...))
}
