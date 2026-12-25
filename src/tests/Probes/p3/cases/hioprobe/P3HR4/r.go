package main

import (
	"syscall"
	"unsafe"
)

var gov syscall.Overlapped
var pr, _, _ = syscall.SyscallN(procCancelIoEx.Addr(), nextFd(), uintptr(unsafe.Pointer(&gov)))
