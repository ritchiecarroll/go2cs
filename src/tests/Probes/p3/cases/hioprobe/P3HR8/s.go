package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var sh1, sh2 uintptr

var (
	sx = first(syscall.SyscallN(procCloseHandle.Addr(), sh1))
	sy = first(syscall.SyscallN(procCreateIoCompletionPort.Addr(), sh2, 0, 0, 0))
)

func safter() int {
	calls++
	return calls
}
