package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func ifInitAndCond(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) int {
	if x := flag(); first(syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))) != 0 && x {
		return 1
	}
	return 0
}
