package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func goCloseCounted(h uintptr) {
	go syscall.Syscall(procCloseHandle.Addr(), 1, h, 0, 0)
}
