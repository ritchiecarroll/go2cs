package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var jh uintptr
var jov *syscall.Overlapped
var jx = first(syscall.SyscallN(procPostQueuedCompletionStatus.Addr(), jh, 0, 0, uintptr(unsafe.Pointer(jov))))

func jafter() int {
	calls++
	return calls
}
