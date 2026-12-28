//go:build !tinyweb

package main

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"hash"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"syscall"
)

// On Android the game's files are built into the program, and laid out in
// the app's own storage, since the game reads them as plain files. That is
// some thousand files, so they are written only when they must be: when
// they are not there, come from another build, or do not fit.
//
// A mark tells that a set is whole. It holds the set's stamp, is taken
// away before anything is written, and laid back when all has reached the
// disk: a write cut off, even by the battery, is done over at the next
// start. It lies among the files, so it goes where they go: a phone's
// backup leaves out both.

// markPath is the mark's. Go builds no file with a name on a dot into a
// program, so none of the game's can have it.
const markPath = "assets/.whole"

// musicFont is what the game cannot start without. These are read whole at
// each start, where of the others only the size is looked at.
var musicFont = []string{
	"assets/fonts/Leland/Leland.otf",
	"assets/fonts/Leland/leland_metadata.json",
}

// gameFiles are the files of from, to be laid out in the folder to.
type gameFiles struct {
	from  fs.FS
	to    string
	sizes map[string]int64 // of each file, by its path
	paths []string         // in order
	stamp string           // the set's: another when any file is
}

func newGameFiles(from fs.FS, to string) (*gameFiles, error) {
	g := &gameFiles{from: from, to: to, sizes: map[string]int64{}}
	sums := builtInSums(from)
	all := sha256.New()
	each := func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		g.paths = append(g.paths, path)
		g.sizes[path] = info.Size()
		return addSum(all, from, path, sums[path])
	}
	if err := fs.WalkDir(from, ".", each); err != nil {
		return nil, err
	}
	g.stamp = hex.EncodeToString(all.Sum(nil))
	return g, nil
}

// addSum adds a file's name and the sum of what is in it to all. Without a
// sum made beforehand the file is read.
func addSum(all hash.Hash, from fs.FS, path, sum string) error {
	if sum == "" {
		data, err := fs.ReadFile(from, path)
		if err != nil {
			return err
		}
		own := sha256.Sum256(data)
		sum = string(own[:])
	}
	_, err := fmt.Fprintf(all, "%q %x\n", path, sum)
	return err
}

// builtInSums gives the sum of each file built into the program, by its
// path. Go makes them when it builds, and keeps them beside the files,
// where only reflection reaches (the type file in Go's embed.go): so the
// 22 MB need not be read to be told from another build's. If a later Go
// keeps them otherwise, they are left out here, and the files are read.
func builtInSums(from fs.FS) map[string]string {
	sums := map[string]string{}
	built, ok := from.(embed.FS)
	if !ok {
		return sums
	}
	list := reflect.ValueOf(built).FieldByName("files")
	if list.Kind() != reflect.Pointer || list.IsNil() ||
		list.Elem().Kind() != reflect.Slice {
		return sums
	}
	for i := range list.Elem().Len() {
		file := list.Elem().Index(i)
		if file.Kind() != reflect.Struct {
			return sums
		}
		name, sum := file.FieldByName("name"), file.FieldByName("hash")
		if name.Kind() != reflect.String ||
			sum.Kind() != reflect.Array ||
			sum.Type().Elem().Kind() != reflect.Uint8 || sum.IsZero() {
			continue
		}
		b := make([]byte, sum.Len())
		for j := range b {
			b[j] = byte(sum.Index(j).Uint())
		}
		sums[name.String()] = string(b)
	}
	return sums
}

func (g *gameFiles) path(name string) string {
	return filepath.Join(g.to, filepath.FromSlash(name))
}

// misfits are the files that are not there, or not as large as they are to
// be.
func (g *gameFiles) misfits() []string {
	var out []string
	for _, p := range g.paths {
		info, err := os.Lstat(g.path(p))
		if err != nil || !info.Mode().IsRegular() ||
			info.Size() != g.sizes[p] {
			out = append(out, p)
		}
	}
	return out
}

// readable tells whether the music font is there, to the last byte.
func (g *gameFiles) readable() bool {
	for _, p := range musicFont {
		want, err := fs.ReadFile(g.from, p)
		if err != nil {
			return false
		}
		got, err := os.ReadFile(g.path(p))
		if err != nil || !bytes.Equal(got, want) {
			return false
		}
	}
	return true
}

// toWrite are the files that must be written: none when the set is marked
// as this build's and fits.
func (g *gameFiles) toWrite() []string {
	mark, err := os.ReadFile(g.path(markPath))
	if err != nil || string(mark) != g.stamp || !g.readable() {
		return g.paths
	}
	return g.misfits()
}

// write writes the files named, over what is there, and gives how many
// bytes. One that cannot be written does not stop the others. The first
// thing that went wrong is returned; without any, whole is to be called.
func (g *gameFiles) write(names []string) (written int64, first error) {
	note := func(err error) {
		if first == nil {
			first = err
		}
	}
	err := os.Remove(g.path(markPath))
	if err != nil && !os.IsNotExist(err) {
		note(err)
	}
	for _, p := range names {
		data, err := fs.ReadFile(g.from, p)
		if err == nil {
			err = os.MkdirAll(filepath.Dir(g.path(p)), 0o755)
		}
		if err == nil {
			err = os.WriteFile(g.path(p), data, 0o644)
		}
		if err != nil {
			note(err)
			continue
		}
		written += int64(len(data))
	}
	return written, first
}

// whole marks the set as whole, when all of it has reached the disk. That
// may take a while, and the game need not wait for it.
func (g *gameFiles) whole() error {
	syscall.Sync()
	return os.WriteFile(g.path(markPath), []byte(g.stamp), 0o644)
}

// missing is how many bytes the files that do not fit take.
func (g *gameFiles) missing() int64 {
	var n int64
	for _, p := range g.misfits() {
		n += g.sizes[p]
	}
	return n
}
