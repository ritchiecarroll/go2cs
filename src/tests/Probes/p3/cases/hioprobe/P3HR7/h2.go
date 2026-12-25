package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func plainEllipsis(h uintptr) {
	args := []uintptr{h}
	syscall.SyscallN(procCloseHandle.Addr(), args...)
}
