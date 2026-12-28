//go:build tinyweb

package files

// In the browser built with TinyGo (tinyweb) the saved state lives in
// localStorage: one entry per file, by the keys the older web build
// used, so a player's progress is found again. The
// calls are C, done in JavaScript by Emscripten
// (web/wasm/glue.c).

/*
int gehoer_storage_len(const char *key);
void gehoer_storage_get(const char *key, char *buf, int n);
int gehoer_storage_set(const char *key, const char *val, int n);
void gehoer_storage_remove(const char *key);
void gehoer_storage_failed(int whole);
int gehoer_storage_has(const char *key);
int gehoer_packed_logs(void);
*/
import "C"

import (
	"errors"
	"io"
	"io/fs"
	"path"
	"strconv"
	"unsafe"
)

// SavedDir is the folder the game keeps its saved state in.
func SavedDir() (string, error) { return "/gehoer-lagra", nil }

func cstr(s string) *C.char {
	b := append([]byte(s), 0)
	return (*C.char)(unsafe.Pointer(&b[0]))
}

// localStorage is the browser's storage, one entry at a time.
type localStorage struct{}

func (localStorage) has(key string) bool {
	return C.gehoer_storage_has(cstr(key)) != 0
}

func (localStorage) get(key string) (string, bool) {
	k := cstr(key)
	n := int(C.gehoer_storage_len(k))
	if n < 0 {
		return "", false
	}
	buf := make([]byte, n+1) // and the closing nought
	C.gehoer_storage_get(k, (*C.char)(unsafe.Pointer(&buf[0])), C.int(n))
	return string(buf[:n]), true
}

func (localStorage) set(key, value string) bool {
	v := append([]byte(value), 0)
	return C.gehoer_storage_set(cstr(key), (*C.char)(unsafe.Pointer(&v[0])),
		C.int(len(value))) != 0
}

func (localStorage) remove(key string) {
	C.gehoer_storage_remove(cstr(key))
}

// saved is every saved file, in parts (parts.go). It packs the logs when
// the page has heard from the server that they may be (packparts.go).
var saved = parts{store: localStorage{}, packs: func() bool {
	return strconv.Itoa(int(C.gehoer_packed_logs())) == PackedVersion
}}

// errNotStored is a write the browser refused: its storage is full or
// turned off. The entry keeps what it held before, and the page tells the
// player (gehoerNotSaved in web/index.html).
var errNotStored = errors.New("files: the browser did not store it")

// ReadSaved reads a saved file.
func ReadSaved(path string) ([]byte, error) {
	v, ok := saved.read(path)
	if !ok {
		return nil, fs.ErrNotExist
	}
	return []byte(v), nil
}

// OpenSaved opens a saved file for reading, a piece at a time, unpacked.
func OpenSaved(path string) (io.ReadCloser, error) {
	r, ok := saved.open(path)
	if !ok {
		return nil, fs.ErrNotExist
	}
	return r, nil
}

// WriteSaved saves a whole file. No temporary file and rename here:
// localStorage.setItem replaces an entry whole or not at all already.
func WriteSaved(path string, data []byte) error {
	if !saved.write(path, string(data)) {
		C.gehoer_storage_failed(1)
		return errNotStored
	}
	return nil
}

// RemoveSaved takes a saved file away, with its parts.
func RemoveSaved(path string) error {
	saved.remove(path)
	return nil
}

// RemoveLike is for the synced progress, which the page does not have.
func RemoveLike(dir, part string) {}

// AppendSaved adds data to the end of a saved file: it writes the last
// part only, never the whole file.
func AppendSaved(path string, data []byte) error {
	if len(data) > 0 && !saved.add(path, string(data)) {
		C.gehoer_storage_failed(0)
		return errNotStored
	}
	return nil
}

// ReadAside reads a copy set aside (aside.go).
func ReadAside(name string) ([]byte, error) {
	v, ok := saved.readAside(path.Base(name))
	if !ok {
		return nil, fs.ErrNotExist
	}
	return v, nil
}

// WriteAside sets a copy aside. The player is not told when there is no
// room: nothing of theirs is lost by it.
func WriteAside(name string, data []byte) error {
	if !saved.writeAside(path.Base(name), data) {
		return errNotStored
	}
	return nil
}

// RemoveAside takes a copy away.
func RemoveAside(name string) error {
	saved.removeAside(path.Base(name))
	return nil
}

// LittleRoom tells whether there is room for the small files only, and
// few copies of them. The logs fill a browser's storage by themselves.
const LittleRoom = true

// Stamp, StampSaved and MoveSaved are for the apps' accounts
// (drill.Sync). In a browser the page has the account, and nothing calls
// them.
type Stamp struct{}

func StampSaved(string) (Stamp, error) { return Stamp{}, errNotStored }

func (Stamp) Same(Stamp) bool { return false }

func MoveSaved(from, to string) error { return errNotStored }
