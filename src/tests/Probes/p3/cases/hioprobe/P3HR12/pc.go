package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var pch uintptr
var pcu unsafe.Pointer
var pcx = first(syscall.SyscallN(procCreateIoCompletionPort.Addr(), pch, 0, uintptr(pcu), 0))

func pcafter() int {
	calls++
	return calls
}
