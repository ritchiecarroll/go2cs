package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func sel(h syscall.Handle, ov *syscall.Overlapped, ch chan uintptr) int {
	select {
	case ch <- first(syscall.SyscallN(procReadFile.Addr(), uintptr(h), 0, 0, 0, uintptr(unsafe.Pointer(ov)))):
		return 1
	default:
	}
	return 0
}
