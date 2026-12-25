package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

type pair struct{ a, b uintptr }

func cst(h syscall.Handle, ov *syscall.Overlapped) int {
	p := pair{first(syscall.SyscallN(procReadFile.Addr(), uintptr(h), 0, 0, 0, uintptr(unsafe.Pointer(ov)))), 2}
	return int(p.a)
}
