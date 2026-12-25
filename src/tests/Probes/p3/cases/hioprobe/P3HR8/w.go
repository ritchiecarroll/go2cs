package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var wh uintptr
var wf = func() uintptr { return first(syscall.SyscallN(procCloseHandle.Addr(), wh)) }
var wx = first(syscall.SyscallN(procCloseHandle.Addr(), wf()))

func wafter() int {
	calls++
	return calls
}
