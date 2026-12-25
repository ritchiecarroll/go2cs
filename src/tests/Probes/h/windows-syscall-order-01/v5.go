package main

import (
	"syscall"
	"unsafe"
)

func v5(h uintptr, b *byte, a []int) int {
	switch first(syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0)) {
	case 0:
		return 1
	}
	return 0
}
