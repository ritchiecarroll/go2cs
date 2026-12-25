package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func z5(h syscall.Handle) uintptr {
	var r, _, _ = syscall.SyscallN(procCloseHandle.Addr(), uintptr(h))
	return r
}
