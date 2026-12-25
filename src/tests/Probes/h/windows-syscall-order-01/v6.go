package main

import (
	"syscall"
	"unsafe"
)

func v6(h uintptr, b *byte, a []int) int {
	if h == 0 || first(syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0)) != 0 {
		return 1
	}
	return 0
}
