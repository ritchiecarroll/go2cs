package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var lh uintptr
var lx = first(syscall.SyscallN(procCancelIoEx.Addr(), lh, 0))

func lafter() int {
	calls++
	return calls
}
