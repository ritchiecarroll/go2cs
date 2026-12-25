package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func lbl(h syscall.Handle, ov *syscall.Overlapped) int {
L:
	r, _, _ := syscall.SyscallN(procReadFile.Addr(), uintptr(h), 0, 0, 0, uintptr(unsafe.Pointer(ov)))
	if r == 99 {
		goto L
	}
	return int(r)
}
