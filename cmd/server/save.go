package main

import (
	"hash/crc32"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// saveLocks let one upload at a time read and write what a player has
// kept. Players share the locks, so there is a fixed number of them.
type saveLocks [64]sync.Mutex

// of is the lock of an account or a guest.
func (l *saveLocks) of(id string) *sync.Mutex {
	return &l[crc32.ChecksumIEEE([]byte(id))%uint32(len(l))]
}

// halfWritten ends the names of files that are being written.
const halfWritten = ".ny"

// tidy takes away what saveWhole had begun when the server was killed.
// Nothing reads those files, but each may be as large as the progress. The
// newest are left, for another server may be writing them this moment.
func tidy(dir string) {
	for _, folder := range []string{"framgang", "gjester", "apart/*"} {
		begun, _ := filepath.Glob(filepath.Join(dir, folder,
			"*.json.*"+halfWritten))
		for _, path := range begun {
			info, err := os.Stat(path)
			if err == nil && time.Since(info.ModTime()) > time.Hour {
				_ = os.Remove(path) // the next start tries again
			}
		}
	}
}

// saveWhole puts data in place as the file at path in one step. Whoever
// reads the file, or finds it after a crash, has the old one or the new.
// The file beside it has a name of its own, so that two who save at once
// never write into the same one.
func saveWhole(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path),
		filepath.Base(path)+".*"+halfWritten)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if closed := f.Close(); err == nil {
		err = closed
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		_ = os.Remove(f.Name()) // the error above is the one to tell
	}
	return err
}
