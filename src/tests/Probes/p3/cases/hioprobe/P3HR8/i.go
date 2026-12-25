package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var ih uintptr
var iov *syscall.Overlapped
var ix = first(syscall.SyscallN(procReadFile.Addr(), ih, 0, 0, 0, uintptr(unsafe.Pointer(iov))))

func iafter() int {
	calls++
	return calls
}
