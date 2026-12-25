package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func rightCancel(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) int {
	if flag() && first(syscall.SyscallN(procCancelIoEx.Addr(), h, uintptr(unsafe.Pointer(ov)))) != 0 {
		return 1
	}
	return 0
}
