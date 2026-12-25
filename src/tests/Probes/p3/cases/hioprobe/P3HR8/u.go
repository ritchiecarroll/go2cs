package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var uh uintptr
var um = map[string]uintptr{"a": first(syscall.SyscallN(procCloseHandle.Addr(), uh))}

func uafter() int {
	calls++
	return calls
}
