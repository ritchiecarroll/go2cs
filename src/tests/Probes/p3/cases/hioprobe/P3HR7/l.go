package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func incIndex(h uintptr) int {
	var arr [4]int
again:
	arr[first(syscall.SyscallN(procCloseHandle.Addr(), h))&3]++
	if arr[0] < 2 {
		goto again
	}
	return arr[0]
}
