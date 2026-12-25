package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func forCondContinue(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) int {
	n := 0
	for first(syscall.SyscallN(procReadFile.Addr(), nextFd(), uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))) != 0 {
		n++
		if n > 3 {
			break
		}
		continue
	}
	return n
}
