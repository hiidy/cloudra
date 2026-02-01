package local

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Driver implements storage.Driver for local filesystem storage.
type Driver struct {
	basePath string
}

// NewDriverWithPath creates a new local storage driver with the specified base path.
func NewDriverWithPath(basePath string) (*Driver, error) {
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, fmt.Errorf("create storage directory: %w", err)
	}

	return &Driver{basePath: basePath}, nil
}

func (d *Driver) fullPath(path string) string {
	return filepath.Join(d.basePath, path)
}

// Put stores content at the specified path.
func (d *Driver) Put(path string, reader io.Reader, size int64) error {
	fullPath := d.fullPath(path)

	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create directory %s: %w", dir, err)
	}

	file, err := os.Create(fullPath)
	if err != nil {
		return fmt.Errorf("create file %s: %w", fullPath, err)
	}
	defer file.Close()

	if _, err := io.Copy(file, reader); err != nil {
		return fmt.Errorf("write file %s: %w", fullPath, err)
	}
	return nil
}

// Get retrieves content from the specified path.
func (d *Driver) Get(path string) (io.ReadCloser, error) {
	fullPath := d.fullPath(path)
	file, err := os.Open(fullPath)
	if err != nil {
		return nil, fmt.Errorf("open file %s: %w", fullPath, err)
	}
	return file, nil
}

// Delete removes the content at the specified path.
func (d *Driver) Delete(path string) error {
	fullPath := d.fullPath(path)
	if !d.Exists(path) {
		return nil
	}
	if err := os.Remove(fullPath); err != nil {
		return fmt.Errorf("delete file %s: %w", fullPath, err)
	}
	return nil
}

// Exists checks if content exists at the specified path.
func (d *Driver) Exists(path string) bool {
	fullPath := d.fullPath(path)
	_, err := os.Stat(fullPath)
	return err == nil
}

// GetSize returns the size of the content at the specified path.
func (d *Driver) GetSize(path string) (int64, error) {
	fullPath := d.fullPath(path)
	info, err := os.Stat(fullPath)
	if err != nil {
		return 0, fmt.Errorf("stat file %s: %w", fullPath, err)
	}
	return info.Size(), nil
}
