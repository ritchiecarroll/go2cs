package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var bh uintptr
var bm = first(syscall.SyscallN(procSetFileCompletionNotificationModes.Addr(), bh, 1))

func bafter() int {
	calls++
	return calls
}
