package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func forCondPost(h uintptr) int {
	n := 0
	for i := 0; first(syscall.SyscallN(procCloseHandle.Addr(), h)) != 0; i++ {
		n += i
	}
	return n
}
