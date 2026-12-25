package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var ch1, ch2 uintptr
var cs = first(syscall.SyscallN(procCloseHandle.Addr(), ch1)) + first(syscall.SyscallN(procCloseHandle.Addr(), ch2))

func cafter() int {
	calls++
	return calls
}
