package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

// M: the handle variable is changed by a later argument.
func later(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) uintptr {
	bump := func() uint32 { h++; return 8 }
	r1, _, _ := syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), uintptr(bump()), uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))
	return r1
}

