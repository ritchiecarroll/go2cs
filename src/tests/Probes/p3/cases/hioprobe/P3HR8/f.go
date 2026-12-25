package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var fx = first(syscall.SyscallN(procCloseHandle.Addr(), mkh()))

func fafter() int {
	calls++
	return calls
}
