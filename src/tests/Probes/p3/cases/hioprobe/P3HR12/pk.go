package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var pkh uintptr
var pkn uint32
var pkx, pky = first(syscall.SyscallN(procCreateIoCompletionPort.Addr(), pkh, 0, uintptr(unsafe.Pointer(&pkn)), 0)), 1

func pkafter() int {
	calls++
	return calls
}
