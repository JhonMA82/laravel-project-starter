//go:build !windows

package install

import (
	"fmt"
	"os"
	"syscall"
)

// lockFile takes an exclusive advisory lock with flock. The descriptor stays
// open for the lifetime of the lock; the kernel releases it if the process
// dies, so no age-based heuristics are needed. The file is intentionally left
// in place: unlinking it would let a third writer lock a new inode while a
// waiter still holds the old one.
func lockFile(path string) (func(), error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		return nil, fmt.Errorf("another install is running for this project (%s): %w", path, err)
	}
	if err := file.Truncate(0); err == nil {
		if _, err := file.Seek(0, 0); err == nil {
			_, _ = fmt.Fprintf(file, "%d\n", os.Getpid())
		}
	}
	return func() {
		_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
		_ = file.Close()
	}, nil
}
