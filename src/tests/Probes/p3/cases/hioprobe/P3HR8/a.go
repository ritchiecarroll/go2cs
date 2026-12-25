package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var ah uintptr
var aport = first(syscall.SyscallN(procCreateIoCompletionPort.Addr(), ah, 0, 0, 0))

func aafter() int {
	calls++
	return calls
}
