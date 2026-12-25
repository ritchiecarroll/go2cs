package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func use2(uintptr) {}

func goArg(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) {
	go use2(first(syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))))
	calls += 100
}
