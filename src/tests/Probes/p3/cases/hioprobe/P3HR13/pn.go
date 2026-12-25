package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var pnh uintptr
var pnov *syscall.Overlapped
var pnx = first(syscall.SyscallN(procCancelIoEx.Addr(), pnh, uintptr(unsafe.Pointer(pnov))))

func pnafter() int {
	calls++
	return calls
}
