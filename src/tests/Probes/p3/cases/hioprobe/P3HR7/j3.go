package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func deferAssoc6(h, port uintptr) {
	defer syscall.Syscall6(procCreateIoCompletionPort.Addr(), 4, h, port, 0, 0, 0, 0)
	calls++
}
