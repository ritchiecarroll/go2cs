package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var th uintptr
var tx = first(syscall.SyscallN(procCloseHandle.Addr(), th)) + uintptr(calls)
var ty = tx + 1

func tafter() int {
	calls++
	return calls
}
