//go:build !js && !tinyweb

package files

import (
	"io"
	"os"
	"path/filepath"
)

// SavedDir is the folder the game keeps its saved state in.
func SavedDir() (string, error) { return os.UserConfigDir() }

// ReadSaved reads a saved file.
func ReadSaved(path string) ([]byte, error) { return os.ReadFile(path) }

// Opened opens a saved file for reading.
func Opened(path string) (io.ReadCloser, error) { return os.Open(path) }

// WriteSaved saves a whole file.
func WriteSaved(path string, data []byte) {
	os.MkdirAll(filepath.Dir(path), 0o755)
	os.WriteFile(path, data, 0o644)
}

// AppendSaved adds data to the end of a saved file.
func AppendSaved(path string, data []byte) {
	os.MkdirAll(filepath.Dir(path), 0o755)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	f.Write(data)
}
