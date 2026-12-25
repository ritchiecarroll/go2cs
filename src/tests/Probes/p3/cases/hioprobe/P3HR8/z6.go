package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func z6(h syscall.Handle) uintptr {
	var x = first(syscall.SyscallN(procCloseHandle.Addr(), uintptr(h)))
	return x
}
