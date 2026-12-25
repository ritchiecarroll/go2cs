package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func returnBool(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) bool {
	return first(syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))) != 0
}

func returnShort(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) bool {
	return flag() && first(syscall.SyscallN(procCancelIoEx.Addr(), h, uintptr(unsafe.Pointer(ov)))) != 0
}
