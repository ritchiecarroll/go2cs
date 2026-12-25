package main

import (
	"syscall"
	"unsafe"
)

var gh3 uintptr
var gbuf byte
var gdone uint32
var gov2 syscall.Overlapped
var pread = first(syscall.SyscallN(procReadFile.Addr(), gh3, uintptr(unsafe.Pointer(&gbuf)), 8, uintptr(unsafe.Pointer(&gdone)), uintptr(unsafe.Pointer(&gov2))))
