package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var c1h uintptr
var c1r, _, _ = syscall.SyscallN(procCloseHandle.Addr(), c1h)

func c1after() int {
	calls++
	return calls
}
