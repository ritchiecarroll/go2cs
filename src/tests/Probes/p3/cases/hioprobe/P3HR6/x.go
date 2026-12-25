package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func deferCloseVar(h uintptr) {
	defer syscall.SyscallN(procCloseHandle.Addr(), h)
	calls += 100
}

func deferAssoc(h, port uintptr) {
	defer syscall.SyscallN(modkernel32.NewProc("CreateIoCompletionPort").Addr(), h, port, 0, 0)
	calls += 100
}
