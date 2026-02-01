package storage

import (
	"io"
)

type Driver interface {
	Put(path string, reader io.Reader, size int64) error
	Get(path string) (io.ReadCloser, error)
	Delete(path string) error
	Exists(path string) bool
	GetSize(path string) (int64, error)
}

var DefaultDriver Driver

func SetDriver(driver Driver) {
	DefaultDriver = driver
}

func GetDriver() Driver {
	return DefaultDriver
}
