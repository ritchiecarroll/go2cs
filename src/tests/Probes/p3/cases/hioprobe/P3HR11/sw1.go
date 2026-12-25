package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func sw1(h syscall.Handle, ov *syscall.Overlapped) int {
	switch r, _, _ := syscall.SyscallN(procReadFile.Addr(), uintptr(h), 0, 0, 0, uintptr(unsafe.Pointer(ov))); r {
	case 0:
		return 1
	}
	return 0
}
