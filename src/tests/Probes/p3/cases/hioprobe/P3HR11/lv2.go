package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func lv2(h syscall.Handle, ov *syscall.Overlapped) int {
	var x, y = first(syscall.SyscallN(procReadFile.Addr(), uintptr(h), 0, 0, 0, uintptr(unsafe.Pointer(ov)))), 2
	return int(x) + y
}
