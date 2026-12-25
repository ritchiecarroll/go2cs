package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var yh uintptr
var yx = use2(first(syscall.SyscallN(procCloseHandle.Addr(), yh)), first(syscall.SyscallN(procCreateIoCompletionPort.Addr(), yh, 0, 0, 0)))

func use2(a, b uintptr) uintptr { return a + b }

func yafter() int {
	calls++
	return calls
}
