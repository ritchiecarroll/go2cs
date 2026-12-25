package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func deferPost(port uintptr) {
	defer syscall.SyscallN(procPostQueuedCompletionStatus.Addr(), port, 0, 0, 0)
	calls++
}
