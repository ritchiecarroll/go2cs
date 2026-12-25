package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func elseIf(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) int {
	if h == 0 {
		return -1
	} else if first(syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))) != 0 {
		return 1
	} else {
		return 0
	}
}
