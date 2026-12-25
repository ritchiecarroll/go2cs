package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

// G: defer and go.
func deferClose() {
	defer syscall.SyscallN(procCloseHandle.Addr(), nextFd())
	calls += 100
}

func goClose() {
	go syscall.SyscallN(procCloseHandle.Addr(), nextFd())
	calls += 100
}

