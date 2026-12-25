package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func goClose(h uintptr) {
	go syscall.SyscallN(procCloseHandle.Addr(), h)
}
