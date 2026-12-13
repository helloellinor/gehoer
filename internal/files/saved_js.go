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

var store = js.Global().Get("localStorage")

// SavedDir is the folder the game keeps its saved state in.
func SavedDir() (string, error) { return "/gehoer-lagra", nil }

// ReadSaved reads a saved file.
func ReadSaved(path string) ([]byte, error) {
	if store.IsUndefined() || store.IsNull() {
		return nil, fs.ErrNotExist
	}
	v := store.Call("getItem", path)
	if v.IsNull() {
		return nil, fs.ErrNotExist
	}
	return []byte(v.String()), nil
}

// Opened opens a saved file for reading.
func Opened(path string) (io.ReadCloser, error) {
	data, err := ReadSaved(path)
	if err != nil {
		return nil, err
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

// WriteSaved saves a whole file.
func WriteSaved(path string, data []byte) {
	if store.IsUndefined() || store.IsNull() {
		return
	}
	// a full or blocked storage throws; the game goes on without saving
	defer func() { recover() }()
	store.Call("setItem", path, string(data))
}

// AppendSaved adds data to the end of a saved file.
func AppendSaved(path string, data []byte) {
	old, _ := ReadSaved(path)
	WriteSaved(path, append(old, data...))
}
