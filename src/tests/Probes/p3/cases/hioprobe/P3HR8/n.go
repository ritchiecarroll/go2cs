package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var nh uintptr
var ns = []uintptr{first(syscall.SyscallN(procCloseHandle.Addr(), nh))}

func nafter() int {
	calls++
	return calls
}
