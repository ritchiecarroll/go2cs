package main

import (
	"syscall"
	"unsafe"
)

var kbh uintptr
var kbb byte

func kbf() uintptr {
	x := first(syscall.SyscallN(procWriteFile.Addr(), kbh, uintptr(unsafe.Pointer(&kbb)), 1, 0, 0))
	return x
}
