package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var oh uintptr
var ox = uint32(first(syscall.SyscallN(procCloseHandle.Addr(), oh)))

func oafter() int {
	calls++
	return calls
}
