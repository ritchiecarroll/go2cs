package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var pah uintptr
var pap *uint32
var pax = first(syscall.SyscallN(procCreateIoCompletionPort.Addr(), pah, 0, uintptr(unsafe.Pointer(pap)), 0))

func paafter() int {
	calls++
	return calls
}
