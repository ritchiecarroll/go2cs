package main

import (
	"syscall"
	"unsafe"
)

var kah uintptr
var kab byte
var kax = first(syscall.SyscallN(procWriteFile.Addr(), kah, uintptr(unsafe.Pointer(&kab)), 1, 0, 0))

func kaafter() int {
	calls++
	return calls
}
