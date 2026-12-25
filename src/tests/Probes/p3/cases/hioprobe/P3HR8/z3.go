package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func z3(h syscall.Handle, p *byte) int {
	n := 0
	for r, _, _ := syscall.SyscallN(procReadFile.Addr(), uintptr(h), uintptr(unsafe.Pointer(p)), 1, 0, 0); r == 0; {
		n++
		break
	}
	return n
}
