package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func localVarFirst(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) uintptr {
	var r = first(syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov))))
	return r
}
