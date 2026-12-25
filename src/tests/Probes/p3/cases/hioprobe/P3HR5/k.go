package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func litInOperand(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) bool {
	return flag() && func() bool {
		r, _, _ := syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))
		return r != 0
	}()
}
