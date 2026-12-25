package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func deferCancelAll(h uintptr) {
	defer syscall.SyscallN(procCancelIoEx.Addr(), h, 0)
	calls++
}
