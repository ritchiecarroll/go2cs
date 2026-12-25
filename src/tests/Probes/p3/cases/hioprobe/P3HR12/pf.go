package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var pfh uintptr
var pfs struct{ a, n uint32 }
var pfx = first(syscall.SyscallN(procCreateIoCompletionPort.Addr(), pfh, 0, uintptr(unsafe.Pointer(&pfs.n)), 0))

func pfafter() int {
	calls++
	return calls
}
