package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func fli(h syscall.Handle, ov *syscall.Overlapped) int {
	f := func() uintptr { return first(syscall.SyscallN(procReadFile.Addr(), uintptr(h), 0, 0, 0, uintptr(unsafe.Pointer(ov)))) }
	return int(f())
}
