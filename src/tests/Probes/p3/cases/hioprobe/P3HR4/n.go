package main

import (
	"syscall"
	"unsafe"
)

// The usual pending test, written on the call itself.
func ifElse(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) int {
	if first(syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))) != 0 {
		return 1
	} else {
		return 0
	}
}

func ifNoElse(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) int {
	if first(syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))) == 0 {
		return 0
	}
	return 1
}
