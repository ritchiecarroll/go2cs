package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var poh uintptr
var pox = first(syscall.SyscallN(procCancelIoEx.Addr(), poh, 0))

func poafter() int {
	calls++
	return calls
}
