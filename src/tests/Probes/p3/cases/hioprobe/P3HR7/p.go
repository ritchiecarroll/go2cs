package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var ph uintptr
var pov syscall.Overlapped
var pr = first(syscall.SyscallN(procReadFile.Addr(), ph, 0, 0, 0, uintptr(unsafe.Pointer(&pov))))
