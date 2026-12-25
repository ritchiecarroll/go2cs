package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func localVarClose(h uintptr) uintptr {
	var r, _, _ = syscall.SyscallN(procCloseHandle.Addr(), h)
	var r2 = first(syscall.SyscallN(procCloseHandle.Addr(), h))
	return r + r2
}
