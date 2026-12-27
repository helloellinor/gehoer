//go:build unix

package main

import (
	"fmt"
	"os"
	"syscall"
)

// lock waits until no other try holds the lock called name, and takes it.
// The system lets go of it when this program ends, however it ends.
func lock(name string) (unlock func(), err error) {
	path, err := state(name + ".lock")
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	fd := int(f.Fd())
	if syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		fmt.Printf("Waiting for another try (%s) to finish.\n", name)
		if err := syscall.Flock(fd, syscall.LOCK_EX); err != nil {
			f.Close()
			return nil, fmt.Errorf("the lock %s: %w", path, err)
		}
	}
	return func() { f.Close() }, nil
}
