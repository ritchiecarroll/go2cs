package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var kh uintptr
var kkey uint32
var kx = first(syscall.SyscallN(procCreateIoCompletionPort.Addr(), kh, 0, uintptr(unsafe.Pointer(&kkey)), 0))

func kafter() int {
	calls++
	return calls
}
