package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func els(h syscall.Handle, ov *syscall.Overlapped) int {
	if h == 0 {
		return 0
	} else if r, _, _ := syscall.SyscallN(procReadFile.Addr(), uintptr(h), 0, 0, 0, uintptr(unsafe.Pointer(ov))); r == 0 {
		return 1
	}
	return 2
}
