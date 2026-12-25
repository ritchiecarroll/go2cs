package main

import (
	"syscall"
	"unsafe"
)

var gh4 uintptr
var gbuf4 byte
var gdone4 uint32
var gov4 syscall.Overlapped
var pread4, _, perr4 = syscall.SyscallN(procReadFile.Addr(), gh4, uintptr(unsafe.Pointer(&gbuf4)), 8, uintptr(unsafe.Pointer(&gdone4)), uintptr(unsafe.Pointer(&gov4)))
