package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var rh uintptr
var _ = first(syscall.SyscallN(procCloseHandle.Addr(), rh))

func rafter() int {
	calls++
	return calls
}
