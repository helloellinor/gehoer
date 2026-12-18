//go:build tinyweb

package files

// In the browser built with TinyGo (tinyweb) the saved state lives in
// localStorage, as in the other web build (saved_js.go): one entry per
// file, by the same keys, so a player's progress is found again. The
// three calls are C, done in JavaScript by Emscripten
// (web/wasm/glue.c).

/*
int gehoer_storage_len(const char *key);
void gehoer_storage_get(const char *key, char *buf, int n);
void gehoer_storage_set(const char *key, const char *val, int n);
void gehoer_storage_append(const char *key, const char *val, int n);
*/
import "C"

import (
	"bytes"
	"io"
	"io/fs"
	"unsafe"
)

// SavedDir is the folder the game keeps its saved state in.
func SavedDir() (string, error) { return "/gehoer-lagra", nil }

func cstr(s string) *C.char {
	b := append([]byte(s), 0)
	return (*C.char)(unsafe.Pointer(&b[0]))
}

// ReadSaved reads a saved file.
func ReadSaved(path string) ([]byte, error) {
	k := cstr(path)
	n := int(C.gehoer_storage_len(k))
	if n < 0 {
		return nil, fs.ErrNotExist
	}
	buf := make([]byte, n+1) // and the closing nought
	C.gehoer_storage_get(k, (*C.char)(unsafe.Pointer(&buf[0])), C.int(n))
	return buf[:n], nil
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
	v := append(append([]byte{}, data...), 0)
	C.gehoer_storage_set(cstr(path), (*C.char)(unsafe.Pointer(&v[0])),
		C.int(len(data)))
}

// AppendSaved adds data to the end of a saved file without copying the
// existing contents back through Go memory.
func AppendSaved(path string, data []byte) {
	if len(data) == 0 {
		return
	}
	C.gehoer_storage_append(cstr(path), (*C.char)(unsafe.Pointer(&data[0])),
		C.int(len(data)))
}
