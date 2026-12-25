package main

import (
	"syscall"
	"unsafe"
)

var pmh uintptr
var pmbuf [8]byte
var pmn uint32
var pmx = first(syscall.SyscallN(procReadFile.Addr(), pmh, uintptr(unsafe.Pointer(&pmbuf[0])), 8, uintptr(unsafe.Pointer(&pmn)), 0))

func pmafter() int {
	calls++
	return calls
}
