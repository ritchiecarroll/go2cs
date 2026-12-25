package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var qh uintptr
var qn uint32
var qkey uintptr
var qovp *syscall.Overlapped
var qx = first(syscall.SyscallN(procGetQueuedCompletionStatus.Addr(), qh, uintptr(unsafe.Pointer(&qn)), uintptr(unsafe.Pointer(&qkey)), uintptr(unsafe.Pointer(&qovp)), 0))

func qafter() int {
	calls++
	return calls
}
