package main

import (
	"syscall"
	"unsafe"
)

func v4(h uintptr, b *byte, a []int) int {
	var x = first(syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0))
	_ = x
	return 0
}
