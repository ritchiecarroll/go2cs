package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func plainPostCancel(h, port uintptr) {
	syscall.SyscallN(procPostQueuedCompletionStatus.Addr(), port, 0, 0, 0)
	syscall.SyscallN(procCancelIoEx.Addr(), h, 0)
}
