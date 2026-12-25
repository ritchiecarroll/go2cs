package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

// D: for post and for init.
func forPost(buf *byte, done *uint32, ov *syscall.Overlapped) uintptr {
	var r1 uintptr
	for i := 0; i < 3; r1, _, _ = syscall.SyscallN(procReadFile.Addr(), nextFd(), uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov))) {
		i++
	}
	return r1
}

