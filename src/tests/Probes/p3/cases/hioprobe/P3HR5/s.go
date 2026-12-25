package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func selectCase(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) int {
	c := make(chan uintptr, 1)
	select {
	case c <- first(syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))):
		return 1
	default:
		return 0
	}
}
