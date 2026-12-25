package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var uh uintptr
var upost = first(syscall.SyscallN(procPostQueuedCompletionStatus.Addr(), uh, 0, 0, 0))
var ucancel = first(syscall.SyscallN(procCancelIoEx.Addr(), uh, 0))

func uafter() int {
	calls++
	return calls
}
