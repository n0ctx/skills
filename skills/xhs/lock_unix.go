//go:build darwin || linux

package main

import (
	"os"
	"syscall"
)

// Keep the inode in place. Closing the descriptor (including process death)
// releases ownership, even if a previous reader was suspended for minutes.
func tryLock(path string) (func(), error) {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		f.Close()
		if e == syscall.EWOULDBLOCK {
			return nil, nil
		}
		return nil, e
	}
	return func() { _ = f.Close() }, nil
}
