package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var xh uintptr
var xx = first(syscall.Syscall(procCloseHandle.Addr(), 1, xh, 0, 0))

func xafter() int {
	calls++
	return calls
}
