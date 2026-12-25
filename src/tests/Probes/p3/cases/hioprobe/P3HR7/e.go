package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func sendStmt(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) {
	c := make(chan uintptr, 1)
	c <- first(syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov))))
}
