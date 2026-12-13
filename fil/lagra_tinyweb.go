//go:build tinyweb

package fil

// In the browser built with TinyGo (tinyweb) the saved state lives in
// localStorage, as in the other web build (lagra_js.go): one entry per
// file, by the same keys, so a player's progress is found again. The
// three calls are C, done in JavaScript by Emscripten
// (build/tinyweb/tinyweb.c).

/*
int gehoer_lager_len(const char *key);
void gehoer_lager_les(const char *key, char *buf, int n);
void gehoer_lager_set(const char *key, const char *val, int n);
*/
import "C"

import (
	"bytes"
	"io"
	"io/fs"
	"unsafe"
)

// Mappe is the folder the game keeps its saved state in.
func Mappe() (string, error) { return "/gehoer-lagra", nil }

func cstr(s string) *C.char {
	b := append([]byte(s), 0)
	return (*C.char)(unsafe.Pointer(&b[0]))
}

// Hent reads a saved file.
func Hent(path string) ([]byte, error) {
	k := cstr(path)
	n := int(C.gehoer_lager_len(k))
	if n < 0 {
		return nil, fs.ErrNotExist
	}
	buf := make([]byte, n+1) // and the closing nought
	C.gehoer_lager_les(k, (*C.char)(unsafe.Pointer(&buf[0])), C.int(n))
	return buf[:n], nil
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
	v := append(append([]byte{}, data...), 0)
	C.gehoer_lager_set(cstr(path), (*C.char)(unsafe.Pointer(&v[0])),
		C.int(len(data)))
}

// LeggTil adds data to the end of a saved file.
func LeggTil(path string, data []byte) {
	old, _ := Hent(path)
	Lagra(path, append(old, data...))
}
