package main

import (
	"syscall"
	"unsafe"
)

var kch uintptr
var kcn uint32
var kckey uintptr
var kcovp *syscall.Overlapped

func kcf() uintptr {
	x := first(syscall.SyscallN(procGetQueuedCompletionStatus.Addr(), kch, uintptr(unsafe.Pointer(&kcn)), uintptr(unsafe.Pointer(&kckey)), uintptr(unsafe.Pointer(&kcovp)), 0))
	return x
}
