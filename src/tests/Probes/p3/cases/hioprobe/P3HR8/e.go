package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var eh uintptr
var eok = gflag && first(syscall.SyscallN(procCloseHandle.Addr(), eh)) != 0

func eafter() int {
	calls++
	return calls
}
