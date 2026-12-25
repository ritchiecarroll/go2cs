package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var pph uintptr
var ppn uint32
var ppx = first(syscall.SyscallN(procCloseHandle.Addr(), pph)) + first(syscall.SyscallN(procCreateIoCompletionPort.Addr(), pph, 0, uintptr(unsafe.Pointer(&ppn)), 0))

func ppafter() int {
	calls++
	return calls
}
