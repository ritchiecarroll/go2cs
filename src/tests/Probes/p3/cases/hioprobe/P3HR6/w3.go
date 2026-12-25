package main

import (
	"syscall"
	"unsafe"
)

var gh5 uintptr
var gov5 syscall.Overlapped
var pone, _, _ = syscall.SyscallN(procCancelIoEx.Addr(), gh5, uintptr(unsafe.Pointer(&gov5)))

func localTuple(h uintptr) uintptr {
	var r, _, _ = syscall.SyscallN(procCloseHandle.Addr(), h)
	return r
}
