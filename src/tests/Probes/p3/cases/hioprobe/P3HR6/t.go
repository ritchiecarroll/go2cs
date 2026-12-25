package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func use(uintptr) {}

func deferArg(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) {
	defer use(first(syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))))
	calls += 100
}
