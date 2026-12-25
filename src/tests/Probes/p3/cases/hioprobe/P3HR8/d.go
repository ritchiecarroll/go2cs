package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var dh uintptr
var dx = first(first3(syscall.SyscallN(procCloseHandle.Addr(), dh)))

func dafter() int {
	calls++
	return calls
}
