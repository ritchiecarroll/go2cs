package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func dfa(h syscall.Handle, ov *syscall.Overlapped) int {
	defer use(first(syscall.SyscallN(procReadFile.Addr(), uintptr(h), 0, 0, 0, uintptr(unsafe.Pointer(ov)))))
	return 0
}
