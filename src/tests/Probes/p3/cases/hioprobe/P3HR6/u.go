package main

import "syscall"

var gh uintptr
var pc = first(syscall.SyscallN(procCloseHandle.Addr(), gh))
