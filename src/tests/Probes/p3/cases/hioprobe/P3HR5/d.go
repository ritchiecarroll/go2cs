package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func leftOperand(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) int {
	if first(syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))) != 0 && flag() {
		return 1
	}
	return 0
}
