package main

import "syscall"

func tryLock(path string) (func(), error) {
	name, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return nil, e
	}
	// A zero share mask denies other opens until the owning handle closes.
	h, e := syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if e == syscall.Errno(32) {
		return nil, nil
	} // ERROR_SHARING_VIOLATION
	if e != nil {
		return nil, e
	}
	return func() { _ = syscall.CloseHandle(h) }, nil
}
