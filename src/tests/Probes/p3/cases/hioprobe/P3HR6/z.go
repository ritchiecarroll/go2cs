package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func chain(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) int {
	if first(syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))) != 0 {
		return 1
	} else if first(syscall.SyscallN(procCancelIoEx.Addr(), h, uintptr(unsafe.Pointer(ov)))) != 0 {
		return 2
	} else if first(syscall.SyscallN(procCloseHandle.Addr(), h)) != 0 {
		return 3
	}
	return 0
}
