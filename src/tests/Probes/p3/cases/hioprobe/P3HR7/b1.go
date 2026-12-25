package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func forInit(h uintptr) int {
	for r, _, _ := syscall.SyscallN(procCloseHandle.Addr(), h); r == 0; {
		return 1
	}
	return 0
}
