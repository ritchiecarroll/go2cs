package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func caseLabelCallHandle(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) int {
	switch {
	case first(syscall.SyscallN(procCancelIoEx.Addr(), nextFd(), uintptr(unsafe.Pointer(ov)))) != 0:
		return 1
	}
	return 0
}
