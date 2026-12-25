package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func deferLit(h uintptr) {
	defer func() {
		syscall.SyscallN(procCloseHandle.Addr(), h)
	}()
	go func() {
		syscall.SyscallN(procCreateIoCompletionPort.Addr(), h, 0, 0, 0)
	}()
	calls++
}
