package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func inc(h syscall.Handle, ov *syscall.Overlapped, a []int) int {
	a[first(syscall.SyscallN(procReadFile.Addr(), uintptr(h), 0, 0, 0, uintptr(unsafe.Pointer(ov))))]++
	return a[0]
}
