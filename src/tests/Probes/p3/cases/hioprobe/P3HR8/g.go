package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var gh1, gh2 uintptr
var gx = first(syscall.SyscallN(procCloseHandle.Addr(), gh1))

var gr, _, _ = syscall.SyscallN(procCloseHandle.Addr(), gh2)

func gafter() int {
	calls++
	return calls
}
