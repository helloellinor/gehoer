//go:build tinyweb

package files

// In the browser built with TinyGo the program's files lie in
// Emscripten's files in memory, put there before the start
// (build-wasm.sh), where raylib reads them too. Go's own way to
// files there is WASI, which Emscripten does not give: so they are
// read through C, and the game reads them through Embedded as always.

// The three C functions are in web/wasm/glue.c, built by
// Emscripten: written here they were built with WASI's headers, where
// a folder's entry (struct dirent) is laid out otherwise than in
// Emscripten's library, and every name read from a folder was rubbish.

/*
long file_size(const char *p);
void file_read(const char *p, char *buf, long n);
int file_names(const char *p, char *buf, int n);
*/
import "C"

import (
	"bytes"
	"io"
	"io/fs"
	"strings"
	"time"
	"unsafe"
)

func init() { Embedded = cfs{} }

// cfs is Emscripten's files, as an fs.FS.
type cfs struct{}

func (cfs) Open(name string) (fs.File, error) {
	// a folder first: fopen opens a folder too, and gave it a size,
	// so a folder was taken for a file and never listed (the baked
	// pictures were all worked out again)
	if names, ok := dirNames(name); ok {
		return &cdir{name: name, names: names}, nil
	}
	p := cstr("/" + name)
	n := int(C.file_size(p))
	if n < 0 {
		err := fs.ErrNotExist
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	buf := make([]byte, n+1)
	C.file_read(p, (*C.char)(unsafe.Pointer(&buf[0])), C.long(n))
	return &cfile{name: name, r: bytes.NewReader(buf[:n]), n: n}, nil
}

func dirNames(name string) ([]string, bool) {
	buf := make([]byte, 1<<16)
	at := (*C.char)(unsafe.Pointer(&buf[0]))
	c := int(C.file_names(cstr("/"+name), at, C.int(len(buf))))
	if c < 0 {
		return nil, false
	}
	parts := strings.Split(string(buf), "\x00")
	return parts[:c], true
}

type cfile struct {
	name string
	r    *bytes.Reader
	n    int
}

func (f *cfile) Read(b []byte) (int, error) { return f.r.Read(b) }
func (f *cfile) Close() error               { return nil }
func (f *cfile) Stat() (fs.FileInfo, error) {
	return info{name: f.name, size: int64(f.n)}, nil
}

type cdir struct {
	name  string
	names []string
	at    int
}

func (d *cdir) Read([]byte) (int, error) { return 0, io.EOF }
func (d *cdir) Close() error             { return nil }
func (d *cdir) Stat() (fs.FileInfo, error) {
	return info{name: d.name, dir: true}, nil
}

// ReadDir gives the folder's entries, n at a time (all when n ≤ 0).
func (d *cdir) ReadDir(n int) ([]fs.DirEntry, error) {
	rest := d.names[d.at:]
	if n > 0 && len(rest) > n {
		rest = rest[:n]
	}
	d.at += len(rest)
	out := make([]fs.DirEntry, len(rest))
	for i, nm := range rest {
		out[i] = fs.FileInfoToDirEntry(info{name: nm})
	}
	if n > 0 && len(out) == 0 {
		return nil, io.EOF
	}
	return out, nil
}

type info struct {
	name string
	size int64
	dir  bool
}

func (i info) Name() string {
	return i.name[strings.LastIndex(i.name, "/")+1:]
}
func (i info) Size() int64        { return i.size }
func (i info) ModTime() time.Time { return time.Time{} }
func (i info) IsDir() bool        { return i.dir }
func (i info) Sys() any           { return nil }
func (i info) Mode() fs.FileMode {
	if i.dir {
		return fs.ModeDir | 0o555
	}
	return 0o444
}
