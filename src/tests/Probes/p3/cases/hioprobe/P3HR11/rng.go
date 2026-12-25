package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func rng(h syscall.Handle, ov *syscall.Overlapped) int {
	n := 0
	for range []uintptr{first(syscall.SyscallN(procReadFile.Addr(), uintptr(h), 0, 0, 0, uintptr(unsafe.Pointer(ov))))} {
		n++
	}
	return n
}
