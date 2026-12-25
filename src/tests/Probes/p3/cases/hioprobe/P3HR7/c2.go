package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var c2h uintptr
var c2closer = func(h uintptr) uintptr {
	r1, _, _ := syscall.SyscallN(procCloseHandle.Addr(), h)
	return r1
}
var c2v = func() uintptr {
	r, _, _ := syscall.SyscallN(procCloseHandle.Addr(), c2h)
	return r
}()

func c2after() int {
	calls++
	return calls
}
