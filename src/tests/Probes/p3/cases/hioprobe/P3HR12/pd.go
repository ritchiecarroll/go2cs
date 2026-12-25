package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var pdh uintptr
var pdk uintptr
var pdx = first(syscall.SyscallN(procCreateIoCompletionPort.Addr(), pdh, 0, pdk, 0))

func pdafter() int {
	calls++
	return calls
}
