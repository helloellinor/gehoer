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

// localStorage is the browser's storage, one entry at a time. A full
// or blocked storage throws; the game goes on without saving.
type localStorage struct{}

func (localStorage) get(key string) (string, bool) {
	if store.IsUndefined() || store.IsNull() {
		return "", false
	}
	v := store.Call("getItem", key)
	if v.IsNull() {
		return "", false
	}
	return v.String(), true
}

func (localStorage) set(key, value string) {
	if store.IsUndefined() || store.IsNull() {
		return
	}
	defer func() { recover() }()
	store.Call("setItem", key, value)
}

func (localStorage) remove(key string) {
	if store.IsUndefined() || store.IsNull() {
		return
	}
	store.Call("removeItem", key)
}

// saved is every saved file, in parts (parts.go).
var saved = parts{store: localStorage{}}

// ReadSaved reads a saved file.
func ReadSaved(path string) ([]byte, error) {
	v, ok := saved.read(path)
	if !ok {
		return nil, fs.ErrNotExist
	}
	return []byte(v), nil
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
	saved.write(path, string(data))
}

// AppendSaved adds data to the end of a saved file: it writes the last
// part only, never the whole file.
func AppendSaved(path string, data []byte) {
	if len(data) > 0 {
		saved.add(path, string(data))
	}
}
