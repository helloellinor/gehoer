//go:build !tinyweb

package files

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// SavedDir is the folder the game keeps its saved state in.
func SavedDir() (string, error) { return os.UserConfigDir() }

// ReadSaved reads a saved file.
func ReadSaved(path string) ([]byte, error) { return os.ReadFile(path) }

// OpenSaved opens a saved file for reading.
func OpenSaved(path string) (io.ReadCloser, error) { return os.Open(path) }

// WriteSaved saves a whole file. It writes a temporary file beside it,
// syncs it to the disk and renames it over the old one, so a crash or a
// full disk leaves either the old file or the new one, never half of
// one.
func WriteSaved(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(tmp, 0o644) // CreateTemp makes it 0600
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	syncDir(dir)
	return nil
}

// syncDir writes a folder's list of names to the disk, so a rename in it
// outlasts a power cut. Best effort: some systems cannot sync a folder.
func syncDir(dir string) {
	d, err := os.Open(dir)
	if err != nil {
		return
	}
	_ = d.Sync() // best effort, as above: the file itself is synced
	d.Close()
}

// RemoveSaved takes a saved file away.
func RemoveSaved(path string) error { return os.Remove(path) }

// RemoveLike takes away the saved files in dir that have part in their
// name, those cut off half written too. It is for what can be done
// without: one that will not go is left.
func RemoveLike(dir, part string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if strings.Contains(e.Name(), part) {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// AppendSaved adds data to the end of a saved file.
func AppendSaved(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// ReadAside reads a copy set aside (aside.go): here a file as any other.
func ReadAside(path string) ([]byte, error) { return os.ReadFile(path) }

// WriteAside sets a copy aside, whole or not at all.
func WriteAside(path string, data []byte) error {
	return WriteSaved(path, data)
}

// RemoveAside takes a copy away.
func RemoveAside(path string) error { return os.Remove(path) }

// LittleRoom tells whether there is room for the small files only, and
// few copies of them.
const LittleRoom = false

// Stamp tells one state of a saved file from another without reading it.
// The zero Stamp is of a file that is not there.
type Stamp struct{ info os.FileInfo }

// StampSaved is the stamp of the file at path now.
func StampSaved(path string) (Stamp, error) {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return Stamp{}, nil
	}
	return Stamp{info}, err
}

// Same tells whether nothing has been saved between the two. A file saved
// whole is another file by the same name (WriteSaved), and one added to
// is longer (AppendSaved).
func (s Stamp) Same(t Stamp) bool {
	if s.info == nil || t.info == nil {
		return s.info == t.info
	}
	return os.SameFile(s.info, t.info) && s.info.Size() == t.info.Size() &&
		s.info.ModTime().Equal(t.info.ModTime())
}

// MoveSaved puts the file at from in place of the one at to, in one step.
func MoveSaved(from, to string) error { return os.Rename(from, to) }
