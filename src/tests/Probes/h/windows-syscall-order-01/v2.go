package main

import (
	"syscall"
	"unsafe"
)

func v2(h uintptr, b *byte, a []int) int {
	switch {
	case first(syscall.SyscallN(procWriteFile.Addr(), h, uintptr(unsafe.Pointer(b)), 1, 0, 0)) != 0:
		return 1
	}
	return 0
}
