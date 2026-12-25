package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var th uintptr
var tn uint32
var tkey uintptr
var tovp *syscall.Overlapped
var tq = first(syscall.SyscallN(procGetQueuedCompletionStatus.Addr(), th, uintptr(unsafe.Pointer(&tn)), uintptr(unsafe.Pointer(&tkey)), uintptr(unsafe.Pointer(&tovp)), 0))

func tafter() int {
	calls++
	return calls
}
