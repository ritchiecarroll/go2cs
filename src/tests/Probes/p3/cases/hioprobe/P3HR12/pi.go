package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var pih uintptr
var pin uint32
var pix = first(syscall.Syscall6(procCreateIoCompletionPort.Addr(), 4, pih, 0, uintptr(unsafe.Pointer(&pin)), 0, 0, 0))

func piafter() int {
	calls++
	return calls
}
