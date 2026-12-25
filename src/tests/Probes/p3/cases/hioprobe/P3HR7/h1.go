package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func deferEllipsis(h uintptr) {
	args := []uintptr{h}
	defer syscall.SyscallN(procCloseHandle.Addr(), args...)
	calls++
}
