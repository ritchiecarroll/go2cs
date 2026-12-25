package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func forClauses(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) int {
	n := 0
	for i := 0; first(syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))) != 0; i++ {
		if i > 2 {
			continue
		}
		n++
	}
	return n
}
