package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func z1(h syscall.Handle) int {
	n := 0
	for r, _, _ := syscall.SyscallN(procCloseHandle.Addr(), uintptr(h)); r == 0; {
		n++
		break
	}
	return n
}
