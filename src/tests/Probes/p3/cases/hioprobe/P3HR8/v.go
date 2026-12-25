package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var vh uintptr
var vov *syscall.Overlapped
var vn uint32
var vx = first(syscall.SyscallN(procGetOverlappedResult.Addr(), vh, uintptr(unsafe.Pointer(vov)), uintptr(unsafe.Pointer(&vn)), 0))

func vafter() int {
	calls++
	return calls
}
