package main

import (
	"syscall"
	"unsafe"
)

var tuh uintptr
var tub byte
var tur, _, _ = syscall.SyscallN(procWriteFile.Addr(), tuh, uintptr(unsafe.Pointer(&tub)), 1, 0, 0)

func tuafter() int {
	calls++
	return calls
}
