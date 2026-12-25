package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var plh uintptr
var pln uint32
var plx = []uintptr{first(syscall.SyscallN(procSetFileCompletionNotificationModes.Addr(), plh, uintptr(unsafe.Pointer(&pln))))}

func plafter() int {
	calls++
	return calls
}
