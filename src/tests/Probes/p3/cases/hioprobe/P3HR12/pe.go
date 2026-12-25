package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var peh uintptr
var pen uint32

func pep() *uint32 { calls++; return &pen }

var pex = first(syscall.SyscallN(procCreateIoCompletionPort.Addr(), peh, 0, uintptr(unsafe.Pointer(pep())), 0))

func peafter() int {
	calls++
	return calls
}
