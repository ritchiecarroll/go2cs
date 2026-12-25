package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var mh1, mh2 uintptr
var ma, mb = first(syscall.SyscallN(procCloseHandle.Addr(), mh1)), first(syscall.SyscallN(procCloseHandle.Addr(), mh2))

func mafter() int {
	calls++
	return calls
}
