//go:build !js && !tinyweb

package files

import (
	"io"
	"os"
	"path/filepath"
)

// Mappe is the folder the game keeps its saved state in.
func Mappe() (string, error) { return os.UserConfigDir() }

// Hent reads a saved file.
func Hent(path string) ([]byte, error) { return os.ReadFile(path) }

// Opna opens a saved file for reading.
func Opna(path string) (io.ReadCloser, error) { return os.Open(path) }

// Lagra saves a whole file.
func Lagra(path string, data []byte) {
	os.MkdirAll(filepath.Dir(path), 0o755)
	os.WriteFile(path, data, 0o644)
}

// LeggTil adds data to the end of a saved file.
func LeggTil(path string, data []byte) {
	os.MkdirAll(filepath.Dir(path), 0o755)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	f.Write(data)
}
