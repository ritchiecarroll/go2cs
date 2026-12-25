package main

import (
	"syscall"
	"unsafe"
)

func v1(h uintptr, b *byte, a []int) int {
	var r, _, _ = syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0)
	_ = r
	return 0
}
