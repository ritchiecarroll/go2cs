package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func forPost(h uintptr) int {
	n := 0
	for i := 0; i < 2; syscall.SyscallN(procCloseHandle.Addr(), h) {
		i++
		n++
	}
	return n
}
