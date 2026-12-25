package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

var pbh uintptr
var pbbuf = make([]byte, 8)
var pbx = first(syscall.SyscallN(procCreateIoCompletionPort.Addr(), pbh, 0, uintptr(unsafe.Pointer(&pbbuf[0])), 0))

func pbafter() int {
	calls++
	return calls
}
