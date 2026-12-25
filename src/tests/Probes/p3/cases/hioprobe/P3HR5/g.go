package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func caseLabelTag(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) int {
	switch uintptr(1) {
	case first(syscall.SyscallN(procCancelIoEx.Addr(), h, uintptr(unsafe.Pointer(ov)))):
		return 1
	}
	return 0
}
