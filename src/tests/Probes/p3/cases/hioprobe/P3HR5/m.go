package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func switchInit(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) int {
	switch r := first(syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))); r {
	case 0:
		return 0
	}
	return 1
}
