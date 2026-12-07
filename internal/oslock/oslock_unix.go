//go:build !windows

// Package oslock provides advisory file locks that the kernel releases when the
// owning process exits. Callers never steal a lock by age.
package oslock

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// Acquire takes a non-blocking exclusive lock.
func Acquire(path string) (func(), error) {
	return lock(path, syscall.LOCK_EX|syscall.LOCK_NB)
}

// AcquireBlocking waits for an exclusive lock.
func AcquireBlocking(path string) (func(), error) {
	return lock(path, syscall.LOCK_EX)
}

func lock(path string, how int) (func(), error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), how); err != nil {
		file.Close()
		return nil, fmt.Errorf("another process holds %s: %w", path, err)
	}
	writePID(file)
	return func() {
		_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
		_ = file.Close()
	}, nil
}

func writePID(file *os.File) {
	if err := file.Truncate(0); err == nil {
		if _, err := file.Seek(0, 0); err == nil {
			_, _ = fmt.Fprintf(file, "%d\n", os.Getpid())
		}
	}
}
