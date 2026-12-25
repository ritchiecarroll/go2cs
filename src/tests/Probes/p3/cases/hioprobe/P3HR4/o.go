package main

import (
	"syscall"
	"unsafe"
)

func switchTag(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) int {
	switch first(syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))) {
	case 0:
		return 0
	}
	return 1
}
