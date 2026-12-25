package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func rangeOver(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) int {
	n := 0
	for range int(first(syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov))))) {
		n++
	}
	return n
}
