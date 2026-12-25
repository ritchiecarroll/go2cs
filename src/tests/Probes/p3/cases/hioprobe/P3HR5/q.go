package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func nestedArg(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) int {
	if first(syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), first(syscall.SyscallN(procCancelIoEx.Addr(), h, uintptr(unsafe.Pointer(ov)))), uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))) != 0 {
		return 1
	}
	return 0
}
