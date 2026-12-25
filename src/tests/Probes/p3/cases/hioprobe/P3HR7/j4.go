package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func goModes(h uintptr) {
	go syscall.SyscallN(procSetFileCompletionNotificationModes.Addr(), h, 1)
}
