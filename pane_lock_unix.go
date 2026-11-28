//go:build !windows

package main

import (
	"os"

	"golang.org/x/sys/unix"
)

func lockPane(file *os.File) (func(), error) {
	fd := int(file.Fd())
	if err := unix.Flock(fd, unix.LOCK_EX); err != nil {
		return nil, err
	}
	return func() { _ = unix.Flock(fd, unix.LOCK_UN) }, nil
}
