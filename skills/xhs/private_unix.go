//go:build darwin || linux

package main

import (
	"os"
	"syscall"
)

func privateDir(path string) error {
	if err := os.MkdirAll(path, 0700); err != nil {
		return err
	}
	st, err := os.Lstat(path)
	if err != nil || !st.IsDir() || int(st.Sys().(*syscall.Stat_t).Uid) != os.Getuid() {
		return stateFailure
	}
	if st.Mode().Perm() != 0700 {
		return os.Chmod(path, 0700)
	}
	return nil
}
