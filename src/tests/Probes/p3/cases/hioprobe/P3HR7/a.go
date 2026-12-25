package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func retClose(h uintptr) (uintptr, uintptr, syscall.Errno) {
	return syscall.SyscallN(procCloseHandle.Addr(), h)
}
