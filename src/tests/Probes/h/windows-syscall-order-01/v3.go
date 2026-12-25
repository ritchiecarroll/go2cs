package main

import (
	"syscall"
	"unsafe"
)

func v3(h uintptr, b *byte, a []int) int {
	a[first(syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0))]++
	return 0
}
