package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func z2(h syscall.Handle) int {
	n := 0
	var r uintptr
	for i := 0; i < 2; r, _, _ = syscall.SyscallN(procCloseHandle.Addr(), uintptr(h)) {
		n++
		i++
	}
	return n + int(r)
}
