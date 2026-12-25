package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

// K: a closure with an expression body.
var closer = func() (uintptr, uintptr, syscall.Errno) {
	return syscall.SyscallN(procCloseHandle.Addr(), nextFd())
}

