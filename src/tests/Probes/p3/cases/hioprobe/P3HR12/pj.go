package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var pjh uintptr
var pjk uint32
var pjx = first(syscall.SyscallN(procPostQueuedCompletionStatus.Addr(), pjh, 0, uintptr(unsafe.Pointer(&pjk)), 0))

func pjafter() int {
	calls++
	return calls
}
